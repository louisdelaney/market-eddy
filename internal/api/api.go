// Package api serves the analysis as JSON, and the web pages that show it.
package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"slices"

	"derivatives-analysis/internal/alerts"
	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
	"derivatives-analysis/internal/portfolio"
)

// Analysis is the part of analysis.Service that the API needs.
type Analysis interface {
	Overview(ctx context.Context) (overview.Overview, error)
	Alerts(ctx context.Context) ([]alerts.Alert, error)
	Options(ctx context.Context, date market.Date, symbol string) ([]overview.OptionPair, error)
	Portfolio(ctx context.Context) ([]portfolio.Day, error)
}

// The API only compiles if the real analysis fits.
var _ Analysis = (*analysis.Service)(nil)

// New returns a handler for the API, with the built web pages from a folder at every other
// address.
func New(a Analysis, webFolder string) http.Handler {
	s := server{a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/market", answer(s.market))
	mux.HandleFunc("GET /api/alerts", answer(s.alerts))
	mux.HandleFunc("GET /api/assets/{symbol}", answer(s.asset))
	mux.HandleFunc("GET /api/days/{date}/companies", answer(s.companies))
	mux.HandleFunc("GET /api/days/{date}/options/{symbol}", answer(s.options))
	mux.HandleFunc("GET /api/portfolio", answer(s.portfolio))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		send(w, http.StatusNotFound, errorJSON{"no such address"})
	})
	mux.Handle("/", http.FileServer(http.Dir(webFolder)))
	return mux
}

type server struct{ analysis Analysis }

func (s server) market(r *http.Request) (marketJSON, error) {
	o, err := s.analysis.Overview(r.Context())
	if err != nil {
		return marketJSON{}, err
	}
	if len(o.Dates) == 0 || len(o.Assets) == 0 || !o.Assets[0].IsIndex() {
		return marketJSON{}, fmt.Errorf("%w: there are no days, or there is no index", market.ErrNoData)
	}
	result := marketJSON{
		Dates: make([]string, len(o.Dates)), Rates: o.Rates, Rising: o.Rising, Falling: o.Falling,
		Index: newAssetJSON(o.Assets[0]), Sectors: make([]sectorJSON, len(o.Sectors)),
	}
	for i, date := range o.Dates {
		result.Dates[i] = date.String()
	}
	for i, sector := range o.Sectors {
		result.Sectors[i] = sectorJSON{sector.Name, numbers(sector.Changes)}
	}
	return result, nil
}

func (s server) alerts(r *http.Request) ([]alertJSON, error) {
	found, err := s.analysis.Alerts(r.Context())
	if err != nil {
		return nil, err
	}
	result := make([]alertJSON, len(found)) // not nil, so that none is [] and not null
	for i, a := range found {
		result[i] = alertJSON{a.Date.String(), a.Symbol, a.Name, a.Reason}
	}
	return result, nil
}

func (s server) asset(r *http.Request) (assetJSON, error) {
	o, err := s.analysis.Overview(r.Context())
	if err != nil {
		return assetJSON{}, err
	}
	symbol := r.PathValue("symbol")
	i := slices.IndexFunc(o.Assets, func(a overview.Asset) bool { return a.Symbol == symbol })
	if i < 0 {
		return assetJSON{}, fmt.Errorf("%w for %q", market.ErrNoData, symbol)
	}
	return newAssetJSON(o.Assets[i]), nil
}

func (s server) companies(r *http.Request) ([]companyJSON, error) {
	date, err := dateFrom(r)
	if err != nil {
		return nil, err
	}
	o, err := s.analysis.Overview(r.Context())
	if err != nil {
		return nil, err
	}
	day := slices.Index(o.Dates, date)
	if day < 0 {
		return nil, fmt.Errorf("%w for %s", market.ErrNoData, date)
	}
	// Largest first by their final size, so that the order is the same for every day.
	slices.SortStableFunc(o.Assets, func(a, b overview.Asset) int {
		return cmp.Compare(b.Size(len(o.Dates)-1), a.Size(len(o.Dates)-1))
	})
	companies := []companyJSON{}
	for _, a := range o.Assets {
		if !a.IsIndex() {
			companies = append(companies, companyJSON{
				Symbol: a.Symbol, Name: a.Name, Sector: a.Sector, Close: number(a.Closes[day]),
				Change: number(a.Changes[day]), Size: number(a.Size(day)),
			})
		}
	}
	return companies, nil
}

func (s server) options(r *http.Request) ([]optionsJSON, error) {
	date, err := dateFrom(r)
	if err != nil {
		return nil, err
	}
	pairs, err := s.analysis.Options(r.Context(), date, r.PathValue("symbol"))
	if err != nil {
		return nil, err
	}
	result := make([]optionsJSON, len(pairs))
	for i, p := range pairs {
		result[i] = optionsJSON{p.Expiry.String(), p.Strike, newQuoteJSON(p.Call), newQuoteJSON(p.Put)}
	}
	return result, nil
}

func (s server) portfolio(r *http.Request) ([]portfolioDayJSON, error) {
	days, err := s.analysis.Portfolio(r.Context())
	if err != nil {
		return nil, err
	}
	result := make([]portfolioDayJSON, len(days))
	for i, d := range days {
		positions := make([]positionJSON, len(d.Positions))
		for j, p := range d.Positions {
			positions[j] = positionJSON{p.Instrument.String(), p.Quantity, p.Price, p.Value, p.Stale}
		}
		result[i] = portfolioDayJSON{d.Date.String(), positions, d.Value, d.Cash, d.Total, d.Change}
	}
	return result, nil
}

// errBadRequest marks mistakes in the address, which are safe to explain to whoever asked.
var errBadRequest = errors.New("bad request")

func dateFrom(r *http.Request) (market.Date, error) {
	date, err := market.ParseDate(r.PathValue("date"))
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errBadRequest, err)
	}
	return date, nil
}

// answer turns a function into a handler that sends its result, or its error, as JSON.
func answer[T any](get func(*http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := get(r)
		switch {
		case err == nil:
			send(w, http.StatusOK, result)
		case errors.Is(err, errBadRequest):
			send(w, http.StatusBadRequest, errorJSON{err.Error()})
		case errors.Is(err, market.ErrNoData):
			send(w, http.StatusNotFound, errorJSON{err.Error()})
		default:
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			send(w, http.StatusInternalServerError, errorJSON{"something went wrong; the server's log has the details"})
		}
	}
}

func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("sending a response: %v", err)
	}
}

// number turns NaN, which JSON cannot hold, into null.
func number(v float64) *float64 {
	if math.IsNaN(v) {
		return nil
	}
	return &v
}

func numbers(values []float64) []*float64 {
	result := make([]*float64, len(values))
	for i, v := range values {
		result[i] = number(v)
	}
	return result
}
