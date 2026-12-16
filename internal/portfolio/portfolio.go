// Package portfolio works out what a set of option trades is worth each day.
package portfolio

import (
	"fmt"
	"slices"
	"strconv"

	"derivatives-analysis/internal/csvfile"
	"derivatives-analysis/internal/market"
)

// Multiplier is how many dollars one index point is worth for one contract.
const Multiplier = 100

// Trade buys or sells one kind of contract.
type Trade struct {
	ID       string
	Date     market.Date
	Contract market.Contract
	Quantity int     // contracts, negative when sold
	Price    float64 // index points paid or received for each
}

var tradeHeader = []string{"trade_id", "date", "expiry", "strike", "kind", "quantity", "price"}

func SaveTrades(path string, trades []Trade) error {
	var rows [][]string
	for _, t := range trades {
		row := append([]string{t.ID, t.Date.String()}, t.Contract.Fields()...)
		rows = append(rows, append(row, strconv.Itoa(t.Quantity), csvfile.Number(t.Price)))
	}
	return csvfile.Write(path, tradeHeader, rows)
}

func LoadTrades(path string) ([]Trade, error) {
	var trades []Trade
	err := csvfile.Read(path, tradeHeader, func(row []string) error {
		date, err := market.ParseDate(row[1])
		if err != nil {
			return err
		}
		contract, err := market.ParseContract(row[2:5])
		if err != nil {
			return err
		}
		quantity, err := strconv.Atoi(row[5])
		if err != nil {
			return fmt.Errorf("%q is not a whole number", row[5])
		}
		price, err := csvfile.Numbers(row[6])
		if err != nil {
			return err
		}
		trades = append(trades, Trade{row[0], date, contract, quantity, price[0]})
		return nil
	})
	return trades, err
}

// DayValue is the state of the portfolio at the close of one day, in dollars.
type DayValue struct {
	Date    market.Date
	Open    int     // different contracts held
	Options float64 // what the open contracts are worth
	Cash    float64 // received minus paid so far, from trades and expiries
	Total   float64 // options plus cash, which is the profit or loss since the start
	Change  float64 // in the total since the previous day
}

// Value follows the portfolio through every day. Contracts are valued at their closing
// price, and pay out in cash on their expiry date. Cash earns no interest.
func Value(days []market.Day, trades []Trade) ([]DayValue, error) {
	byDate := map[market.Date][]Trade{}
	for _, t := range trades {
		byDate[t.Date] = append(byDate[t.Date], t)
	}

	var values []DayValue
	held := map[market.Contract]int{}
	var cash, previous float64
	for _, day := range days {
		for _, t := range byDate[day.Date] {
			if t.Contract.Expiry <= t.Date {
				return nil, fmt.Errorf("trade %s is in an option that has already expired: %s", t.ID, t.Contract)
			}
			held[t.Contract] += t.Quantity
			cash -= float64(t.Quantity) * t.Price * Multiplier
		}
		delete(byDate, day.Date)

		var options float64
		for _, contract := range inOrder(held) {
			quantity := held[contract]
			if quantity == 0 {
				delete(held, contract)
				continue
			}
			price, ok := day.Options[contract]
			if !ok {
				return nil, fmt.Errorf("no price for %s on %s", contract, day.Date)
			}
			worth := float64(quantity) * price * Multiplier
			if contract.Expiry == day.Date {
				cash += worth
				delete(held, contract)
			} else {
				options += worth
			}
		}

		total := options + cash
		values = append(values, DayValue{day.Date, len(held), options, cash, total, total - previous})
		previous = total
	}

	for _, t := range trades {
		if _, unused := byDate[t.Date]; unused {
			return nil, fmt.Errorf("trade %s is on %s, which has no market data", t.ID, t.Date)
		}
	}
	return values, nil
}

// inOrder lists contracts in a fixed order, so that rounding is the same on every run.
func inOrder(held map[market.Contract]int) []market.Contract {
	contracts := make([]market.Contract, 0, len(held))
	for c := range held {
		contracts = append(contracts, c)
	}
	slices.SortFunc(contracts, market.Contract.Compare)
	return contracts
}

var valueHeader = []string{"date", "open_contracts", "options", "cash", "total", "change"}

// SaveValues writes daily values, rounded to the cent.
func SaveValues(path string, values []DayValue) error {
	dollars := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	var rows [][]string
	for _, v := range values {
		rows = append(rows, []string{
			v.Date.String(), strconv.Itoa(v.Open), dollars(v.Options), dollars(v.Cash), dollars(v.Total), dollars(v.Change),
		})
	}
	return csvfile.Write(path, valueHeader, rows)
}
