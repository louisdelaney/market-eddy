package generate

import (
	"slices"
	"time"

	"derivatives-analysis/internal/market"
)

// Options are listed for the next few Fridays, and for the third Friday of later months.
const (
	weeklyExpiries  = 5
	monthlyExpiries = 8
)

// isTradingDay follows the usual holidays of the US stock market.
func isTradingDay(d market.Date) bool {
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return false
	}
	return !slices.Contains(holidays(d.Year()), d)
}

func holidays(year int) []market.Date {
	return []market.Date{
		observed(market.NewDate(year, time.January, 1)),
		nthWeekday(year, time.January, time.Monday, 3),
		nthWeekday(year, time.February, time.Monday, 3),
		easter(year) - 2,
		nthWeekday(year, time.June, time.Monday, 1) - 7, // the last Monday in May
		observed(market.NewDate(year, time.June, 19)),
		observed(market.NewDate(year, time.July, 4)),
		nthWeekday(year, time.September, time.Monday, 1),
		nthWeekday(year, time.November, time.Thursday, 4),
		observed(market.NewDate(year, time.December, 25)),
	}
}

// observed moves a holiday off the weekend.
func observed(d market.Date) market.Date {
	switch d.Weekday() {
	case time.Saturday:
		return d - 1
	case time.Sunday:
		return d + 1
	}
	return d
}

func nthWeekday(year int, month time.Month, weekday time.Weekday, n int) market.Date {
	first := market.NewDate(year, month, 1)
	return first + market.Date((int(weekday)-int(first.Weekday())+7)%7+7*(n-1))
}

// easter returns Easter Sunday, using the anonymous Gregorian algorithm.
func easter(year int) market.Date {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	g := (8*b + 13) / 25
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 19*l) / 433
	month := (h + l - 7*m + 90) / 25
	day := (h + l - 7*m + 33*month + 19) % 32
	return market.NewDate(year, time.Month(month), day)
}

// expiries returns the expiry dates on offer on a day, soonest first. Options expire a day
// early when the Friday is a holiday.
func expiries(d market.Date) []market.Date {
	var dates []market.Date
	add := func(friday market.Date) bool {
		for !isTradingDay(friday) {
			friday--
		}
		if friday < d {
			return false
		}
		dates = append(dates, friday)
		return true
	}
	friday := d + market.Date((int(time.Friday)-int(d.Weekday())+7)%7)
	for found := 0; found < weeklyExpiries; friday += 7 {
		if add(friday) {
			found++
		}
	}
	year, month := d.Year(), d.Month()
	for found := 0; found < monthlyExpiries; month++ {
		if month > time.December {
			year, month = year+1, time.January
		}
		if add(nthWeekday(year, month, time.Friday, 3)) {
			found++
		}
	}
	slices.Sort(dates)
	return slices.Compact(dates)
}
