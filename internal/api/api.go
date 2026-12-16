// Package api serves the analysis as JSON, and the web pages that show it.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
)

// Analysis is the part of analysis.Service that the API needs.
type Analysis interface {
	Days(ctx context.Context) ([]analysis.Day, error)
	Positions(ctx context.Context, date market.Date) ([]portfolio.Position, error)
}

// The JSON has its own types, so that renaming something in the calculations cannot change
// what the web pages receive. web/src/api.ts describes the same shapes.
type dayJSON struct {
	Date      string  `json:"date"`
	Index     float64 `json:"index"`
	Open      int     `json:"open"`
	Positions float64 `json:"positions"`
	Cash      float64 `json:"cash"`
	Total     float64 `json:"total"`
	Change    float64 `json:"change"`
}

type positionJSON struct {
	Instrument string  `json:"instrument"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	Value      float64 `json:"value"`
}

type errorJSON struct {
	Error string `json:"error"`
}

// New returns a handler for the API, with the built web pages from a folder at every other
// address.
func New(a Analysis, webFolder string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/days", func(w http.ResponseWriter, r *http.Request) {
		days, err := a.Days(r.Context())
		if err != nil {
			fail(w, r, err)
			return
		}
		result := make([]dayJSON, len(days)) // not nil, so that no days is [] and not null
		for i, d := range days {
			result[i] = dayJSON{d.Date.String(), d.Index, d.Open, d.DayValue.Positions, d.Cash, d.Total, d.Change}
		}
		send(w, http.StatusOK, result)
	})

	mux.HandleFunc("GET /api/days/{date}/positions", func(w http.ResponseWriter, r *http.Request) {
		date, err := market.ParseDate(r.PathValue("date"))
		if err != nil {
			send(w, http.StatusBadRequest, errorJSON{err.Error()})
			return
		}
		positions, err := a.Positions(r.Context(), date)
		if err != nil {
			fail(w, r, err)
			return
		}
		result := make([]positionJSON, len(positions))
		for i, p := range positions {
			result[i] = positionJSON{p.Instrument.String(), p.Quantity, p.Price, p.Value}
		}
		send(w, http.StatusOK, result)
	})

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		send(w, http.StatusNotFound, errorJSON{"no such address"})
	})
	mux.Handle("/", http.FileServer(http.Dir(webFolder)))
	return mux
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, portfolio.ErrNoMarketData) {
		send(w, http.StatusNotFound, errorJSON{err.Error()})
		return
	}
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	send(w, http.StatusInternalServerError, errorJSON{"something went wrong; the server's log has the details"})
}

func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("sending a response: %v", err)
	}
}
