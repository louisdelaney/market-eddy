package generate

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"derivatives-analysis/internal/csvfile"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
)

// Result is a made-up year.
type Result struct {
	Days   []market.Day
	Trades []portfolio.Trade
	Causes []Cause
}

// Run makes up a year of data. The same seed always gives the same year.
func Run(seed uint64) (Result, error) {
	// Separate random streams, so that changing the trades leaves the market as it was.
	days, causes, err := makeMarket(rand.New(rand.NewPCG(seed, 1)))
	if err != nil {
		return Result{}, err
	}
	return Result{days, makeTrades(rand.New(rand.NewPCG(seed, 2)), days), causes}, nil
}

// File names inside a data folder, next to the ones written by the market package.
const (
	TradesFile = "trades.csv"
	CausesFile = "answer_key.csv"
)

// Save writes everything to a folder, creating it if needed.
func (r Result) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := market.Save(dir, r.Days); err != nil {
		return err
	}
	if err := portfolio.SaveTrades(filepath.Join(dir, TradesFile), r.Trades); err != nil {
		return err
	}
	var rows [][]string
	for _, c := range r.Causes {
		rows = append(rows, []string{
			c.Date.String(), csvfile.Number(c.Volatility), csvfile.Number(c.Skew), strconv.FormatBool(c.Crash),
		})
	}
	return csvfile.Write(filepath.Join(dir, CausesFile), []string{"date", "volatility", "skew", "crash"}, rows)
}
