package generate

import (
	"fmt"
	"math"
	"math/rand/v2"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

const (
	tradeChance = 0.5 // of a new trade on any day
	indexChance = 0.4 // that a trade is in index options, not a company's
)

// trader makes up one portfolio's trades, using a few common strategies.
type trader struct {
	rng    *rand.Rand
	market *Market
	trades []portfolio.Trade
	held   map[market.Instrument]int
}

func makeTrades(rng *rand.Rand, m *Market) ([]portfolio.Trade, error) {
	t := trader{rng: rng, market: m, held: map[market.Instrument]int{}}
	for i := range m.days {
		if err := t.tradeOn(i); err != nil {
			return nil, err
		}
	}
	return t.trades, nil
}

func (t *trader) tradeOn(day int) error {
	today := t.market.days[day]
	for instrument := range t.held {
		if instrument.Expires() <= today.Date || t.held[instrument] == 0 {
			delete(t.held, instrument)
		}
	}
	if t.rng.Float64() >= tradeChance {
		return nil
	}

	symbol := indexSymbol
	if t.rng.Float64() >= indexChance {
		// Large companies are traded more, and they come first.
		u := t.rng.Float64()
		symbol = t.market.companies[int(u*u*float64(len(t.market.companies)))].asset.Symbol
	}
	quotes, err := t.market.quotesOn(day, symbol)
	if err != nil {
		return err
	}
	close, traded := today.Closes[symbol]
	if !traded {
		return nil
	}
	contracts := max(1, int(math.Round(between(t.rng, 1e6, 5e6)/(close*100)))) // $1m to $5m of the asset
	trade := func(minDays int, strikeFraction float64, kind pricing.Kind, quantity int) {
		for _, expiry := range expiries(today.Date) {
			if int(expiry-today.Date) >= minDays {
				step := strikeStep(t.market.days[0].Closes[symbol])
				strike := max(1, math.Round(close*strikeFraction/step)) * step
				t.execute(today.Date, market.Option{Asset: symbol, Expiry: expiry, Strike: strike, Kind: kind}, quantity, quotes)
				return
			}
		}
	}
	switch t.rng.IntN(5) {
	case 0: // earn income, betting that the price stays in a range
		trade(28, 0.95, pricing.Put, -contracts)
		trade(28, 1.05, pricing.Call, -contracts)
	case 1: // insure against a fall
		trade(60, 0.90, pricing.Put, contracts)
	case 2: // bet on a rise, with a limited gain to make it cheaper
		trade(45, 1.00, pricing.Call, contracts)
		trade(45, 1.05, pricing.Call, -contracts)
	case 3: // bet on a big move in either direction
		trade(28, 1.00, pricing.Call, contracts)
		trade(28, 1.00, pricing.Put, contracts)
	case 4:
		return t.closeOne(day)
	}
	return nil
}

// closeOne reverses one position, if there is one.
func (t *trader) closeOne(day int) error {
	open := market.InOrder(t.held)
	if len(open) == 0 {
		return nil
	}
	instrument := open[t.rng.IntN(len(open))]
	quotes, err := t.market.quotesOn(day, instrument.Underlying())
	if err != nil {
		return err
	}
	t.execute(t.market.days[day].Date, instrument, -t.held[instrument], quotes)
	return nil
}

// execute buys at the ask or sells at the bid. Nothing happens if there is no one to trade
// with.
func (t *trader) execute(date market.Date, instrument market.Instrument, quantity int, quotes market.Quotes) {
	quote, ok := quotes[instrument]
	price := quote.Ask
	if quantity < 0 {
		price = quote.Bid
	}
	if !ok || price == 0 {
		return
	}
	t.held[instrument] += quantity
	t.trades = append(t.trades, portfolio.Trade{
		ID: fmt.Sprintf("T%04d", len(t.trades)+1), Date: date, Instrument: instrument, Quantity: quantity, Price: price,
	})
}
