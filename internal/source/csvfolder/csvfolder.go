// Package csvfolder is a data source that reads a folder of CSV files.
package csvfolder

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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
	assetsFile    = "assets.csv"
	daysFile      = "days.csv"
	closesFile    = "closes.csv"
	tradesFile    = "trades.csv"
	optionsFolder = "options" // one file for each day, such as 2025-01-02.csv
)

var (
	assetsHeader  = []string{"symbol", "name", "sector", "shares_outstanding", "dividend_yield"}
	daysHeader    = []string{"date", "rate"}
	closesHeader  = []string{"date", "symbol", "close"}
	optionsHeader = []string{"symbol", "expiry", "strike", "kind", "bid", "ask", "volume", "open_interest"}
	tradesHeader  = []string{"trade_id", "date", "symbol", "expiry", "strike", "kind", "quantity", "price"}
)

// Folder supplies both a market and trades. It reads the files again on every call, so edits
// show up straight away.
type Folder struct{ path string }

func New(path string) Folder { return Folder{path} }

// The program only compiles if Folder implements both interfaces.
var (
	_ analysis.MarketSource = Folder{}
	_ analysis.TradeSource  = Folder{}
)

// Assets implements analysis.MarketSource.
func (f Folder) Assets(context.Context) ([]market.Asset, error) {
	var assets []market.Asset
	err := csvfile.Read(f.file(assetsFile), assetsHeader, func(row []string) error {
		n, err := csvfile.Numbers(row[3:]...)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(assets, func(a market.Asset) bool { return a.Symbol == row[0] }) {
			return fmt.Errorf("%s is listed twice", row[0])
		}
		assets = append(assets, market.Asset{
			Symbol: row[0], Name: row[1], Sector: row[2], SharesOutstanding: n[0], DividendYield: n[1],
		})
		return nil
	})
	return assets, err
}

