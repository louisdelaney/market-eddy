package generate

import (
	"math"
	"reflect"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
	"derivatives-analysis/internal/source/sourcetest"
)

func newMarket(t *testing.T, o Options) *Market {
	t.Helper()
	m, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMarketIsRepeatable(t *testing.T) {
	small := Options{Seed: 1, Companies: 30, Days: 60}
	if !reflect.DeepEqual(newMarket(t, small), newMarket(t, small)) {
		t.Error("the same options gave different markets")
	}
	other := small
	other.Seed = 2
	if reflect.DeepEqual(newMarket(t, small).days, newMarket(t, other).days) {
		t.Error("different seeds gave the same market")
	}
}

func TestSmallMarketIsPartOfALargerOne(t *testing.T) {
	small := newMarket(t, Options{Seed: 1, Companies: 30, Days: 20})
	large := newMarket(t, Options{Seed: 1, Companies: 90, Days: 50})
	for i, day := range small.days {
		for _, c := range small.companies {
			symbol := c.asset.Symbol
			if day.Closes[symbol] != large.days[i].Closes[symbol] {
				t.Fatalf("%s on %s differs", symbol, day.Date)
			}
		}
	}
}

func TestIndexFollowsItsCompanies(t *testing.T) {
	m := newMarket(t, Options{Seed: 1, Companies: 500, Days: 252})
	for i, day := range m.days {
		var size float64
		for j, c := range m.companies {
			size += c.asset.SharesOutstanding * m.hidden[i].prices[j]
		}
		if want := size * startIndex / marketSize; math.Abs(want-day.Closes[indexSymbol]) > 0.006 {
			t.Fatalf("%s: the index is %g, but its companies give %g", day.Date, day.Closes[indexSymbol], want)
		}
	}
	if start := m.days[0].Closes[indexSymbol]; math.Abs(start-startIndex) > 0.1 {
		t.Errorf("the index starts at %g, want about %d", start, startIndex)
	}
}

// The answer key must account for every move of every company.
func TestCausesExplainEveryMove(t *testing.T) {
	m := newMarket(t, Options{Seed: 1, Companies: 100, Days: 252})
	for day := 1; day < len(m.days); day++ {
		h := m.hidden[day]
		for i, c := range m.companies {
			symbol := c.asset.Symbol
			move := c.beta*h.market.move + h.sectors[i%len(sectors)].move + h.own[i].move
			want := m.hidden[day-1].prices[i] * math.Exp(move)
			got, traded := m.days[day].Closes[symbol]
			if traded == h.halted[i] {
				t.Fatalf("%s on %s: traded %v, halted %v", symbol, m.days[day].Date, traded, h.halted[i])
			}
			if traded && math.Abs(got-want) > 0.0051 {
				t.Fatalf("%s on %s: closed at %g, but the causes give %g", symbol, m.days[day].Date, got, want)
			}
		}
	}
}

func TestKeepsToTheRulesForSources(t *testing.T) {
	for seed := range uint64(5) {
		m := newMarket(t, Options{Seed: seed, Companies: 60, Days: 252})
		sourcetest.CheckMarket(t, m)
		sourcetest.CheckTrades(t, m, m)
		if len(m.trades) < 100 {
			t.Errorf("seed %d made only %d trades", seed, len(m.trades))
		}
	}
}

// Buying at the ask or selling at the bid must never beat the exact value, so the quotes
// cannot allow a risk-free profit either.
func TestQuotesSurroundTheExactValue(t *testing.T) {
	m := newMarket(t, Options{Seed: 1, Companies: 60, Days: 100})
	for _, day := range []int{0, 50, 99} {
		quotes, err := m.quotesOn(day)
		if err != nil {
			t.Fatal(err)
		}
		checked := 0
		for _, c := range m.chains(day) {
			err := c.each(func(o market.Option, value, _, _ float64) {
				checked++
				if q := quotes[o]; q.Bid > value+1e-9 || q.Ask < value-1e-9 {
					t.Errorf("%s is worth %g, but is quoted at %g to %g", o, value, q.Bid, q.Ask)
				}
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		if checked != len(quotes) {
			t.Errorf("%d options but %d quotes", checked, len(quotes))
		}
	}
}

// Prices must not allow a risk-free profit, even in extreme conditions. These are the exact
// prices, before they are rounded to the cent.
func TestOptionsHaveNoArbitrage(t *testing.T) {
	const forward = 100.0
	for _, s := range []smile{indexSmile(minSkew), indexSmile(maxSkew), companySmile(minSkew), companySmile(maxSkew)} {
		for _, volatility := range []float64{0.06, 0.16, 0.4, 0.9, 1.5} {
			// With no interest or dividends, only the volatility affects the result.
			call := func(strike, years float64) float64 {
				variance := expectedVariance(volatility, marketVolatility, years)
				v, err := pricing.Value(pricing.Inputs{
					Kind: pricing.Call, Price: forward, Strike: strike, Years: years,
					Volatility: s.volatility(strike, forward, years, variance),
				})
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			const step, tolerance = 0.5, 1e-10
			for _, days := range []float64{1, 7, 30, 90, 240} {
				for strike := 50.0; strike <= 160; strike += step {
					years := days / 365
					below, here, above := call(strike-step, years), call(strike, years), call(strike+step, years)
					switch {
					case here > below+tolerance || below-here > step+tolerance:
						t.Fatalf("%+v, volatility %g, %g days, strike %g: call spread is mispriced", s, volatility, days, strike)
					case below-2*here+above < -tolerance:
						t.Fatalf("%+v, volatility %g, %g days, strike %g: butterfly has a negative price", s, volatility, days, strike)
					case call(strike, (days+1)/365) < here-tolerance:
						t.Fatalf("%+v, volatility %g, %g days, strike %g: a longer option is cheaper", s, volatility, days, strike)
					}
				}
			}
		}
	}
}

func TestRejectsBadSizes(t *testing.T) {
	for _, o := range []Options{{1, 5, 20}, {1, 20_000, 20}, {1, 50, 0}, {1, 50, 1_000_000}} {
		if _, err := New(o); err == nil {
			t.Errorf("no error for %+v", o)
		}
	}
}
