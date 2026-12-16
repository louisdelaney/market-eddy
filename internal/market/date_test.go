package market

import (
	"testing"
	"time"

	"derivatives-analysis/internal/pricing"
)

func TestDates(t *testing.T) {
	d, err := ParseDate("2025-03-01")
	if err != nil || d != NewDate(2025, time.March, 1) || d.String() != "2025-03-01" || d.Weekday() != time.Saturday {
		t.Errorf("got %s, %s, error %v", d, d.Weekday(), err)
	}
	if got := NewDate(2025, time.January, 1).YearsUntil(NewDate(2026, time.January, 1)); got != 1 {
		t.Errorf("one year is %g years", got)
	}
	if _, err := ParseDate("2025-02-30"); err == nil {
		t.Error("30 February was accepted")
	}
}

func TestOptionPayoff(t *testing.T) {
	call, put := Option{Strike: 100, Kind: pricing.Call}, Option{Strike: 100, Kind: pricing.Put}
	for _, tt := range []struct{ close, call, put float64 }{{120, 20, 0}, {100, 0, 0}, {70, 0, 30}} {
		if c, p := call.Payoff(tt.close), put.Payoff(tt.close); c != tt.call || p != tt.put {
			t.Errorf("at %g: call %g and put %g, want %g and %g", tt.close, c, p, tt.call, tt.put)
		}
	}
}
