package portfolio

import (
	"path/filepath"
	"reflect"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

const monday = market.Date(20_000)

var (
	call = market.Contract{Expiry: monday + 2, Strike: 5000, Kind: pricing.Call}
	put  = market.Contract{Expiry: monday + 9, Strike: 4800, Kind: pricing.Put}
)

func threeDays() []market.Day {
	return []market.Day{
		{Date: monday, Options: map[market.Contract]float64{call: 50, put: 20}},
		{Date: monday + 1, Options: map[market.Contract]float64{call: 65, put: 12}},
		{Date: monday + 2, Options: map[market.Contract]float64{call: 80, put: 10}}, // the call pays out 80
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
	delete(days[1].Options, put)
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

func TestSaveAndLoadTrades(t *testing.T) {
	want := []Trade{{"T1", monday, call, 2, 51.05}, {"T2", monday + 1, put, -3, 11.5}}
	path := filepath.Join(t.TempDir(), "trades.csv")
	if err := SaveTrades(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadTrades(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
