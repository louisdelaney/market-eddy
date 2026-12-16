package market

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"derivatives-analysis/internal/pricing"
)

func TestMonthlyExpiries(t *testing.T) {
	for _, tt := range []struct {
		from Date
		want string
	}{
		{NewDate(2025, time.January, 2), "[2025-01-17 2025-02-21 2025-03-21]"},
		{NewDate(2025, time.January, 17), "[2025-01-17 2025-02-21 2025-03-21]"}, // expires today
		{NewDate(2025, time.January, 18), "[2025-02-21 2025-03-21 2025-04-18]"},
		{NewDate(2025, time.November, 30), "[2025-12-19 2026-01-16 2026-02-20]"}, // into the next year
	} {
		if got := fmt.Sprint(tt.from.MonthlyExpiries(3)); got != tt.want {
			t.Errorf("from %s: got %s, want %s", tt.from, got, tt.want)
		}
	}
}

func TestDates(t *testing.T) {
	d, err := ParseDate("2025-03-01")
	if err != nil || d != NewDate(2025, time.March, 1) || d.String() != "2025-03-01" || !d.Weekend() {
		t.Errorf("got %s, weekend %v, error %v", d, d.Weekend(), err)
	}
	if got := NewDate(2025, time.January, 1).YearsUntil(NewDate(2026, time.January, 1)); got != 1 {
		t.Errorf("one year is %g years", got)
	}
	if _, err := ParseDate("2025-02-30"); err == nil {
		t.Error("30 February was accepted")
	}
}

func TestSaveAndLoad(t *testing.T) {
	expiry := NewDate(2025, time.January, 17)
	want := []Day{
		{NewDate(2025, time.January, 2), 5000, 0.04, 0.015, map[Contract]float64{
			{expiry, 5000, pricing.Call}: 70.35, {expiry, 5000, pricing.Put}: 61.2,
		}},
		{NewDate(2025, time.January, 3), 5012.34, 0.04033, 0.015, map[Contract]float64{{expiry, 4987.5, pricing.Put}: 0}},
	}
	dir := t.TempDir()
	if err := Save(dir, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLoadRejectsBadFiles(t *testing.T) {
	const (
		days    = "date,index,rate,dividend_yield\n2025-01-02,5000,0.04,0.015\n"
		options = "date,expiry,strike,kind,price\n"
		price   = "2025-01-02,2025-01-17,5000,call,70\n"
	)
	for name, files := range map[string][2]string{
		"wrong columns":       {"date,price\n", options},
		"days out of order":   {days + "2025-01-01,5000,0.04,0.015\n", options},
		"bad number":          {days, options + "2025-01-02,2025-01-17,5000,call,cheap\n"},
		"unknown kind":        {days, options + "2025-01-02,2025-01-17,5000,swap,70\n"},
		"two prices":          {days, options + price + price},
		"option on a day off": {days, options + "2025-01-04,2025-01-17,5000,call,70\n"},
	} {
		dir := t.TempDir()
		for i, file := range []string{marketFile, optionsFile} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(files[i]), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Load(dir); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
