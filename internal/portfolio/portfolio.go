// Package portfolio works out what a set of trades holds and is worth each day.
package portfolio

import (
	"errors"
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
	Price      float64 // index points paid or received for each
}

// DayValue is the state of the portfolio at the close of one day, in dollars.
type DayValue struct {
	Date      market.Date
	Open      int     // different instruments held
	Positions float64 // what they are worth
	Cash      float64 // received minus paid so far, from trades and expiries
	Total     float64 // positions plus cash, which is the profit or loss since the start
	Change    float64 // in the total since the previous day
}

// Value follows the portfolio through every day. Instruments are valued at their closing
// price, and pay out in cash on the day they expire. Cash earns no interest.
func Value(days []market.Day, trades []Trade) ([]DayValue, error) {
	byDate := map[market.Date][]Trade{}
	for _, t := range trades {
		byDate[t.Date] = append(byDate[t.Date], t)
	}

	var values []DayValue
	held := map[market.Instrument]int{}
	var cash, previous float64
	for _, day := range days {
		for _, t := range byDate[day.Date] {
			if t.Instrument.Expires() <= t.Date {
				return nil, fmt.Errorf("trade %s is in something that has already expired: %s", t.ID, t.Instrument)
			}
			held[t.Instrument] += t.Quantity
			cash -= float64(t.Quantity) * t.Price * t.Instrument.PointValue()
		}
		delete(byDate, day.Date)

		var positions float64
		for _, instrument := range market.InOrder(held) {
			quantity := held[instrument]
			if quantity == 0 {
				delete(held, instrument)
				continue
			}
			price, ok := day.Prices[instrument]
			if !ok {
				return nil, noPrice(instrument, day.Date)
			}
			worth := float64(quantity) * price * instrument.PointValue()
			if instrument.Expires() == day.Date {
				cash += worth
				delete(held, instrument)
			} else {
				positions += worth
			}
		}

		total := positions + cash
		values = append(values, DayValue{day.Date, len(held), positions, cash, total, total - previous})
		previous = total
	}

	for _, t := range trades {
		if _, unused := byDate[t.Date]; unused {
			return nil, fmt.Errorf("trade %s is on %s, which has no market data", t.ID, t.Date)
		}
	}
	return values, nil
}

// Position is one instrument held at the close of a day.
type Position struct {
	Instrument market.Instrument
	Quantity   int
	Price      float64 // index points
	Value      float64 // dollars
}

// ErrNoMarketData means a date is not a trading day, or is outside the data.
var ErrNoMarketData = errors.New("no market data")

// Positions returns what is held at the close of one day, in a fixed order.
func Positions(days []market.Day, trades []Trade, date market.Date) ([]Position, error) {
	i := slices.IndexFunc(days, func(d market.Day) bool { return d.Date == date })
	if i < 0 {
		return nil, fmt.Errorf("%w for %s", ErrNoMarketData, date)
	}
	held := map[market.Instrument]int{}
	for _, t := range trades {
		if t.Date <= date && t.Instrument.Expires() > date {
			held[t.Instrument] += t.Quantity
		}
	}
	var positions []Position
	for _, instrument := range market.InOrder(held) {
		quantity := held[instrument]
		if quantity == 0 {
			continue
		}
		price, ok := days[i].Prices[instrument]
		if !ok {
			return nil, noPrice(instrument, date)
		}
		positions = append(positions, Position{
			instrument, quantity, price, float64(quantity) * price * instrument.PointValue(),
		})
	}
	return positions, nil
}

func noPrice(i market.Instrument, date market.Date) error {
	return fmt.Errorf("no price for %s on %s", i, date)
}
