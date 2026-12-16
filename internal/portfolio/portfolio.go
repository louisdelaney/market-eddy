// Package portfolio works out what a set of trades holds and is worth each day.
package portfolio

import (
	"fmt"
	"slices"

	"derivatives-analysis/internal/market"
)

// Trade buys or sells one instrument.
type Trade struct {
	ID         string
	Date       market.Date
	Instrument market.Instrument
	Quantity   int     // negative when sold
	Price      float64 // points paid or received for each
}

// Position is one instrument held at the close of a day.
type Position struct {
	Instrument market.Instrument
	Quantity   int
	Price      float64 // points
	Value      float64 // dollars
	// Stale means there was no quote that day, so the price is the last one known.
	Stale bool
}

// Day is the state of the portfolio at the close of one day, in dollars.
type Day struct {
	Date      market.Date
	Positions []Position
	Value     float64 // of the positions
	Cash      float64 // received minus paid so far, from trades and expiries
	Total     float64 // value plus cash, which is the profit or loss since the start
	Change    float64 // in the total since the previous day
}

// QuoteLookup returns one day's closing quotes for derivatives on the given assets.
type QuoteLookup func(date market.Date, symbols []string) (market.Quotes, error)

type holding struct {
	quantity int
	price    float64 // the last one known
}

// History follows the portfolio through every day. Positions are valued halfway between the
// bid and the ask, and pay out in cash when they expire. Cash earns no interest.
func History(days []market.Day, trades []Trade, quotes QuoteLookup) ([]Day, error) {
	byDate := map[market.Date][]Trade{}
	for _, t := range trades {
		byDate[t.Date] = append(byDate[t.Date], t)
	}

	var history []Day
	var cash, previous float64
	held := map[market.Instrument]holding{}
	closes := map[string]float64{} // the last one known for each asset

	// settle pays out everything that expired by a date, using the last known closes.
	settle := func(by market.Date) error {
		for _, instrument := range market.InOrder(held) {
			if instrument.Expires() > by {
				continue
			}
			close, ok := closes[instrument.Underlying()]
			if !ok {
				return fmt.Errorf("%s expired, but %s never had a price", instrument, instrument.Underlying())
			}
			cash += float64(held[instrument].quantity) * instrument.Payoff(close) * instrument.PointValue()
			delete(held, instrument)
		}
		return nil
	}

	for _, day := range days {
		// An expiry date can fall on a holiday. It then uses the last close before it.
		if err := settle(day.Date - 1); err != nil {
			return nil, err
		}
		for symbol, close := range day.Closes {
			closes[symbol] = close
		}

		for _, t := range byDate[day.Date] {
			if t.Instrument.Expires() < t.Date {
				return nil, fmt.Errorf("trade %s is in something that has already expired: %s", t.ID, t.Instrument)
			}
			h := held[t.Instrument]
			held[t.Instrument] = holding{h.quantity + t.Quantity, t.Price}
			cash -= float64(t.Quantity) * t.Price * t.Instrument.PointValue()
			if held[t.Instrument].quantity == 0 {
				delete(held, t.Instrument)
			}
		}
		delete(byDate, day.Date)
		if err := settle(day.Date); err != nil {
			return nil, err
		}

		result := Day{Date: day.Date, Cash: cash}
		closing, err := lookUp(day.Date, held, quotes)
		if err != nil {
			return nil, err
		}
		for _, instrument := range market.InOrder(held) {
			h := held[instrument]
			quote, ok := closing[instrument]
			if ok {
				h.price = quote.Mid()
				held[instrument] = h
			}
			value := float64(h.quantity) * h.price * instrument.PointValue()
			result.Positions = append(result.Positions, Position{instrument, h.quantity, h.price, value, !ok})
			result.Value += value
		}
		result.Total = result.Value + result.Cash
		result.Change = result.Total - previous
		previous = result.Total
		history = append(history, result)
	}

	for _, t := range trades {
		if _, unused := byDate[t.Date]; unused {
			return nil, fmt.Errorf("trade %s is on %s, which is not a trading day", t.ID, t.Date)
		}
	}
	return history, nil
}

// lookUp gets quotes only for the assets that are needed, because a whole market is large.
func lookUp(date market.Date, held map[market.Instrument]holding, quotes QuoteLookup) (market.Quotes, error) {
	var symbols []string
	for _, instrument := range market.InOrder(held) {
		if symbol := instrument.Underlying(); !slices.Contains(symbols, symbol) {
			symbols = append(symbols, symbol)
		}
	}
	if len(symbols) == 0 {
		return nil, nil
	}
	return quotes(date, symbols)
}
