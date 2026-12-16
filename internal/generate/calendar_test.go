package generate

import (
	"slices"
	"testing"
	"time"

	"market-eddy/internal/market"
)

// The real holidays of the New York Stock Exchange.
func TestHolidays(t *testing.T) {
	for year, want := range map[int][]string{
		2022: {
			"2021-12-31", "2022-01-17", "2022-02-21", "2022-04-15", "2022-05-30",
			"2022-06-20", "2022-07-04", "2022-09-05", "2022-11-24", "2022-12-26",
		},
		2025: {
			"2025-01-01", "2025-01-20", "2025-02-17", "2025-04-18", "2025-05-26",
			"2025-06-19", "2025-07-04", "2025-09-01", "2025-11-27", "2025-12-25",
		},
	} {
		if got := text(holidays(year)); !slices.Equal(got, want) {
			t.Errorf("%d: got %v, want %v", year, got, want)
		}
	}
}

func text(dates []market.Date) []string {
	var result []string
	for _, d := range dates {
		result = append(result, d.String())
	}
	return result
}

func TestExpiries(t *testing.T) {
	got := text(expiries(market.NewDate(2025, time.March, 31)))
	// Every Friday for five weeks, then the third Friday of each month. The stock market is
	// closed on Friday 18 April, so those options expire on the Thursday.
	want := []string{
		"2025-04-04", "2025-04-11", "2025-04-17", "2025-04-25", "2025-05-02",
		"2025-05-16", "2025-06-20", "2025-07-18", "2025-08-15", "2025-09-19",
		"2025-10-17", "2025-11-21",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if first := expiries(market.NewDate(2025, time.January, 17))[0]; first.String() != "2025-01-17" {
		t.Errorf("on an expiry day, the first expiry is %s", first)
	}
	if first := expiries(market.NewDate(2025, time.December, 30))[0]; first.String() != "2026-01-02" {
		t.Errorf("at the end of the year, the first expiry is %s", first)
	}
}
