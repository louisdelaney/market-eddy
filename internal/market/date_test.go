package market

import (
	"fmt"
	"testing"
	"time"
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
