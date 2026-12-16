// Package market describes a whole market: the assets in it, their daily prices, and the
// derivatives written on them. It does no reading or writing, so any data source can use it.
package market

import (
	"cmp"
	"errors"
	"slices"
)

// Asset is a stock index, or one of the companies in it.
type Asset struct {
	Symbol string
	Name   string
	Sector string // empty for an index
	// SharesOutstanding times the price is the company's size. Zero for an index.
	SharesOutstanding float64
	DividendYield     float64 // yearly, continuously compounded
}

func (a Asset) IsIndex() bool { return a.Sector == "" }

// Day holds the closing prices on one trading day.
type Day struct {
	Date Date
	Rate float64 // yearly interest rate, continuously compounded
	// Closes holds closing prices by symbol, adjusted for share splits. An asset that did not
	// trade, because it was halted or not listed yet, is left out.
	Closes map[string]float64
}

// ErrNoData means there is nothing for a date or a symbol: the market was closed, for
// example, or the company does not exist.
var ErrNoData = errors.New("no market data")

// Instrument is a derivative that can be held. A new kind of derivative needs only these
// methods to be quoted and traded. Types must be comparable, because they are map keys.
type Instrument interface {
	String() string               // a unique name, such as "TEC1 2025-02-21 150 call"
	Underlying() string           // the symbol of the asset it is written on
	Expires() Date                // the last day it exists
	Payoff(close float64) float64 // points paid at expiry, given the asset's closing price
	PointValue() float64          // dollars for each point of its price
}

// Quote is the state of one derivative at the close. Prices are in points.
type Quote struct {
	Bid          float64 // the most anyone will pay, or zero if nobody is buying
	Ask          float64 // the least anyone will sell for
	Volume       int     // contracts traded that day
	OpenInterest int     // contracts that exist
}

// Mid is halfway between the bid and the ask, the usual estimate of what something is worth.
func (q Quote) Mid() float64 { return (q.Bid + q.Ask) / 2 }

// Quotes holds the closing quotes for one day. Not everything has a quote every day.
type Quotes map[Instrument]Quote

// InOrder returns the keys of a map of instruments by expiry and then name, because Go
// visits maps in a random order.
func InOrder[V any](m map[Instrument]V) []Instrument {
	instruments := make([]Instrument, 0, len(m))
	for i := range m {
		instruments = append(instruments, i)
	}
	slices.SortFunc(instruments, func(a, b Instrument) int {
		return cmp.Or(cmp.Compare(a.Expires(), b.Expires()), cmp.Compare(a.String(), b.String()))
	})
	return instruments
}
