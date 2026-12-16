package generate

import (
	"math"
	"math/rand/v2"
	"slices"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

// strikeReach is how far from the price options are listed, in each direction.
const strikeReach = 0.3

// companySmile is milder than the index's, as it is for real companies.
func companySmile(skew float64) smile { return smile{size: 0.6 * skew, tilt: -0.4} }

func indexSmile(skew float64) smile { return smile{size: skew, tilt: -0.7} }

// marketVariance, sectorVariance and ownVariance are how much each cause of price moves is
// expected to add up to an expiry, including sudden shocks. The causes are independent, so
// their variances can be added together.
func marketVariance(h hiddenDay, years float64) float64 {
	return expectedVariance(h.market.volatility, marketVolatility, years) + crashes.variance()*years
}

func sectorVariance(years float64) float64 {
	return (sectorVolatility*sectorVolatility + sectorShocks.variance()) * years
}

func ownVariance(c company, own cause, years float64) float64 {
	return expectedVariance(own.volatility, c.ownVolatility, years) + companyNews.variance()*years
}

func companyVariance(c company, own cause, h hiddenDay, years float64) float64 {
	return c.beta*c.beta*marketVariance(h, years) + sectorVariance(years) + ownVariance(c, own, years)
}

// indexVariance follows from the companies: moves they share stay, and the rest mostly
// cancel out. This keeps index options consistent with options on the companies.
func indexVariance(companies []company, index float64, h hiddenDay, years float64) float64 {
	var beta, own float64
	sectorWeights := make([]float64, len(sectors))
	for i, c := range companies {
		weight := c.weight(h.prices[i], index)
		beta += weight * c.beta
		sectorWeights[i%len(sectors)] += weight
		own += weight * weight * ownVariance(c, h.own[i], years)
	}
	total := beta*beta*marketVariance(h, years) + own
	for _, weight := range sectorWeights {
		total += weight * weight * sectorVariance(years)
	}
	return total
}

// listing is an expiry date and the first day on which its options were listed.
type listing struct {
	expiry market.Date
	since  int
}

// listings returns the expiries on offer on the last of the given days.
func listings(days []market.Day) []listing {
	last := len(days) - 1
	var result []listing
	for _, expiry := range expiries(days[last].Date) {
		result = append(result, listing{expiry, last})
	}
	open := len(result)
	for day := last - 1; day >= 0 && open > 0; day-- {
		offered := expiries(days[day].Date)
		open = 0
		for i := range result {
			if result[i].since == day+1 && slices.Contains(offered, result[i].expiry) {
				result[i].since = day
				open++
			}
		}
	}
	return result
}

// chain is everything needed to quote the options on one asset on one day.
type chain struct {
	asset    market.Asset
	today    market.Day
	day      int // today's number, counting from zero
	listings []listing
	price    func(day int) float64 // the asset's, on any day up to today
	smile    smile
	variance func(years float64) float64 // expected up to an expiry
	// activity is roughly how many contracts trade on an ordinary day.
	activity float64
	random   *rand.Rand
}

// each visits every listed option with its exact value, before any trading costs. It also
// gives how far away the strike is, and how far the price typically moves before expiry.
func (c chain) each(visit func(o market.Option, value, away, typical float64)) error {
	price, step := c.price(c.day), strikeStep(c.price(0))
	for _, l := range c.listings {
		years := c.today.Date.YearsUntil(l.expiry)
		forward := price * math.Exp((c.today.Rate-c.asset.DividendYield)*years)
		var variance float64
		if years > 0 {
			variance = c.variance(years)
		}
		// Strikes are added as the price moves, and stay listed until they expire.
		lowest, highest := price, price
		for day := l.since; day < c.day; day++ {
			lowest, highest = min(lowest, c.price(day)), max(highest, c.price(day))
		}
		first := max(1, int(math.Ceil(lowest*(1-strikeReach)/step)))
		for n := first; float64(n)*step <= highest*(1+strikeReach); n++ {
			in := pricing.Inputs{
				Price: price, Strike: float64(n) * step, Years: years,
				Rate: c.today.Rate, DividendYield: c.asset.DividendYield,
			}
			if years > 0 {
				in.Volatility = c.smile.volatility(in.Strike, forward, years, variance)
			}
			away := math.Log(in.Strike / forward)
			for _, kind := range []pricing.Kind{pricing.Call, pricing.Put} {
				in.Kind = kind
				value, err := pricing.Value(in)
				if err != nil {
					return err
				}
				visit(market.Option{Asset: c.asset.Symbol, Expiry: l.expiry, Strike: in.Strike, Kind: kind}, value, away, math.Sqrt(variance))
			}
		}
	}
	return nil
}

// addQuotes makes a quote for every option. The exact value is always between the bid and
// the ask, but rarely in the middle. Options trade most when their strike is near the price
// and they expire soon, and the less they trade, the wider apart the bid and ask are.
func (c chain) addQuotes(quotes market.Quotes) error {
	quiet := clamp(math.Pow(2e5/c.activity, 0.3), 0.5, 4)
	price := c.price(c.day)
	return c.each(func(o market.Option, value, away, typical float64) {
		distance := away / max(typical, 0.01)
		// The uncertain part of the value is harder to price than what it would pay out today.
		certain := min(value, o.Payoff(price))
		uncertain := value - certain
		gap := tick(value) + quiet*(0.01+0.02*uncertain+0.002*certain)*(1+min(distance*distance/4, 3))
		below := gap * between(c.random, 0.3, 0.7)
		bid := max(0, math.Floor((value-below)/tick(value-below))*tick(value-below))
		ask := math.Ceil((value+gap-below)/tick(value)) * tick(value)

		busy := 0.015 * c.activity / (1 + 12*c.today.Date.YearsUntil(o.Expiry))
		// Open interest builds up over months, so it covers strikes that no longer trade.
		built := away / max(typical, 0.1)
		quotes[o] = market.Quote{
			Bid: round(bid, 2), Ask: round(ask, 2),
			Volume:       around(c.random, busy*math.Exp(-distance*distance/2), 1.2),
			OpenInterest: around(c.random, 8*busy*math.Exp(-built*built/2), 0.8),
		}
	})
}

// around returns a random whole number that averages the expected one. Most are smaller, and
// a few are much larger.
func around(random *rand.Rand, expected, spread float64) int {
	return int(expected * math.Exp(spread*random.NormFloat64()-spread*spread/2))
}

// tick is the smallest price step: a cent for cheap options and five cents for others.
func tick(price float64) float64 {
	if price < 3 {
		return 0.01
	}
	return 0.05
}

// strikeStep is the gap between strikes: a round number near 2.5% of the first price.
func strikeStep(price float64) float64 {
	steps := []float64{0.5, 1, 2.5, 5, 10, 25, 50, 100}
	best := steps[0]
	for _, step := range steps {
		if math.Abs(step-price*0.025) < math.Abs(best-price*0.025) {
			best = step
		}
	}
	return best
}
