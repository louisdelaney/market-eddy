package alerts

import (
	"math"
	"reflect"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
)

var none = math.NaN()

// steady returns moves of 1% up and down in turn, after a first day without one.
func steady(days int) []float64 {
	moves := make([]float64, days)
	moves[0] = none
	for i := 1; i < days; i++ {
		moves[i] = 0.01 - 0.02*float64(i%2)
	}
	return moves
}

// small is a market with one company in a sector of its own.
func small(index, sector, company []float64) overview.Overview {
	o := overview.Overview{
		Assets: []overview.Asset{
			{Asset: market.Asset{Symbol: "IDX", Name: "The index"}, Changes: index},
			{Asset: market.Asset{Symbol: "A", Name: "Bank A", Sector: "Banks"}, Changes: company},
		},
		Sectors: []overview.Sector{{Name: "Banks", Changes: sector}},
	}
	for day := range index {
		o.Dates = append(o.Dates, market.Date(day))
	}
	return o
}

func TestNothingUnusual(t *testing.T) {
	if found := Find(small(steady(100), steady(100), steady(100))); len(found) != 0 {
		t.Errorf("got %+v", found)
	}
}

func TestACrashIsOneAlert(t *testing.T) {
	moves := steady(100)
	moves[50] = -0.06
	want := []Alert{{Date: 50, Symbol: "IDX", Name: "The index", Reason: "Fell 6.0%, 6.0 times its usual move", Score: 6}}
	if got := rounded(Find(small(moves, moves, moves))); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want only the index", got)
	}
}

func TestTheIndexHasALowerBar(t *testing.T) {
	still := make([]float64, 100)
	moves := steady(100)
	moves[50] = 0.045
	if got := Find(small(moves, moves, still)); len(got) != 1 || got[0].Symbol != "IDX" {
		t.Errorf("got %+v, want only the index", got)
	}
}

func TestCompaniesAreComparedWithTheirSector(t *testing.T) {
	still := make([]float64, 100)
	company := steady(100)
	company[40], company[60] = 0.08, none // news one day, and halted another
	want := []Alert{{Date: 40, Symbol: "A", Name: "Bank A", Reason: "8.0% ahead of its sector, 8.0 times the usual gap", Score: 8}}
	if got := rounded(Find(small(still, still, company))); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestTheMostUnusualComesFirst(t *testing.T) {
	index, company := steady(100), steady(100)
	index[50], company[50] = -0.06, 0.07
	got := Find(small(index, make([]float64, 100), company))
	if len(got) != 3 || got[0].Symbol != "A" { // the company, the index, and the sector against the index
		t.Errorf("got %+v, want three alerts with the company first", got)
	}
}

func TestNeedsEnoughHistory(t *testing.T) {
	moves := steady(100)
	moves[enough] = 0.5 // the day after there are 19 moves to compare with
	if times := timesUsual(moves)[enough]; times != 0 {
		t.Errorf("judged to be %g times the usual after only %d moves", times, enough-1)
	}
	moves = steady(100)
	moves[enough+1] = 0.5
	if times := timesUsual(moves)[enough+1]; times < 49 {
		t.Errorf("got %g times the usual, want about 50", times)
	}
}

func rounded(alerts []Alert) []Alert {
	for i := range alerts {
		alerts[i].Score = math.Round(alerts[i].Score*1000) / 1000
	}
	return alerts
}
