package generate

import (
	"context"
	"math/rand/v2"
	"strconv"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/source/csvfile"
)

// Year is a made-up year of market data and trades. It is also a data source, so it can be
// used straight from memory without saving any files.
type Year struct {
	days   []market.Day
	trades []portfolio.Trade
	causes []Cause
}

// The program only compiles if Year implements both interfaces.
var (
	_ analysis.MarketSource = Year{}
	_ analysis.TradeSource  = Year{}
)

// NewYear makes up a year of data. The same seed always gives the same year.
func NewYear(seed uint64) (Year, error) {
	// Separate random streams, so that changing the trades leaves the market as it was.
	days, causes, err := makeMarket(rand.New(rand.NewPCG(seed, 1)))
	if err != nil {
		return Year{}, err
	}
	return Year{days, makeTrades(rand.New(rand.NewPCG(seed, 2)), days), causes}, nil
}

// Days implements analysis.MarketSource.
func (y Year) Days(context.Context) ([]market.Day, error) { return y.days, nil }

// Trades implements analysis.TradeSource.
func (y Year) Trades(context.Context) ([]portfolio.Trade, error) { return y.trades, nil }

// SaveAnswerKey writes the hidden causes to a CSV file. They are kept out of the data source
// interfaces so that analysis code cannot use them by accident.
func (y Year) SaveAnswerKey(path string) error {
	var rows [][]string
	for _, c := range y.causes {
		rows = append(rows, []string{
			c.Date.String(), csvfile.Number(c.Volatility), csvfile.Number(c.Skew), strconv.FormatBool(c.Crash),
		})
	}
	return csvfile.Write(path, []string{"date", "volatility", "skew", "crash"}, rows)
}
