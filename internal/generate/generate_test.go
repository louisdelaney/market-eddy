package generate

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

func run(t *testing.T, seed uint64) Result {
	t.Helper()
	r, err := Run(seed)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRunIsRepeatable(t *testing.T) {
	if !reflect.DeepEqual(run(t, 1), run(t, 1)) {
		t.Error("the same seed gave different years")
	}
	if reflect.DeepEqual(run(t, 1).Days, run(t, 2).Days) {
		t.Error("different seeds gave the same year")
	}
}

// The committed data must be what the code makes, so the two can never drift apart.
func TestCommittedDataIsUpToDate(t *testing.T) {
	fresh := t.TempDir()
	if err := run(t, 1).Save(fresh); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(fresh)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		want, err := os.ReadFile(filepath.Join(fresh, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join("../../data", f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("data/%s is out of date: run `go run . generate -out data`", f.Name())
		}
	}
}

func TestEveryTradeCanBeValued(t *testing.T) {
	for seed := range uint64(20) {
		r := run(t, seed)
		if len(r.Trades) < 100 {
			t.Errorf("seed %d made only %d trades", seed, len(r.Trades))
		}
		if _, err := portfolio.Value(r.Days, r.Trades); err != nil {
			t.Errorf("seed %d: %v", seed, err)
		}
	}
}

// Prices must not allow a risk-free profit, even in extreme conditions. These are the
// exact prices, before they are rounded to the nearest 0.05.
func TestSurfaceHasNoArbitrage(t *testing.T) {
	const forward = 5000.0
	// With no interest or dividends, only the volatility surface affects the result.
	call := func(s surface, strike, years float64) float64 {
		p, err := pricing.Price(pricing.Inputs{
			Kind: pricing.Call, Index: forward, Strike: strike, Years: years, Volatility: s.at(strike, forward, years),
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	const step, tolerance = 25, 1e-9
	for _, volatility := range []float64{0.07, 0.16, 0.4, 0.9} {
		for _, skew := range []float64{minSkew, startSkew, maxSkew} {
			s := surface{volatility, skew}
			for _, days := range []float64{1, 7, 30, 60, 120} {
				for strike := 2500.0; strike <= 8000; strike += step {
					years := days / 365
					below, here, above := call(s, strike-step, years), call(s, strike, years), call(s, strike+step, years)
					switch {
					case here > below+tolerance || below-here > step+tolerance:
						t.Fatalf("%+v, %g days, strike %g: call spread is mispriced", s, days, strike)
					case below-2*here+above < -tolerance:
						t.Fatalf("%+v, %g days, strike %g: butterfly has a negative price", s, days, strike)
					case call(s, strike, (days+1)/365) < here-tolerance:
						t.Fatalf("%+v, %g days, strike %g: a longer option is cheaper", s, days, strike)
					}
				}
			}
		}
	}
}

// The saved answer key and market data must be enough to rebuild every option price.
func TestAnswerKeyExplainsEveryPrice(t *testing.T) {
	r := run(t, 1)
	for i, day := range r.Days {
		cause := r.Causes[i]
		for c, want := range day.Options {
			got, err := optionPrice(day, surface{cause.Volatility, cause.Skew}, c)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-want) > 1e-9 {
				t.Fatalf("%s on %s: rebuilt %g, want %g", c, day.Date, got, want)
			}
		}
	}
}
