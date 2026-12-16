package portfolio

import (
	"errors"
	"reflect"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

const monday = market.Date(20_000)

var (
	call = market.Option{Expiry: monday + 2, Strike: 5000, Kind: pricing.Call}
	put  = market.Option{Expiry: monday + 9, Strike: 4800, Kind: pricing.Put}
)

func threeDays() []market.Day {
	return []market.Day{
		{Date: monday, Prices: map[market.Instrument]float64{call: 50, put: 20}},
		{Date: monday + 1, Prices: map[market.Instrument]float64{call: 65, put: 12}},
		{Date: monday + 2, Prices: map[market.Instrument]float64{call: 80, put: 10}}, // the call pays out 80
	}
}

// Worked out by hand. One index point is worth $100 for each contract.
func TestValue(t *testing.T) {
	trades := []Trade{
		{"T1", monday, call, 2, 51},       // pays 2 x 51 x 100 = 10,200
		{"T2", monday + 1, put, -3, 11.5}, // receives 3 x 11.5 x 100 = 3,450
	}
	got, err := Value(threeDays(), trades)
	if err != nil {
		t.Fatal(err)
	}
	want := []DayValue{
		// The calls are worth 2 x 50 x 100. The loss is the cost of trading above the close.
		{monday, 1, 10_000, -10_200, -200, -200},
		// Calls 13,000, less 3,600 to buy back the puts. The calls made 3,000 and the puts cost 150.
		{monday + 1, 2, 9_400, -6_750, 2_650, 2_850},
		// The calls pay 16,000 in cash and are gone. Puts now cost 3,000 to buy back.
		{monday + 2, 1, -3_000, 9_250, 6_250, 3_600},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestClosedPositionsNeedNoPrice(t *testing.T) {
	days := threeDays()
	delete(days[1].Prices, put)
	values, err := Value(days[:2], []Trade{{"T1", monday, put, 1, 20}, {"T2", monday, put, -1, 19}})
	if err != nil {
		t.Fatal(err)
	}
	if last := values[1]; last.Open != 0 || last.Total != -100 {
		t.Errorf("got %+v, want nothing open and a loss of 100", last)
	}
}

func TestValueRejectsBadTrades(t *testing.T) {
	unlisted := call
	unlisted.Strike = 9999
	for name, trade := range map[string]Trade{
		"no market data that day": {"T1", monday + 5, put, 1, 10},
		"no price":                {"T1", monday, unlisted, 1, 10},
		"already expired":         {"T1", monday + 2, call, 1, 80},
	} {
		if _, err := Value(threeDays(), []Trade{trade}); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestPositions(t *testing.T) {
	trades := []Trade{
		{"T1", monday, call, 2, 51},
		{"T2", monday + 1, put, -3, 11.5},
		{"T3", monday + 1, call, 1, 66},
	}
	for _, tt := range []struct {
		name string
		date market.Date
		want []Position
	}{
		{"before the later trades", monday, []Position{{call, 2, 50, 10_000}}},
		{"trades are added together", monday + 1, []Position{{call, 3, 65, 19_500}, {put, -3, 12, -3_600}}},
		{"gone on the day it expires", monday + 2, []Position{{put, -3, 10, -3_000}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Positions(threeDays(), trades, tt.date)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
	if _, err := Positions(threeDays(), trades, monday+5); !errors.Is(err, ErrNoMarketData) {
		t.Errorf("a day without data gave %v", err)
	}
}

// future is a made-up second kind of derivative. It proves that portfolio code works with
// anything that implements market.Instrument.
type future struct{ expiry market.Date }

func (f future) String() string       { return f.expiry.String() + " future" }
func (f future) Expires() market.Date { return f.expiry }
func (f future) PointValue() float64  { return 50 }

func TestOtherKindsOfInstrument(t *testing.T) {
	f := future{monday + 9}
	days := threeDays()
	days[0].Prices[f], days[1].Prices[f], days[2].Prices[f] = 5000, 5010, 4990
	values, err := Value(days, []Trade{{"T1", monday, f, 2, 5000}, {"T2", monday, call, 1, 50}})
	if err != nil {
		t.Fatal(err)
	}
	// The future moves 10 points at 2 x $50, and the call 15 points at $100.
	if got := values[1].Change; got != 1_000+1_500 {
		t.Errorf("change of %g, want 2500", got)
	}
}
