// Package alerts finds things in the market that are out of the ordinary.
//
// Every check is a plain rule with a reason that a person can follow. To add one, write a
// function and put it in the checks list.
package alerts

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
)

// Alert is one unusual thing on one day.
type Alert struct {
	Date   market.Date
	Symbol string // empty for a sector
	Name   string
	Reason string
	Score  float64 // how unusual it is, to put the most important first
}

// A check looks through the whole market for one kind of alert.
type check func(overview.Overview) []Alert

var checks = []check{unusualMoves}

// Find runs every check. Alerts are in date order, with the most unusual first on each day.
func Find(o overview.Overview) []Alert {
	var found []Alert
	for _, check := range checks {
		found = append(found, check(o)...)
	}
	slices.SortStableFunc(found, func(a, b Alert) int {
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(b.Score, a.Score))
	})
	return found
}

const (
	window = 60 // the number of earlier days that decide what is usual
	enough = 20 // the fewest days needed to judge

	// How many times the usual move is unusual. With hundreds of companies, a few make large
	// moves by chance every day, so the bar is higher for them than for the index.
	indexThreshold = 4
	threshold      = 5
)

// unusualMoves finds prices that moved far more than they usually do. Companies are compared
// with their sector, and sectors with the index. A market crash then gives one alert, not one
// for every company.
func unusualMoves(o overview.Overview) []Alert {
	var found []Alert
	add := func(symbol, name, group string, moves []float64, atLeast float64) {
		for day, times := range timesUsual(moves) {
			if times < atLeast {
				continue
			}
			found = append(found, Alert{
				Date: o.Dates[day], Symbol: symbol, Name: name, Score: times,
				Reason: describe(moves[day], times, group),
			})
		}
	}

	var index []float64
	sectors := map[string][]float64{}
	for _, a := range o.Assets {
		if a.IsIndex() {
			add(a.Symbol, a.Name, "", a.Changes, indexThreshold)
			if index == nil {
				index = a.Changes // the first one is the main index
			}
		}
	}
	for _, s := range o.Sectors {
		sectors[s.Name] = s.Changes
		if index != nil {
			add("", s.Name, "the index", difference(s.Changes, index), threshold)
		}
	}
	for _, a := range o.Assets {
		if !a.IsIndex() {
			add(a.Symbol, a.Name, "its sector", difference(a.Changes, sectors[a.Sector]), threshold)
		}
	}
	return found
}

// timesUsual compares the size of each move with the average size of the moves before it.
// The result is zero when there is no move, or too little history to judge.
func timesUsual(moves []float64) []float64 {
	result := make([]float64, len(moves))
	var earlier []float64
	for day, move := range moves {
		if math.IsNaN(move) {
			continue
		}
		size := math.Abs(move)
		if len(earlier) >= enough {
			var total float64
			for _, s := range earlier {
				total += s
			}
			if total > 0 {
				result[day] = size / (total / float64(len(earlier)))
			}
		}
		earlier = append(earlier, size)
		if len(earlier) > window {
			earlier = earlier[1:]
		}
	}
	return result
}

// difference is how far one series was ahead of another, or NaN where either is missing.
func difference(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		result[i] = a[i] - b[i]
	}
	return result
}

func describe(move, times float64, group string) string {
	size := math.Abs(move) * 100
	if group == "" {
		direction := "Rose"
		if move < 0 {
			direction = "Fell"
		}
		return fmt.Sprintf("%s %.1f%%, %.1f times its usual move", direction, size, times)
	}
	direction := "ahead of"
	if move < 0 {
		direction = "behind"
	}
	return fmt.Sprintf("%.1f%% %s %s, %.1f times the usual gap", size, direction, group, times)
}
