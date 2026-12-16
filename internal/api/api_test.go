package api

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"derivatives-analysis/internal/alerts"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

// fake stands in for the real analysis.
type fake struct {
	overview  overview.Overview
	alerts    []alerts.Alert
	options   []overview.OptionPair
	portfolio []portfolio.Day
	err       error
}

func (f fake) Overview(context.Context) (overview.Overview, error) { return f.overview, f.err }

func (f fake) Alerts(context.Context) ([]alerts.Alert, error) { return f.alerts, f.err }

func (f fake) Options(context.Context, market.Date, string) ([]overview.OptionPair, error) {
	return f.options, f.err
}

func (f fake) Portfolio(context.Context) ([]portfolio.Day, error) { return f.portfolio, f.err }

func get(a Analysis, webFolder, address string) (status int, body string) {
	w := httptest.NewRecorder()
	New(a, webFolder).ServeHTTP(w, httptest.NewRequest(http.MethodGet, address, nil))
	return w.Code, strings.TrimSpace(w.Body.String())
}

func TestResponses(t *testing.T) {
	none := math.NaN()
	// Bank A was halted on the second day.
	small := fake{overview: overview.Overview{
		Dates: []market.Date{20_094, 20_095}, Rates: []float64{0.04, 0.041}, Rising: []int{0, 0}, Falling: []int{0, 0},
		Assets: []overview.Asset{
			{Asset: market.Asset{Symbol: "IDX", Name: "The index"}, Closes: []float64{500, 510}, Changes: []float64{none, 0.02}},
			{Asset: market.Asset{Symbol: "A", Name: "Bank A", Sector: "Banks", SharesOutstanding: 10},
				Closes: []float64{20, none}, Changes: []float64{none, none}},
		},
		Sectors: []overview.Sector{{Name: "Banks", Changes: []float64{none, none}}},
	}}
	pair := overview.OptionPair{Expiry: 20_104, Strike: 22.5, Call: &market.Quote{Bid: 1, Ask: 1.1, Volume: 7, OpenInterest: 90}}
	day := portfolio.Day{
		Date: 20_094, Value: -3_600, Cash: 6_250, Total: 2_650, Change: -50.5,
		Positions: []portfolio.Position{{
			Instrument: market.Option{Asset: "A", Expiry: 20_104, Strike: 22.5, Kind: pricing.Call}, Quantity: -3, Price: 12, Value: -3_600, Stale: true,
		}},
	}
	for _, tt := range []struct {
		name, address string
		analysis      fake
		status        int
		body          string
	}{
		{"market", "/api/market", small, 200,
			`{"dates":["2025-01-06","2025-01-07"],"rates":[0.04,0.041],"rising":[0,0],"falling":[0,0],` +
				`"index":{"symbol":"IDX","name":"The index","sector":"","closes":[500,510],"changes":[null,0.02]},` +
				`"sectors":[{"name":"Banks","changes":[null,null]}]}`},
		{"empty market", "/api/market", fake{}, 404, `{"error":"no market data: there are no days, or there is no index"}`},
		{"alerts", "/api/alerts", fake{alerts: []alerts.Alert{{Date: 20_094, Symbol: "A", Name: "Bank A", Reason: "Fell", Score: 6}}}, 200,
			`[{"date":"2025-01-06","symbol":"A","name":"Bank A","reason":"Fell"}]`},
		{"no alerts", "/api/alerts", fake{}, 200, `[]`},
		{"asset", "/api/assets/A", small, 200,
			`{"symbol":"A","name":"Bank A","sector":"Banks","closes":[20,null],"changes":[null,null]}`},
		{"unknown asset", "/api/assets/B", small, 404, `{"error":"no market data for \"B\""}`},
		{"companies", "/api/days/2025-01-06/companies", small, 200,
			`[{"symbol":"A","name":"Bank A","sector":"Banks","close":20,"change":null,"size":200}]`},
		{"halted company", "/api/days/2025-01-07/companies", small, 200,
			`[{"symbol":"A","name":"Bank A","sector":"Banks","close":null,"change":null,"size":200}]`},
		{"day off", "/api/days/2025-01-11/companies", small, 404, `{"error":"no market data for 2025-01-11"}`},
		{"not a date", "/api/days/yesterday/companies", small, 400, `{"error":"bad request: \"yesterday\" is not a date"}`},
		{"options", "/api/days/2025-01-06/options/A", fake{options: []overview.OptionPair{pair}}, 200,
			`[{"expiry":"2025-01-16","strike":22.5,"call":{"bid":1,"ask":1.1,"volume":7,"openInterest":90},"put":null}]`},
		{"portfolio", "/api/portfolio", fake{portfolio: []portfolio.Day{day}}, 200,
			`[{"date":"2025-01-06","positions":[{"instrument":"A 2025-01-16 22.5 call","quantity":-3,"price":12,"value":-3600,"stale":true}],` +
				`"value":-3600,"cash":6250,"total":2650,"change":-50.5}]`},
		{"unknown address", "/api/nothing", fake{}, 404, `{"error":"no such address"}`},
		{"broken source", "/api/market", fake{err: errors.New("secret detail")}, 500,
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

func TestCompaniesKeepTheSameOrderEveryDay(t *testing.T) {
	company := func(symbol string, closes ...float64) overview.Asset {
		return overview.Asset{
			Asset:  market.Asset{Symbol: symbol, Sector: "Banks", SharesOutstanding: 1},
			Closes: closes, Changes: make([]float64, len(closes)),
		}
	}
	growing := func() fake { // B overtakes A
		return fake{overview: overview.Overview{
			Dates: []market.Date{20_094, 20_095}, Assets: []overview.Asset{company("A", 5, 6), company("B", 1, 9)},
		}}
	}
	for _, date := range []string{"2025-01-06", "2025-01-07"} {
		_, body := get(growing(), t.TempDir(), "/api/days/"+date+"/companies")
		if a, b := strings.Index(body, `"symbol":"A"`), strings.Index(body, `"symbol":"B"`); b > a {
			t.Errorf("%s: the company that ends largest should come first: %s", date, body)
		}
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
