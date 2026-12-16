// Package market describes daily market data and the things that can be traded.
// It does no reading or writing, so any kind of data source can produce it.
package market

import (
	"cmp"
	"slices"
)

// Instrument is anything the portfolio can hold. A new kind of derivative needs only these
// methods to be traded and valued. Types must be comparable, because they are map keys.
type Instrument interface {
	String() string      // a unique name, such as "2025-02-21 5000 call"
	Expires() Date       // the day it pays out and disappears
	PointValue() float64 // dollars for each index point of its price
}

// Day is what everyone can see at the close of one trading day.
type Day struct {
	Date          Date
	Index         float64
	Rate          float64 // yearly, continuously compounded
	DividendYield float64 // yearly, continuously compounded
	// Prices holds the closing price of every listed instrument, in index points. On the
	// day an instrument expires, its price is the amount it pays out.
	Prices map[Instrument]float64
}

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
