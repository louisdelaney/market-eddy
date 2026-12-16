// Package overview summarises a whole market: how every asset and sector moved each day,
// and the options listed on an asset.
package overview

import (
	"math"
	"slices"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/pricing"
)

// Overview has one entry for each day in every list.
type Overview struct {
	Dates   []market.Date
	Rates   []float64
	Rising  []int // companies that closed higher than the last time they traded
	Falling []int
	Assets  []Asset
	Sectors []Sector
}

// Asset is the history of one asset. A change of 0.01 is a rise of 1% since it last traded.
// Both are NaN on days without a price, and so is the first change.
type Asset struct {
	market.Asset
	Closes  []float64
	Changes []float64
}

// Size is what the whole company was worth on one day, using its latest price if it did not
// trade. It is NaN before the first price.
func (a Asset) Size(day int) float64 {
	for ; day >= 0; day-- {
		if !math.IsNaN(a.Closes[day]) {
			return a.SharesOutstanding * a.Closes[day]
		}
	}
	return math.NaN()
}

// Sector is the history of one group of companies, counting each by its size. Its change is
// NaN on the first day, and if none of its companies traded.
type Sector struct {
	Name    string
	Changes []float64
}

// Build works out the overview. Sectors keep the order in which they first appear.
func Build(assets []market.Asset, days []market.Day) Overview {
	o := Overview{Rising: make([]int, len(days)), Falling: make([]int, len(days))}
	for _, d := range days {
		o.Dates = append(o.Dates, d.Date)
		o.Rates = append(o.Rates, d.Rate)
	}

	// What the companies of each sector were worth, now and the last time they traded.
	type worth struct{ now, before []float64 }
	bySector := map[string]worth{}
	for _, a := range assets {
		sector, known := bySector[a.Sector]
		if !known && !a.IsIndex() {
			sector = worth{make([]float64, len(days)), make([]float64, len(days))}
			bySector[a.Sector] = sector
			o.Sectors = append(o.Sectors, Sector{Name: a.Sector})
		}

		history := Asset{Asset: a, Closes: make([]float64, len(days)), Changes: make([]float64, len(days))}
		before := math.NaN()
		for i, d := range days {
			close, traded := d.Closes[a.Symbol]
			if !traded {
				history.Closes[i], history.Changes[i] = math.NaN(), math.NaN()
				continue
			}
			history.Closes[i], history.Changes[i] = close, close/before-1
			if !a.IsIndex() && !math.IsNaN(before) {
				sector.now[i] += a.SharesOutstanding * close
				sector.before[i] += a.SharesOutstanding * before
				if close > before {
					o.Rising[i]++
				} else if close < before {
					o.Falling[i]++
				}
			}
			before = close
		}
		o.Assets = append(o.Assets, history)
	}

	for i := range o.Sectors {
		sector := bySector[o.Sectors[i].Name]
		for day := range days {
			o.Sectors[i].Changes = append(o.Sectors[i].Changes, sector.now[day]/sector.before[day]-1)
		}
	}
	return o
}

// OptionPair is the call and the put with the same expiry and strike. A quote is nil if
// there is none.
type OptionPair struct {
	Expiry    market.Date
	Strike    float64
	Call, Put *market.Quote
}

// Options returns the options on one asset, by expiry and then strike.
func Options(quotes market.Quotes, symbol string) []OptionPair {
	var options []market.Option
	for instrument := range quotes {
		if o, ok := instrument.(market.Option); ok && o.Asset == symbol {
			options = append(options, o)
		}
	}
	slices.SortFunc(options, market.CompareOptions)

	var pairs []OptionPair
	for _, o := range options {
		if n := len(pairs); n == 0 || pairs[n-1].Expiry != o.Expiry || pairs[n-1].Strike != o.Strike {
			pairs = append(pairs, OptionPair{Expiry: o.Expiry, Strike: o.Strike})
		}
		quote, pair := quotes[o], &pairs[len(pairs)-1]
		if o.Kind == pricing.Call {
			pair.Call = &quote
		} else {
			pair.Put = &quote
		}
	}
	return pairs
}
