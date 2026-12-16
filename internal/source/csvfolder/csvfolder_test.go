package csvfolder

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
	"derivatives-analysis/internal/pricing"
)

func TestSaveAndLoad(t *testing.T) {
	expiry := market.NewDate(2025, time.January, 17)
	call := market.Option{Expiry: expiry, Strike: 5000, Kind: pricing.Call}
	put := market.Option{Expiry: expiry, Strike: 4987.5, Kind: pricing.Put}
	first := market.NewDate(2025, time.January, 2)
	days := []market.Day{
		{Date: first, Index: 5000, Rate: 0.04, DividendYield: 0.015, Prices: map[market.Instrument]float64{call: 70.35, put: 61.2}},
		{Date: first + 1, Index: 5012.34, Rate: 0.04033, DividendYield: 0.015, Prices: map[market.Instrument]float64{put: 0}},
	}
	trades := []portfolio.Trade{
		{ID: "T1", Date: first, Instrument: call, Quantity: 2, Price: 70.4},
		{ID: "T2", Date: first + 1, Instrument: put, Quantity: -3, Price: 0.05},
	}

	folder := New(filepath.Join(t.TempDir(), "new", "folder"))
	if err := folder.Save(days, trades); err != nil {
		t.Fatal(err)
	}
	gotDays, err := folder.Days(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	gotTrades, err := folder.Trades(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotDays, days) {
		t.Errorf("got %v, want %v", gotDays, days)
	}
	if !reflect.DeepEqual(gotTrades, trades) {
		t.Errorf("got %v, want %v", gotTrades, trades)
	}
}

func TestRejectsBadFiles(t *testing.T) {
	const (
		days    = "date,index,rate,dividend_yield\n2025-01-02,5000,0.04,0.015\n"
		options = "date,expiry,strike,kind,price\n"
		price   = "2025-01-02,2025-01-17,5000,call,70\n"
		trades  = "trade_id,date,expiry,strike,kind,quantity,price\n"
	)
	for name, files := range map[string][3]string{
		"wrong columns":       {"date,price\n", options, trades},
		"days out of order":   {days + "2025-01-01,5000,0.04,0.015\n", options, trades},
		"bad price":           {days, options + "2025-01-02,2025-01-17,5000,call,cheap\n", trades},
		"unknown kind":        {days, options + "2025-01-02,2025-01-17,5000,swap,70\n", trades},
		"two prices":          {days, options + price + price, trades},
		"option on a day off": {days, options + "2025-01-04,2025-01-17,5000,call,70\n", trades},
		"half a contract":     {days, options + price, trades + "T1,2025-01-02,2025-01-17,5000,call,0.5,70\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for i, file := range []string{marketFile, optionsFile, tradesFile} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(files[i]), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, daysErr := New(dir).Days(context.Background())
			_, tradesErr := New(dir).Trades(context.Background())
			if daysErr == nil && tradesErr == nil {
				t.Error("expected an error")
			}
		})
	}
}
