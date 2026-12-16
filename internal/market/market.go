// Package market holds daily market data for one stock index and the options on it.
package market

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"

	"derivatives-analysis/internal/csvfile"
	"derivatives-analysis/internal/pricing"
)

// Contract identifies one listed option.
type Contract struct {
	Expiry Date
	Strike float64
	Kind   pricing.Kind
}

func (c Contract) String() string {
	return fmt.Sprintf("%s %s %s", c.Expiry, csvfile.Number(c.Strike), c.Kind)
}

// Compare orders contracts by expiry, then strike, then kind.
func (c Contract) Compare(other Contract) int {
	return cmp.Or(
		cmp.Compare(c.Expiry, other.Expiry),
		cmp.Compare(c.Strike, other.Strike),
		cmp.Compare(c.Kind, other.Kind),
	)
}

// Day is what everyone can see at the close of one trading day.
type Day struct {
	Date          Date
	Index         float64
	Rate          float64 // yearly, continuously compounded
	DividendYield float64 // yearly, continuously compounded
	// Options holds the closing price of every listed option, in index points. On its
	// expiry date, an option's price is the amount it pays out.
	Options map[Contract]float64
}

// Contracts returns the day's listed options in a fixed order.
func (d Day) Contracts() []Contract {
	contracts := make([]Contract, 0, len(d.Options))
	for c := range d.Options {
		contracts = append(contracts, c)
	}
	slices.SortFunc(contracts, Contract.Compare)
	return contracts
}

const (
	marketFile  = "market.csv"
	optionsFile = "options.csv"
)

var (
	marketHeader  = []string{"date", "index", "rate", "dividend_yield"}
	optionsHeader = []string{"date", "expiry", "strike", "kind", "price"}
)

// Save writes market.csv and options.csv to an existing folder.
func Save(dir string, days []Day) error {
	var market, options [][]string
	for _, d := range days {
		market = append(market, []string{
			d.Date.String(), csvfile.Number(d.Index), csvfile.Number(d.Rate), csvfile.Number(d.DividendYield),
		})
		for _, c := range d.Contracts() {
			options = append(options, append([]string{d.Date.String()}, append(c.Fields(), csvfile.Number(d.Options[c]))...))
		}
	}
	if err := csvfile.Write(filepath.Join(dir, marketFile), marketHeader, market); err != nil {
		return err
	}
	return csvfile.Write(filepath.Join(dir, optionsFile), optionsHeader, options)
}

// Load reads the files written by Save. Days are returned in date order.
func Load(dir string) ([]Day, error) {
	var days []Day
	err := csvfile.Read(filepath.Join(dir, marketFile), marketHeader, func(row []string) error {
		date, err := ParseDate(row[0])
		if err != nil {
			return err
		}
		if len(days) > 0 && date <= days[len(days)-1].Date {
			return fmt.Errorf("%s is out of order", date)
		}
		n, err := csvfile.Numbers(row[1:]...)
		if err != nil {
			return err
		}
		days = append(days, Day{date, n[0], n[1], n[2], map[Contract]float64{}})
		return nil
	})
	if err != nil {
		return nil, err
	}

	byDate := map[Date]Day{}
	for _, d := range days {
		byDate[d.Date] = d
	}
	err = csvfile.Read(filepath.Join(dir, optionsFile), optionsHeader, func(row []string) error {
		date, err := ParseDate(row[0])
		if err != nil {
			return err
		}
		day, ok := byDate[date]
		if !ok {
			return fmt.Errorf("%s is not in %s", date, marketFile)
		}
		contract, err := ParseContract(row[1:4])
		if err != nil {
			return err
		}
		if _, ok := day.Options[contract]; ok {
			return fmt.Errorf("%s has two prices on %s", contract, date)
		}
		n, err := csvfile.Numbers(row[4])
		if err != nil {
			return err
		}
		day.Options[contract] = n[0]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return days, nil
}

// Fields returns the contract as CSV values, which ParseContract can read.
func (c Contract) Fields() []string {
	return []string{c.Expiry.String(), csvfile.Number(c.Strike), string(c.Kind)}
}

// ParseContract reads an expiry, a strike and a kind.
func ParseContract(fields []string) (Contract, error) {
	expiry, err := ParseDate(fields[0])
	if err != nil {
		return Contract{}, err
	}
	strike, err := csvfile.Numbers(fields[1])
	if err != nil {
		return Contract{}, err
	}
	kind := pricing.Kind(fields[2])
	if kind != pricing.Call && kind != pricing.Put {
		return Contract{}, fmt.Errorf("unknown option kind %q", fields[2])
	}
	return Contract{expiry, strike[0], kind}, nil
}
