package portfolio

import (
	"reflect"
	"slices"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

const monday = market.Date(20_094) // 2025-01-06

var (
	call = market.Option{Asset: "AAA", Expiry: monday + 2, Strike: 100, Kind: pricing.Call}
	put  = market.Option{Asset: "BBB", Expiry: monday + 9, Strike: 50, Kind: pricing.Put}
)

func threeDays() []market.Day {
	return []market.Day{
		{Date: monday, Closes: map[string]float64{"AAA": 140, "BBB": 35}},
		{Date: monday + 1, Closes: map[string]float64{"AAA": 160, "BBB": 40}},
		{Date: monday + 2, Closes: map[string]float64{"AAA": 180, "BBB": 42}}, // the call pays out 80
	}
}

var closing = map[market.Date]market.Quotes{
	monday:     {call: {Bid: 49, Ask: 51}, put: {Bid: 19, Ask: 21}},
	monday + 1: {call: {Bid: 64, Ask: 66}, put: {Bid: 11.5, Ask: 12.5}},
	monday + 2: {call: {Bid: 70, Ask: 95}, put: {Bid: 9.5, Ask: 10.5}},
}

// quotes answers like a real source: only for the assets that were asked for.
func quotes(date market.Date, symbols []string) (market.Quotes, error) {
	result := market.Quotes{}
	for instrument, quote := range closing[date] {
		if slices.Contains(symbols, instrument.Underlying()) {
			result[instrument] = quote
		}
	}
	return result, nil
}

func history(t *testing.T, days []market.Day, trades ...Trade) []Day {
	t.Helper()
	h, err := History(days, trades, quotes)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// Worked out by hand. One point is worth $100 for each option.
func TestHistory(t *testing.T) {
	got := history(t, threeDays(),
		Trade{"T1", monday, call, 2, 51},       // pays 2 x 51 x 100 = 10,200
		Trade{"T2", monday + 1, put, -3, 11.5}, // receives 3 x 11.5 x 100 = 3,450
	)
	want := []Day{
		// The calls are worth 2 x 50 x 100. The loss is from buying at the ask.
		{monday, []Position{{call, 2, 50, 10_000, false}}, 10_000, -10_200, -200, -200},
		// Calls 13,000, less 3,600 to buy back the puts. The calls made 3,000 and the puts cost 150.
		{monday + 1, []Position{{call, 2, 65, 13_000, false}, {put, -3, 12, -3_600, false}}, 9_400, -6_750, 2_650, 2_850},
		// The calls pay 2 x 80 x 100 in cash, whatever their last quote was. Puts now cost 3,000.
		{monday + 2, []Position{{put, -3, 10, -3_000, false}}, -3_000, 9_250, 6_250, 3_600},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestClosingAPosition(t *testing.T) {
	h := history(t, threeDays(), Trade{"T1", monday, put, 1, 21}, Trade{"T2", monday + 1, put, -1, 11})
	if last := h[2]; len(last.Positions) != 0 || last.Total != -1_000 {
		t.Errorf("got %+v, want nothing held and a loss of 1,000", last)
	}
}

// Real data has gaps. The last known price is used, and marked.
func TestMissingQuoteUsesTheLastPrice(t *testing.T) {
	unquoted := put
	unquoted.Strike = 45
	h := history(t, threeDays(), Trade{"T1", monday, unquoted, 1, 7})
	if want := []Position{{unquoted, 1, 7, 700, true}}; !reflect.DeepEqual(h[1].Positions, want) {
		t.Errorf("got %+v, want %+v", h[1].Positions, want)
	}
}

func TestExpiryOnAHolidayUsesTheCloseBeforeIt(t *testing.T) {
	days := threeDays()
	days[2].Date = monday + 7
	h := history(t, days, Trade{"T1", monday, call, 1, 50})
	// The call expires on the missing day, so it pays 160 - 100 and not 180 - 100.
	if got := h[2]; len(got.Positions) != 0 || got.Total != 1_000 {
		t.Errorf("got %+v, want a profit of 1,000", got)
	}
}

func TestSettlingAHaltedAssetUsesItsLastClose(t *testing.T) {
	days := threeDays()
	delete(days[2].Closes, "AAA")
	if h := history(t, days, Trade{"T1", monday, call, 1, 50}); h[2].Total != 1_000 {
		t.Errorf("got %+v, want a profit of 1,000", h[2])
	}
}

func TestRejectsBadTrades(t *testing.T) {
	unknown := call
	unknown.Asset = "ZZZ"
	for name, trade := range map[string]Trade{
		"not a trading day": {"T1", monday + 5, put, 1, 10},
		"already expired":   {"T1", monday + 2, market.Option{Asset: "AAA", Expiry: monday + 1}, 1, 80},
		"never had a price": {"T1", monday, unknown, 1, 10},
	} {
		if _, err := History(threeDays(), []Trade{trade}, quotes); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// future is a made-up second kind of derivative. It proves that portfolio code works with
// anything that implements market.Instrument.
type future struct{ expiry market.Date }

func (f future) String() string               { return f.expiry.String() + " future" }
func (f future) Underlying() string           { return "AAA" }
func (f future) Expires() market.Date         { return f.expiry }
func (f future) Payoff(close float64) float64 { return close }
func (f future) PointValue() float64          { return 50 }

func TestOtherKindsOfInstrument(t *testing.T) {
	f := future{monday + 9}
	withFuture := func(date market.Date, symbols []string) (market.Quotes, error) {
		result, err := quotes(date, symbols)
		price := 140 + 10*float64(date-monday)
		result[f] = market.Quote{Bid: price - 1, Ask: price + 1}
		return result, err
	}
	h, err := History(threeDays(), []Trade{{"T1", monday, f, 2, 140}, {"T2", monday, call, 1, 50}}, withFuture)
	if err != nil {
		t.Fatal(err)
	}
	// The future moves 10 points at 2 x $50, and the call 15 points at $100.
	if got := h[1].Change; got != 1_000+1_500 {
		t.Errorf("change of %g, want 2500", got)
	}
}
