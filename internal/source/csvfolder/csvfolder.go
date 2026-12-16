// Package csvfolder is a data source that reads a folder of CSV files.
package csvfolder

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
	"derivatives-analysis/internal/source/csvfile"
)

const (
	marketFile  = "market.csv"
	optionsFile = "options.csv"
	tradesFile  = "trades.csv"
)

var (
	marketHeader  = []string{"date", "index", "rate", "dividend_yield"}
	optionsHeader = []string{"date", "expiry", "strike", "kind", "price"}
	tradesHeader  = []string{"trade_id", "date", "expiry", "strike", "kind", "quantity", "price"}
)

// Folder supplies both market data and trades. It reads the files again on every call, so
// edits show up straight away.
type Folder struct{ path string }

func New(path string) Folder { return Folder{path} }

// The program only compiles if Folder implements both interfaces.
var (
	_ analysis.MarketSource = Folder{}
	_ analysis.TradeSource  = Folder{}
)

// Days implements analysis.MarketSource.
func (f Folder) Days(context.Context) ([]market.Day, error) {
	var days []market.Day
	err := csvfile.Read(filepath.Join(f.path, marketFile), marketHeader, func(row []string) error {
		date, err := market.ParseDate(row[0])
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
		days = append(days, market.Day{
			Date: date, Index: n[0], Rate: n[1], DividendYield: n[2], Prices: map[market.Instrument]float64{},
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	byDate := map[market.Date]market.Day{}
	for _, d := range days {
		byDate[d.Date] = d
	}
	err = csvfile.Read(filepath.Join(f.path, optionsFile), optionsHeader, func(row []string) error {
		date, err := market.ParseDate(row[0])
		if err != nil {
			return err
		}
		day, ok := byDate[date]
		if !ok {
			return fmt.Errorf("%s is not in %s", date, marketFile)
		}
		option, err := parseOption(row[1:4])
		if err != nil {
			return err
		}
		if _, ok := day.Prices[option]; ok {
			return fmt.Errorf("%s has two prices on %s", option, date)
		}
		n, err := csvfile.Numbers(row[4])
		if err != nil {
			return err
		}
		day.Prices[option] = n[0]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return days, nil
}

// Trades implements analysis.TradeSource.
func (f Folder) Trades(context.Context) ([]portfolio.Trade, error) {
	var trades []portfolio.Trade
	err := csvfile.Read(filepath.Join(f.path, tradesFile), tradesHeader, func(row []string) error {
		date, err := market.ParseDate(row[1])
		if err != nil {
			return err
		}
		option, err := parseOption(row[2:5])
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
		trades = append(trades, portfolio.Trade{
			ID: row[0], Date: date, Instrument: option, Quantity: quantity, Price: price[0],
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return trades, nil
}

// Save writes market data and trades, creating the folder if needed. These files can only
// hold options, so anything else is an error.
func (f Folder) Save(days []market.Day, trades []portfolio.Trade) error {
	var marketRows, optionRows, tradeRows [][]string
	for _, d := range days {
		marketRows = append(marketRows, []string{
			d.Date.String(), csvfile.Number(d.Index), csvfile.Number(d.Rate), csvfile.Number(d.DividendYield),
		})
		options := make([]market.Option, 0, len(d.Prices))
		for instrument := range d.Prices {
			option, err := asOption(instrument)
			if err != nil {
				return err
			}
			options = append(options, option)
		}
		slices.SortFunc(options, func(a, b market.Option) int {
			return cmp.Or(cmp.Compare(a.Expiry, b.Expiry), cmp.Compare(a.Strike, b.Strike), cmp.Compare(a.Kind, b.Kind))
		})
		for _, o := range options {
			optionRows = append(optionRows, slices.Concat([]string{d.Date.String()}, fields(o), []string{csvfile.Number(d.Prices[o])}))
		}
	}
	for _, t := range trades {
		option, err := asOption(t.Instrument)
		if err != nil {
			return err
		}
		tradeRows = append(tradeRows, slices.Concat(
			[]string{t.ID, t.Date.String()}, fields(option), []string{strconv.Itoa(t.Quantity), csvfile.Number(t.Price)},
		))
	}

	if err := os.MkdirAll(f.path, 0o755); err != nil {
		return err
	}
	if err := csvfile.Write(filepath.Join(f.path, marketFile), marketHeader, marketRows); err != nil {
		return err
	}
	if err := csvfile.Write(filepath.Join(f.path, optionsFile), optionsHeader, optionRows); err != nil {
		return err
	}
	return csvfile.Write(filepath.Join(f.path, tradesFile), tradesHeader, tradeRows)
}

func asOption(i market.Instrument) (market.Option, error) {
	option, ok := i.(market.Option)
	if !ok {
		return market.Option{}, fmt.Errorf("cannot save %s: only options are supported", i)
	}
	return option, nil
}

// fields returns the expiry, strike and kind as text. parseOption is the reverse.
func fields(o market.Option) []string {
	return []string{o.Expiry.String(), csvfile.Number(o.Strike), string(o.Kind)}
}

func parseOption(fields []string) (market.Option, error) {
	expiry, err := market.ParseDate(fields[0])
	if err != nil {
		return market.Option{}, err
	}
	strike, err := csvfile.Numbers(fields[1])
	if err != nil {
		return market.Option{}, err
	}
	kind := pricing.Kind(fields[2])
	if kind != pricing.Call && kind != pricing.Put {
		return market.Option{}, fmt.Errorf("unknown option kind %q", fields[2])
	}
	return market.Option{Expiry: expiry, Strike: strike[0], Kind: kind}, nil
}
