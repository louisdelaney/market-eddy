package market

import (
	"fmt"
	"time"
)

// Date is a calendar day, counted from 1 January 1970.
type Date int

func NewDate(year int, month time.Month, day int) Date {
	return Date(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / (24 * 60 * 60))
}

// ParseDate reads a date such as 2025-01-31.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return 0, fmt.Errorf("%q is not a date", s)
	}
	return NewDate(t.Date()), nil
}

func (d Date) time() time.Time { return time.Unix(int64(d)*24*60*60, 0).UTC() }

func (d Date) String() string { return d.time().Format(time.DateOnly) }

func (d Date) Weekend() bool {
	weekday := d.time().Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// YearsUntil returns the time to a later date, counting 365 days to a year.
func (d Date) YearsUntil(later Date) float64 { return float64(later-d) / 365 }

// MonthlyExpiries returns the next n monthly expiry dates, including today if it is one.
// Monthly options expire on the third Friday.
func (d Date) MonthlyExpiries(n int) []Date {
	var expiries []Date
	year, month, _ := d.time().Date()
	for ; len(expiries) < n; month++ {
		first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
		daysToFriday := (int(time.Friday) - int(first.Weekday()) + 7) % 7
		if expiry := NewDate(first.Date()) + Date(daysToFriday+14); expiry >= d {
			expiries = append(expiries, expiry)
		}
	}
	return expiries
}
