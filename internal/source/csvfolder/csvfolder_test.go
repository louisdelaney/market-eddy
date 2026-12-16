package csvfolder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
	"derivatives-analysis/internal/source/sourcetest"
)

const monday = market.Date(20_094) // 2025-01-06

// small is a tiny data source that lives in memory.
type small struct{}

var (
	call = market.Option{Asset: "AAA", Expiry: monday + 11, Strike: 100, Kind: pricing.Call}
	put  = market.Option{Asset: "IDX", Expiry: monday + 11, Strike: 4987.5, Kind: pricing.Put}
)

func (small) Assets(context.Context) ([]market.Asset, error) {
	return []market.Asset{
		{Symbol: "IDX", Name: "The index", DividendYield: 0.015},
		{Symbol: "AAA", Name: "A, with a comma", Sector: "Banks", SharesOutstanding: 50.5, DividendYield: 0.02},
	}, nil
}

func (small) Days(context.Context) ([]market.Day, error) {
	return []market.Day{
		{Date: monday, Rate: 0.04, Closes: map[string]float64{"IDX": 5000, "AAA": 99.01}},
		{Date: monday + 1, Rate: 0.0403, Closes: map[string]float64{"IDX": 5012.34, "AAA": 101}},
	}, nil
}

func (small) Quotes(_ context.Context, date market.Date, _ ...string) (market.Quotes, error) {
	return market.Quotes{
		call: {Bid: 3.3, Ask: 3.45, Volume: 1200, OpenInterest: 45_000},
		put:  {Ask: 0.05 + float64(date-monday)},
	}, nil
}

func (small) Trades(context.Context) ([]portfolio.Trade, error) {
	return []portfolio.Trade{
		{ID: "T1", Date: monday, Instrument: call, Quantity: 2, Price: 3.4},
		{ID: "T2", Date: monday + 1, Instrument: put, Quantity: -3, Price: 0.05},
	}, nil
}

func TestCopyKeepsEverything(t *testing.T) {
	ctx := context.Background()
	folder := New(filepath.Join(t.TempDir(), "new", "folder"))
	if err := folder.Copy(ctx, small{}, small{}); err != nil {
		t.Fatal(err)
	}
	same(t, "assets", folder.Assets, small{}.Assets)
	same(t, "days", folder.Days, small{}.Days)
	same(t, "trades", folder.Trades, small{}.Trades)
	same(t, "quotes",
		func(ctx context.Context) (market.Quotes, error) { return folder.Quotes(ctx, monday+1) },
		func(ctx context.Context) (market.Quotes, error) { return small{}.Quotes(ctx, monday+1) })

	sourcetest.CheckMarket(t, folder)
	sourcetest.CheckTrades(t, folder, folder)
}

func same[T any](t *testing.T, name string, gotFrom, wantFrom func(context.Context) (T, error)) {
	t.Helper()
	got, err := gotFrom(context.Background())
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if want, _ := wantFrom(context.Background()); !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

func TestRejectsBadFiles(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct{ name, file, content string }{
		{"wrong columns", assetsFile, "symbol,price\n"},
		{"same asset twice", assetsFile, "symbol,name,sector,shares_outstanding,dividend_yield\nA,A,X,1,0\nA,A,X,1,0\n"},
		{"days out of order", daysFile, "date,rate\n2025-01-07,0.04\n2025-01-06,0.04\n"},
		{"close on an unknown day", closesFile, "date,symbol,close\n2025-01-09,AAA,100\n"},
		{"two closes", closesFile, "date,symbol,close\n2025-01-06,AAA,100\n2025-01-06,AAA,101\n"},
		{"bad price", "options/2025-01-06.csv", "symbol,expiry,strike,kind,bid,ask,volume,open_interest\nAAA,2025-01-17,100,call,1,cheap,0,0\n"},
		{"unknown kind", "options/2025-01-06.csv", "symbol,expiry,strike,kind,bid,ask,volume,open_interest\nAAA,2025-01-17,100,swap,1,2,0,0\n"},
		{"half a contract", tradesFile,
			"trade_id,date,symbol,expiry,strike,kind,quantity,price\nT1,2025-01-06,AAA,2025-01-17,100,call,0.5,3\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			folder := New(dir)
			if err := folder.Copy(ctx, small{}, small{}); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			_, assets := folder.Assets(ctx)
			_, days := folder.Days(ctx)
			_, quotes := folder.Quotes(ctx, monday)
			_, trades := folder.Trades(ctx)
			if errors.Join(assets, days, quotes, trades) == nil {
				t.Error("expected an error")
			}
		})
	}
}
