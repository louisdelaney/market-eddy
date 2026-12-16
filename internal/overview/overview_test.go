package overview

import (
	"fmt"
	"math"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

func TestBuild(t *testing.T) {
	assets := []market.Asset{
		{Symbol: "IDX"},
		{Symbol: "A", Sector: "Banks", SharesOutstanding: 3},
		{Symbol: "B", Sector: "Energy", SharesOutstanding: 1},
		{Symbol: "C", Sector: "Banks", SharesOutstanding: 1},
		{Symbol: "D", Sector: "Banks", SharesOutstanding: 100}, // only listed on the last day
	}
	o := Build(assets, []market.Day{
		{Date: 1, Closes: map[string]float64{"IDX": 500, "A": 100, "B": 100, "C": 100}},
		{Date: 2, Closes: map[string]float64{"IDX": 520, "A": 110, "C": 90}}, // B is halted
		{Date: 3, Closes: map[string]float64{"IDX": 520, "A": 110, "B": 125, "C": 99, "D": 50}},
	})

	if fmt.Sprint(o.Rising, o.Falling) != "[0 1 2] [0 1 0]" { // unchanged companies are in neither
		t.Errorf("rising %v, falling %v", o.Rising, o.Falling)
	}
	same := func(name string, got []float64, want ...float64) {
		t.Helper()
		for i := range want {
			if math.IsNaN(got[i]) != math.IsNaN(want[i]) || math.Abs(got[i]-want[i]) > 1e-12 {
				t.Errorf("%s: got %v, want %v", name, got, want)
				return
			}
		}
	}
	none := math.NaN()
	same("index", o.Assets[0].Changes, none, 0.04, 0)
	same("halted company", o.Assets[2].Closes, 100, none, 125)
	same("change after a halt", o.Assets[2].Changes, none, none, 0.25)
	same("size while halted, and before listing", []float64{o.Assets[2].Size(1), o.Assets[4].Size(1)}, 100, none)
	same("change on the first day listed", o.Assets[4].Changes, none, none, none)
	// Banks: 3 shares go from 100 to 110 and 1 share from 100 to 90, so 400 becomes 420.
	// The next day 420 becomes 429. The new company must not look like a huge rise.
	same("Banks", o.Sectors[0].Changes, none, 0.05, 429.0/420-1)
	same("Energy", o.Sectors[1].Changes, none, none, 0.25)
	if len(o.Sectors) != 2 || o.Sectors[0].Name != "Banks" {
		t.Errorf("sectors %+v, want Banks and then Energy", o.Sectors)
	}
}

func TestOptionsArePaired(t *testing.T) {
	option := func(asset string, expiry market.Date, strike float64, kind pricing.Kind) market.Option {
		return market.Option{Asset: asset, Expiry: expiry, Strike: strike, Kind: kind}
	}
	var got []string
	for _, p := range Options(market.Quotes{
		option("A", 9, 100, pricing.Put): {Ask: 5}, option("A", 9, 100, pricing.Call): {Ask: 4},
		option("A", 9, 90, pricing.Call): {Ask: 12}, option("A", 5, 110, pricing.Put): {Ask: 11},
		option("B", 5, 100, pricing.Put): {Ask: 1},
	}, "A") {
		text := func(quote *market.Quote) string {
			if quote == nil {
				return "none"
			}
			return fmt.Sprint(quote.Ask)
		}
		got = append(got, fmt.Sprint(int(p.Expiry), " ", p.Strike, " call ", text(p.Call), " put ", text(p.Put)))
	}
	want := "[5 110 call none put 11 9 90 call 12 put none 9 100 call 4 put 5]"
	if fmt.Sprint(got) != want {
		t.Errorf("got %v, want %s", got, want)
	}
}
