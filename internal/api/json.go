package api

import (
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
)

// The JSON has its own types, so that renaming something in the calculations cannot change
// what the web pages receive. web/src/api.ts describes the same shapes.

type marketJSON struct {
	Dates   []string     `json:"dates"`
	Rates   []float64    `json:"rates"`
	Rising  []int        `json:"rising"`
	Falling []int        `json:"falling"`
	Index   assetJSON    `json:"index"`
	Sectors []sectorJSON `json:"sectors"`
}

// A price or change is null on days when there was none.
type assetJSON struct {
	Symbol  string     `json:"symbol"`
	Name    string     `json:"name"`
	Sector  string     `json:"sector"`
	Closes  []*float64 `json:"closes"`
	Changes []*float64 `json:"changes"`
}

func newAssetJSON(a overview.Asset) assetJSON {
	return assetJSON{a.Symbol, a.Name, a.Sector, numbers(a.Closes), numbers(a.Changes)}
}

type alertJSON struct {
	Date   string `json:"date"`
	Symbol string `json:"symbol"` // empty for a sector
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type sectorJSON struct {
	Name    string     `json:"name"`
	Changes []*float64 `json:"changes"`
}

// A company that did not trade has no close or change, but keeps its size from before.
type companyJSON struct {
	Symbol string   `json:"symbol"`
	Name   string   `json:"name"`
	Sector string   `json:"sector"`
	Close  *float64 `json:"close"`
	Change *float64 `json:"change"`
	Size   *float64 `json:"size"` // dollars
}

type optionsJSON struct {
	Expiry string     `json:"expiry"`
	Strike float64    `json:"strike"`
	Call   *quoteJSON `json:"call"`
	Put    *quoteJSON `json:"put"`
}

type quoteJSON struct {
	Bid          float64 `json:"bid"`
	Ask          float64 `json:"ask"`
	Volume       int     `json:"volume"`
	OpenInterest int     `json:"openInterest"`
}

func newQuoteJSON(q *market.Quote) *quoteJSON {
	if q == nil {
		return nil
	}
	return &quoteJSON{q.Bid, q.Ask, q.Volume, q.OpenInterest}
}

type portfolioDayJSON struct {
	Date      string         `json:"date"`
	Positions []positionJSON `json:"positions"`
	Value     float64        `json:"value"`
	Cash      float64        `json:"cash"`
	Total     float64        `json:"total"`
	Change    float64        `json:"change"`
}

type positionJSON struct {
	Instrument string  `json:"instrument"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	Value      float64 `json:"value"`
	Stale      bool    `json:"stale"`
}

type errorJSON struct {
	Error string `json:"error"`
}