// Days implements analysis.MarketSource.
func (f Folder) Days(context.Context) ([]market.Day, error) {
	var days []market.Day
	byDate := map[string]market.Day{}
	err := csvfile.Read(f.file(daysFile), daysHeader, func(row []string) error {
		date, err := market.ParseDate(row[0])
		if err != nil {
			return err
		}
		if len(days) > 0 && date <= days[len(days)-1].Date {
			return fmt.Errorf("%s is out of order", date)
		}
		rate, err := csvfile.Numbers(row[1])
		if err != nil {
			return err
		}
		day := market.Day{Date: date, Rate: rate[0], Closes: map[string]float64{}}
		days = append(days, day)
		byDate[row[0]] = day
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = csvfile.Read(f.file(closesFile), closesHeader, func(row []string) error {
		day, ok := byDate[row[0]]
		if !ok {
			return fmt.Errorf("%s is not in %s", row[0], daysFile)
		}
		if _, ok := day.Closes[row[1]]; ok {
			return fmt.Errorf("%s has two prices on %s", row[1], row[0])
		}
		price, err := csvfile.Numbers(row[2])
		if err != nil {
			return err
		}
		day.Closes[row[1]] = price[0]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return days, nil
}

// Quotes implements analysis.MarketSource.
func (f Folder) Quotes(_ context.Context, date market.Date, symbols ...string) (market.Quotes, error) {
	quotes := market.Quotes{}
	err := csvfile.Read(f.optionsFile(date), optionsHeader, func(row []string) error {
		if len(symbols) > 0 && !slices.Contains(symbols, row[0]) {
			return nil
		}
		option, err := parseOption(row[:4])
		if err != nil {
			return err
		}
		if _, ok := quotes[option]; ok {
			return fmt.Errorf("%s is quoted twice", option)
		}
		prices, err := csvfile.Numbers(row[4:6]...)
		if err != nil {
			return err
		}
		volume, err := wholeNumber(row[6])
		if err != nil {
			return err
		}
		openInterest, err := wholeNumber(row[7])
		if err != nil {
			return err
		}
		quotes[option] = market.Quote{Bid: prices[0], Ask: prices[1], Volume: volume, OpenInterest: openInterest}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w for %s", market.ErrNoData, date)
	}
	if err != nil {
		return nil, err
	}
	return quotes, nil
}

// Trades implements analysis.TradeSource.
func (f Folder) Trades(context.Context) ([]portfolio.Trade, error) {
	var trades []portfolio.Trade
	err := csvfile.Read(f.file(tradesFile), tradesHeader, func(row []string) error {
		date, err := market.ParseDate(row[1])
		if err != nil {
			return err
		}
		option, err := parseOption(row[2:6])
		if err != nil {
			return err
		}
		quantity, err := wholeNumber(row[6])
		if err != nil {
			return err
		}
		price, err := csvfile.Numbers(row[7])
		if err != nil {
			return err
		}
		trades = append(trades, portfolio.Trade{
			ID: row[0], Date: date, Instrument: option, Quantity: quantity, Price: price[0],
		})
		return nil
	})
	return trades, err
}

// Copy saves everything from any other data source, creating the folder if needed. These
// files can only hold options, so any other derivative is an error.
func (f Folder) Copy(ctx context.Context, from analysis.MarketSource, tradesFrom analysis.TradeSource) error {
	assets, err := from.Assets(ctx)
	if err != nil {
		return err
	}
	days, err := from.Days(ctx)
	if err != nil {
		return err
	}
	trades, err := tradesFrom.Trades(ctx)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(f.file(optionsFolder), 0o755); err != nil {
		return err
	}

	var assetRows, dayRows, closeRows, tradeRows [][]string
	for _, a := range assets {
		assetRows = append(assetRows, []string{
			a.Symbol, a.Name, a.Sector, csvfile.Number(a.SharesOutstanding), csvfile.Number(a.DividendYield),
		})
	}
	for _, d := range days {
		dayRows = append(dayRows, []string{d.Date.String(), csvfile.Number(d.Rate)})
		for _, a := range assets {
			if price, ok := d.Closes[a.Symbol]; ok {
				closeRows = append(closeRows, []string{d.Date.String(), a.Symbol, csvfile.Number(price)})
			}
		}
		quotes, err := from.Quotes(ctx, d.Date)
		if err != nil {
			return err
		}
		if err := f.saveOptions(d.Date, quotes); err != nil {
			return err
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

	return errors.Join(
		csvfile.Write(f.file(assetsFile), assetsHeader, assetRows),
		csvfile.Write(f.file(daysFile), daysHeader, dayRows),
		csvfile.Write(f.file(closesFile), closesHeader, closeRows),
		csvfile.Write(f.file(tradesFile), tradesHeader, tradeRows),
	)
}

func (f Folder) saveOptions(date market.Date, quotes market.Quotes) error {
	options := make([]market.Option, 0, len(quotes))
	for instrument := range quotes {
		option, err := asOption(instrument)
		if err != nil {
			return err
		}
		options = append(options, option)
	}
	slices.SortFunc(options, market.CompareOptions)
	rows := make([][]string, len(options))
	for i, o := range options {
		q := quotes[o]
		rows[i] = append(fields(o),
			csvfile.Number(q.Bid), csvfile.Number(q.Ask), strconv.Itoa(q.Volume), strconv.Itoa(q.OpenInterest))
	}
	return csvfile.Write(f.optionsFile(date), optionsHeader, rows)
}

func (f Folder) file(name string) string { return filepath.Join(f.path, name) }

func (f Folder) optionsFile(date market.Date) string {
	return filepath.Join(f.path, optionsFolder, date.String()+".csv")
}

func asOption(i market.Instrument) (market.Option, error) {
	option, ok := i.(market.Option)
	if !ok {
		return market.Option{}, fmt.Errorf("cannot save %s: only options are supported", i)
	}
	return option, nil
}

// fields returns the symbol, expiry, strike and kind as text. parseOption is the reverse.
func fields(o market.Option) []string {
	return []string{o.Asset, o.Expiry.String(), csvfile.Number(o.Strike), string(o.Kind)}
}

func parseOption(fields []string) (market.Option, error) {
	expiry, err := market.ParseDate(fields[1])
	if err != nil {
		return market.Option{}, err
	}
	strike, err := csvfile.Numbers(fields[2])
	if err != nil {
		return market.Option{}, err
	}
	kind := pricing.Kind(fields[3])
	if kind != pricing.Call && kind != pricing.Put {
		return market.Option{}, fmt.Errorf("unknown option kind %q", fields[3])
	}
	return market.Option{Asset: fields[0], Expiry: expiry, Strike: strike[0], Kind: kind}, nil
}

func wholeNumber(text string) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%q is not a whole number", text)
	}
	return n, nil
}
