// Package generate makes up a whole stock market: an index, the companies in it, options on
// all of them, and a portfolio that trades the options.
//
// Nothing here is real. Because the market is made up, the reason for every price move is
// known, and can be saved as an answer key.
package generate

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/source/csvfile"
)

// Contracts traded on an ordinary day, on the index and on all the companies together.
const (
	indexActivity   = 4e6
	companyActivity = 30e6
)

// Options sets the size of a made-up market.
type Options struct {
	Seed      uint64 // the same seed and sizes always give the same market
	Companies int
	Days      int
}

// Market is a made-up market. It is a data source, so it can be used without saving any
// files. Option quotes are worked out when asked for, because there are millions of them.
type Market struct {
	seed      uint64
	companies []company
	days      []market.Day
	hidden    []hiddenDay
	trades    []portfolio.Trade
}

// The program only compiles if Market implements both interfaces.
var (
	_ analysis.MarketSource = (*Market)(nil)
	_ analysis.TradeSource  = (*Market)(nil)
)

// New makes up a market.
func New(o Options) (*Market, error) {
	if o.Companies < len(sectors) || o.Companies > 10_000 {
		return nil, fmt.Errorf("the number of companies must be from %d to 10000, got %d", len(sectors), o.Companies)
	}
	if o.Days < 1 || o.Days > 10*tradingDays {
		return nil, fmt.Errorf("the number of days must be from 1 to %d, got %d", 10*tradingDays, o.Days)
	}
	m := &Market{seed: o.Seed, companies: makeCompanies(rand.New(rand.NewPCG(o.Seed, 4<<32)), o.Companies)}
	m.days, m.hidden = makeDays(o.Seed, m.companies, o.Days)
	var err error
	m.trades, err = makeTrades(rand.New(rand.NewPCG(o.Seed, 5<<32)), m)
	return m, err
}

// Assets implements analysis.MarketSource. The index comes first, then the companies from
// large to small.
func (m *Market) Assets(context.Context) ([]market.Asset, error) {
	assets := []market.Asset{indexAsset(m.companies)}
	for _, c := range m.companies {
		assets = append(assets, c.asset)
	}
	return assets, nil
}

// Days implements analysis.MarketSource.
func (m *Market) Days(context.Context) ([]market.Day, error) { return m.days, nil }

// Trades implements analysis.TradeSource.
func (m *Market) Trades(context.Context) ([]portfolio.Trade, error) { return m.trades, nil }

// Quotes implements analysis.MarketSource.
func (m *Market) Quotes(_ context.Context, date market.Date, symbols ...string) (market.Quotes, error) {
	day := slices.IndexFunc(m.days, func(d market.Day) bool { return d.Date == date })
	if day < 0 {
		return nil, fmt.Errorf("%w for %s", market.ErrNoData, date)
	}
	return m.quotesOn(day, symbols...)
}

func (m *Market) quotesOn(day int, symbols ...string) (market.Quotes, error) {
	quotes := market.Quotes{}
	for _, c := range m.chains(day, symbols...) {
		if err := c.addQuotes(quotes); err != nil {
			return nil, err
		}
	}
	return quotes, nil
}

// chains returns the options on the given assets, or on all of them if none are given.
// Halted companies have none.
func (m *Market) chains(day int, symbols ...string) []chain {
	today, hidden := m.days[day], m.hidden[day]
	on := listings(m.days[:day+1])
	wanted := func(symbol string) bool { return len(symbols) == 0 || slices.Contains(symbols, symbol) }
	// Each asset has its own random numbers for each day, so asking for a few assets gives
	// the same quotes as asking for all of them.
	random := func(asset int) *rand.Rand {
		return rand.New(rand.NewPCG(m.seed, uint64(6)<<56|uint64(asset)<<32|uint64(day)))
	}

	var chains []chain
	if wanted(indexSymbol) {
		index := today.Closes[indexSymbol]
		chains = append(chains, chain{
			asset: indexAsset(m.companies), today: today, day: day, listings: on, activity: indexActivity,
			price:    func(day int) float64 { return m.days[day].Closes[indexSymbol] },
			smile:    indexSmile(hidden.skew),
			variance: func(years float64) float64 { return indexVariance(m.companies, index, hidden, years) },
			random:   random(len(m.companies)),
		})
	}
	for i, c := range m.companies {
		if hidden.halted[i] || !wanted(c.asset.Symbol) {
			continue
		}
		chains = append(chains, chain{
			asset: c.asset, today: today, day: day, listings: on,
			activity: companyActivity * c.weight(hidden.prices[i], today.Closes[indexSymbol]),
			price:    func(day int) float64 { return m.hidden[day].prices[i] },
			smile:    companySmile(hidden.skew),
			variance: func(years float64) float64 { return companyVariance(c, hidden.own[i], hidden, years) },
			random:   random(i),
		})
	}
	return chains
}

// SaveAnswerKey writes the hidden reasons behind the prices to a folder. They are kept out
// of the data source interfaces, so that analysis code cannot use them by accident.
func (m *Market) SaveAnswerKey(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var companies [][]string
	for _, c := range m.companies {
		companies = append(companies, []string{c.asset.Symbol, csvfile.Number(c.beta), csvfile.Number(c.ownVolatility)})
	}
	err := csvfile.Write(filepath.Join(dir, "companies.csv"), []string{"symbol", "beta", "long_run_volatility"}, companies)
	if err != nil {
		return err
	}

	var causes, skews [][]string
	for i, h := range m.hidden {
		date := m.days[i].Date.String()
		add := func(level, name string, c cause) {
			causes = append(causes, []string{
				date, level, name, csvfile.Number(c.move), csvfile.Number(c.volatility), strconv.FormatBool(c.shock),
			})
		}
		add("market", indexSymbol, h.market)
		for j, c := range h.sectors {
			add("sector", sectors[j].name, c)
		}
		for j, c := range h.own {
			add("company", m.companies[j].asset.Symbol, c)
		}
		skews = append(skews, []string{date, csvfile.Number(h.skew)})
	}
	err = csvfile.Write(filepath.Join(dir, "causes.csv"), []string{"date", "level", "name", "move", "volatility", "shock"}, causes)
	if err != nil {
		return err
	}
	return csvfile.Write(filepath.Join(dir, "skew.csv"), []string{"date", "skew"}, skews)
}
