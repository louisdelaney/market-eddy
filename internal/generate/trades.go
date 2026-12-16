package generate

import (
	"fmt"
	"math/rand/v2"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

// tradeChance is how likely a new trade is on any day.
const tradeChance = 0.5

// trader makes up trades, using a few common strategies.
type trader struct {
	rng    *rand.Rand
	trades []portfolio.Trade
	held   map[market.Instrument]int
}

func makeTrades(rng *rand.Rand, days []market.Day) []portfolio.Trade {
	t := trader{rng: rng, held: map[market.Instrument]int{}}
	for _, day := range days {
		for instrument := range t.held {
			if instrument.Expires() <= day.Date {
				delete(t.held, instrument)
			}
		}
		if rng.Float64() >= tradeChance {
			continue
		}
		size := 5 * (1 + rng.IntN(6)) // 5 to 30 contracts
		switch rng.IntN(5) {
		case 0: // earn income, betting that the index stays in a range
			t.trade(day, 28, 0.95, pricing.Put, -size)
			t.trade(day, 28, 1.05, pricing.Call, -size)
		case 1: // insure against a fall
			t.trade(day, 60, 0.90, pricing.Put, size)
		case 2: // bet on a rise, with a limited gain to make it cheaper
			t.trade(day, 45, 1.00, pricing.Call, size)
			t.trade(day, 45, 1.05, pricing.Call, -size)
		case 3: // bet on a big move in either direction
			t.trade(day, 28, 1.00, pricing.Call, size)
			t.trade(day, 28, 1.00, pricing.Put, size)
		case 4:
			t.closeOne(day)
		}
	}
	return t.trades
}

// trade picks the first expiry at least minDays away and the strike nearest to a
// fraction of the index.
func (t *trader) trade(day market.Day, minDays int, strikeFraction float64, kind pricing.Kind, quantity int) {
	for _, expiry := range day.Date.MonthlyExpiries(expiryMonths) {
		if int(expiry-day.Date) >= minDays {
			strike := round(day.Index*strikeFraction/strikeStep, 0) * strikeStep
			t.execute(day, market.Option{Expiry: expiry, Strike: strike, Kind: kind}, quantity)
			return
		}
	}
}

// closeOne reverses one position that has not expired, if there is one.
func (t *trader) closeOne(day market.Day) {
	var open []market.Instrument
	for _, instrument := range market.InOrder(t.held) {
		if t.held[instrument] != 0 {
			open = append(open, instrument)
		}
	}
	if len(open) > 0 {
		instrument := open[t.rng.IntN(len(open))]
		t.execute(day, instrument, -t.held[instrument])
	}
}

// execute trades slightly worse than the closing price, as a cost of trading.
func (t *trader) execute(day market.Day, instrument market.Instrument, quantity int) {
	price := day.Prices[instrument]
	cost := max(0.05, toTick(price*0.005))
	if quantity < 0 {
		cost = -cost
	}
	t.held[instrument] += quantity
	t.trades = append(t.trades, portfolio.Trade{
		ID: fmt.Sprintf("T%04d", len(t.trades)+1), Date: day.Date, Instrument: instrument, Quantity: quantity,
		Price: max(0, toTick(price+cost)),
	})
}
