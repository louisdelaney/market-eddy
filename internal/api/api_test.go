package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

// fake stands in for the real analysis.
type fake struct {
	days      []analysis.Day
	positions []portfolio.Position
	err       error
}

func (f fake) Days(context.Context) ([]analysis.Day, error) { return f.days, f.err }

func (f fake) Positions(context.Context, market.Date) ([]portfolio.Position, error) {
	return f.positions, f.err
}

func get(a Analysis, webFolder, address string) (status int, body string) {
	w := httptest.NewRecorder()
	New(a, webFolder).ServeHTTP(w, httptest.NewRequest(http.MethodGet, address, nil))
	return w.Code, strings.TrimSpace(w.Body.String())
}

func TestResponses(t *testing.T) {
	day := analysis.Day{DayValue: portfolio.DayValue{
		Date: 20_000, Open: 2, Positions: 9_400, Cash: -6_750, Total: 2_650, Change: -50.5,
	}, Index: 5012.34}
	position := portfolio.Position{
		Instrument: market.Option{Expiry: 20_010, Strike: 5000, Kind: pricing.Call}, Quantity: -3, Price: 12, Value: -3_600,
	}
	for _, tt := range []struct {
		name, address string
		analysis      fake
		status        int
		body          string
	}{
		{"days", "/api/days", fake{days: []analysis.Day{day}}, 200,
			`[{"date":"2024-10-04","index":5012.34,"open":2,"positions":9400,"cash":-6750,"total":2650,"change":-50.5}]`},
		{"positions", "/api/days/2024-10-04/positions", fake{positions: []portfolio.Position{position}}, 200,
			`[{"instrument":"2024-10-14 5000 call","quantity":-3,"price":12,"value":-3600}]`},
		{"nothing held", "/api/days/2024-10-04/positions", fake{}, 200, `[]`},
		{"not a date", "/api/days/yesterday/positions", fake{}, 400, `{"error":"\"yesterday\" is not a date"}`},
		{"no data that day", "/api/days/2024-10-05/positions", fake{err: portfolio.ErrNoMarketData}, 404,
			`{"error":"no market data"}`},
		{"unknown address", "/api/nothing", fake{}, 404, `{"error":"no such address"}`},
		{"broken source", "/api/days", fake{err: errors.New("secret detail")}, 500,
			`{"error":"something went wrong; the server's log has the details"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			status, body := get(tt.analysis, t.TempDir(), tt.address)
			if status != tt.status || body != tt.body {
				t.Errorf("got %d %s\nwant %d %s", status, body, tt.status, tt.body)
			}
		})
	}
}

func TestServesWebPages(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("the page"), 0o644); err != nil {
		t.Fatal(err)
	}
	if status, body := get(fake{}, dir, "/"); status != 200 || body != "the page" {
		t.Errorf("got %d %q", status, body)
	}
}
