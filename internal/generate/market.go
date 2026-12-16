// Package generate makes up a year of index option prices and a portfolio that trades them.
//
// Nothing here is real. Because the market is made up, the cause of every price change is
// known, and is saved as an answer key.
package generate

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

const (
	tradingDays = 252 // in a year
	dayLength   = 1.0 / tradingDays

	startIndex    = 5000
	startRate     = 0.04
	dividendYield = 0.015
	riskPremium   = 0.04 // extra yearly return for holding the index
	startSkew     = 0.8

	// How much each input moves, as a yearly standard deviation.
	volatilityMoves = 1.0 // relative to the level of volatility
	rateMoves       = 0.008
	skewMoves       = 0.6
	// Volatility usually rises when the index falls.
	indexVolatilityLink = -0.7

	crashesPerYear = 4

	strikeStep   = 100
	expiryMonths = 4
)

var firstDay = market.NewDate(2025, time.January, 2)

// Cause is the answer key for one day: the hidden inputs behind its option prices.
type Cause struct {
	Date       market.Date
	Volatility float64
	Skew       float64
	Crash      bool // a sudden fall was added on top of the normal move
}

// makeMarket returns a year of market data and its answer key.
func makeMarket(rng *rand.Rand) ([]market.Day, []Cause, error) {
	index, rate := float64(startIndex), startRate
	s := surface{longRunVolatility, startSkew}
	listed := map[market.Date]strikeRange{}

	var days []market.Day
	var causes []Cause
	crash := false
	for date := firstDay; len(days) < tradingDays; date++ {
		if date.Weekend() {
			continue
		}
		if len(days) > 0 {
			index, rate, s, crash = nextDay(rng, index, rate, s)
		}
		day := market.Day{Date: date, Index: index, Rate: rate, DividendYield: dividendYield}
		var err error
		if day.Options, err = optionPrices(day, s, listed); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", date, err)
		}
		days = append(days, day)
		causes = append(causes, Cause{date, s.volatility, s.skew, crash})
	}
	return days, causes, nil
}

func nextDay(rng *rand.Rand, index, rate float64, s surface) (float64, float64, surface, bool) {
	scale := math.Sqrt(dayLength)
	indexShock := rng.NormFloat64()
	volatilityShock := indexVolatilityLink*indexShock +
		math.Sqrt(1-indexVolatilityLink*indexVolatilityLink)*rng.NormFloat64()

	growth := (rate - dividendYield + riskPremium - s.volatility*s.volatility/2) * dayLength
	move := growth + s.volatility*scale*indexShock
	logVolatility := math.Log(s.volatility)
	logVolatility += reversion*(math.Log(longRunVolatility)-logVolatility)*dayLength + volatilityMoves*scale*volatilityShock

	crash := rng.Float64() < crashesPerYear*dayLength
	if crash {
		move -= between(rng, 0.02, 0.05)
		logVolatility += between(rng, 0.2, 0.4)
	}

	// Rounding here means the saved files hold the exact values used to price the options.
	index = round(index*math.Exp(move), 2)
	rate = round(clamp(rate+rateMoves*scale*rng.NormFloat64(), 0.001, 0.15), 5)
	s.volatility = round(clamp(math.Exp(logVolatility), 0.07, 0.9), 5)
	s.skew += reversion*(startSkew-s.skew)*dayLength + skewMoves*scale*rng.NormFloat64()
	s.skew = round(clamp(s.skew, minSkew, maxSkew), 5)
	return index, rate, s, crash
}

type strikeRange struct{ low, high int }

// optionPrices prices every listed option. Strikes cover 80% to 120% of the index, and
// stay listed until they expire, even if the index moves away.
func optionPrices(day market.Day, s surface, listed map[market.Date]strikeRange) (map[market.Contract]float64, error) {
	low := int(math.Ceil(day.Index*0.8/strikeStep)) * strikeStep
	high := int(math.Floor(day.Index*1.2/strikeStep)) * strikeStep

	prices := map[market.Contract]float64{}
	for _, expiry := range day.Date.MonthlyExpiries(expiryMonths) {
		strikes, ok := listed[expiry]
		if !ok {
			strikes = strikeRange{low, high}
		}
		strikes = strikeRange{min(strikes.low, low), max(strikes.high, high)}
		listed[expiry] = strikes

		for strike := strikes.low; strike <= strikes.high; strike += strikeStep {
			for _, kind := range []pricing.Kind{pricing.Call, pricing.Put} {
				c := market.Contract{Expiry: expiry, Strike: float64(strike), Kind: kind}
				price, err := optionPrice(day, s, c)
				if err != nil {
					return nil, err
				}
				prices[c] = price
			}
		}
	}
	return prices, nil
}

func optionPrice(day market.Day, s surface, c market.Contract) (float64, error) {
	years := day.Date.YearsUntil(c.Expiry)
	in := pricing.Inputs{
		Kind: c.Kind, Index: day.Index, Strike: c.Strike, Years: years,
		Rate: day.Rate, DividendYield: day.DividendYield,
	}
	if years == 0 {
		price, err := pricing.Price(in)
		return round(price, 2), err
	}
	forward := day.Index * math.Exp((day.Rate-day.DividendYield)*years)
	in.Volatility = s.at(c.Strike, forward, years)
	price, err := pricing.Price(in)
	return toTick(price), err
}

// toTick rounds to the nearest 0.05, the smallest price step.
func toTick(price float64) float64 { return math.Round(price*20) / 20 }

func round(v float64, decimals int) float64 {
	scale := math.Pow10(decimals)
	return math.Round(v*scale) / scale
}

func clamp(v, low, high float64) float64 { return min(max(v, low), high) }

func between(rng *rand.Rand, low, high float64) float64 { return low + rng.Float64()*(high-low) }
