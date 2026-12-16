package generate

import (
	"math"
	"reflect"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

func newYear(t *testing.T, seed uint64) Year {
	t.Helper()
	y, err := NewYear(seed)
	if err != nil {
		t.Fatal(err)
	}
	return y
}

func TestYearIsRepeatable(t *testing.T) {
	if !reflect.DeepEqual(newYear(t, 1), newYear(t, 1)) {
		t.Error("the same seed gave different years")
	}
	if reflect.DeepEqual(newYear(t, 1).days, newYear(t, 2).days) {
		t.Error("different seeds gave the same year")
	}
}

func TestEveryTradeCanBeValued(t *testing.T) {
	for seed := range uint64(20) {
		y := newYear(t, seed)
		if len(y.trades) < 100 {
			t.Errorf("seed %d made only %d trades", seed, len(y.trades))
		}
		if _, err := portfolio.Value(y.days, y.trades); err != nil {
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
	y := newYear(t, 1)
	for i, day := range y.days {
		cause := y.causes[i]
		for instrument, want := range day.Prices {
			got, err := optionPrice(day, surface{cause.Volatility, cause.Skew}, instrument.(market.Option))
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-want) > 1e-9 {
				t.Fatalf("%s on %s: rebuilt %g, want %g", instrument, day.Date, got, want)
			}
		}
	}
}
