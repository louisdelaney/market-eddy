// Package sourcetest checks that a data source keeps to the rules the analysis relies on.
// Every source should have a test that calls it.
package sourcetest

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/market"
)

// CheckMarket tests a source of market data. It looks at quotes for the first, middle and
// last day.
func CheckMarket(t *testing.T, source analysis.MarketSource) {
	t.Helper()
	ctx := context.Background()

	assets, err := source.Assets(ctx)
	if err != nil {
		t.Fatalf("Assets: %v", err)
	}
	if len(assets) == 0 || !assets[0].IsIndex() {
		t.Fatal("Assets: the first one must be an index, with an empty sector")
	}
	known := map[string]bool{}
	for i, a := range assets {
		if a.Symbol == "" || a.Name == "" {
			t.Errorf("asset %d needs a symbol and a name: %+v", i, a)
		}
		if known[a.Symbol] {
			t.Errorf("%s is listed twice", a.Symbol)
		}
		known[a.Symbol] = true
		if a.IsIndex() && i > 0 && !assets[i-1].IsIndex() {
			t.Errorf("%s is an index, so it must come before the companies", a.Symbol)
		}
		if !a.IsIndex() && !(a.SharesOutstanding > 0) {
			t.Errorf("%s needs a number of shares, got %g", a.Symbol, a.SharesOutstanding)
		}
		checkFraction(t, a.Symbol+" dividend yield", a.DividendYield)
	}

	days, err := source.Days(ctx)
	if err != nil {
		t.Fatalf("Days: %v", err)
	}
	if len(days) == 0 {
		t.Fatal("Days: there are none")
	}
	dates := map[market.Date]bool{}
	for i, d := range days {
		if i > 0 && d.Date <= days[i-1].Date {
			t.Errorf("%s comes after %s", d.Date, days[i-1].Date)
		}
		dates[d.Date] = true
		checkFraction(t, d.Date.String()+" interest rate", d.Rate)
		for symbol, close := range d.Closes {
			if !known[symbol] {
				t.Errorf("%s has a price on %s but is not in Assets", symbol, d.Date)
			}
			if !positive(close) {
				t.Errorf("%s closed at %g on %s; leave it out if it did not trade", symbol, close, d.Date)
			}
		}
	}

	for _, i := range []int{0, len(days) / 2, len(days) - 1} {
		date := days[i].Date
		quotes, err := source.Quotes(ctx, date)
		if err != nil {
			t.Errorf("Quotes on %s: %v", date, err)
			continue
		}
		checkQuotes(t, date, quotes, known)
		checkFilter(t, source, date, quotes)
	}

	closed := days[0].Date - 1
	for dates[closed] {
		closed--
	}
	if _, err := source.Quotes(ctx, closed); !errors.Is(err, market.ErrNoData) {
		t.Errorf("Quotes on %s, which is not a trading day, gave %v, want market.ErrNoData", closed, err)
	}
}

func checkQuotes(t *testing.T, date market.Date, quotes market.Quotes, known map[string]bool) {
	t.Helper()
	if len(quotes) == 0 {
		t.Errorf("there are no quotes on %s", date)
	}
	for instrument, q := range quotes {
		switch {
		case !known[instrument.Underlying()]:
			t.Errorf("%s is on %q, which is not in Assets", instrument, instrument.Underlying())
		case instrument.Expires() < date:
			t.Errorf("%s has a quote on %s, after it expired", instrument, date)
		case !(q.Bid >= 0) || !positive(q.Ask) || q.Bid > q.Ask:
			t.Errorf("%s on %s has a bid of %g and an ask of %g", instrument, date, q.Bid, q.Ask)
		case q.Volume < 0 || q.OpenInterest < 0:
			t.Errorf("%s on %s has a volume of %d and an open interest of %d", instrument, date, q.Volume, q.OpenInterest)
		}
	}
}

// checkFilter asks for one asset, which must give the same quotes as asking for everything.
func checkFilter(t *testing.T, source analysis.MarketSource, date market.Date, all market.Quotes) {
	t.Helper()
	if len(all) == 0 {
		return
	}
	symbol := market.InOrder(all)[0].Underlying()
	want := market.Quotes{}
	for instrument, quote := range all {
		if instrument.Underlying() == symbol {
			want[instrument] = quote
		}
	}
	got, err := source.Quotes(context.Background(), date, symbol)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Quotes on %s for %s alone gave %d quotes and error %v, want the same %d as without a filter",
			date, symbol, len(got), err, len(want))
	}
}

// CheckTrades tests a source of trades against the market they were made in.
func CheckTrades(t *testing.T, source analysis.TradeSource, in analysis.MarketSource) {
	t.Helper()
	ctx := context.Background()
	trades, err := source.Trades(ctx)
	if err != nil {
		t.Fatalf("Trades: %v", err)
	}
	ids := map[string]bool{}
	for _, trade := range trades {
		if trade.ID == "" || ids[trade.ID] {
			t.Errorf("trade ID %q is missing or used twice", trade.ID)
		}
		ids[trade.ID] = true
		if trade.Quantity == 0 || !(trade.Price >= 0) {
			t.Errorf("trade %s has a quantity of %d and a price of %g", trade.ID, trade.Quantity, trade.Price)
		}
	}
	// This also finds trades on days without a market, or in something already expired.
	if _, err := analysis.NewService(in, source).Portfolio(ctx); err != nil {
		t.Errorf("the trades cannot be valued: %v", err)
	}
}

// checkFraction catches percentages, such as 4 instead of 0.04.
func checkFraction(t *testing.T, name string, v float64) {
	t.Helper()
	if !(v > -0.5 && v < 0.5) {
		t.Errorf("%s is %g, but should be a fraction such as 0.04 for 4%%", name, v)
	}
}

func positive(v float64) bool { return v > 0 && !math.IsInf(v, 0) }
