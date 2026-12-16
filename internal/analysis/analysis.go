// Package analysis answers questions about the market. It is the middle of the program:
// data sources plug in below it, and the web API sits on top.
package analysis

import (
	"context"
	"fmt"

	"derivatives-analysis/internal/alerts"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
	"derivatives-analysis/internal/portfolio"
)

// MarketSource supplies a whole market. Any type with these methods will do: files, a
// database or a web service. Real data has gaps, and the analysis copes with them, so a
// source should leave out what it does not have and never invent it.
//
// The sourcetest package checks that a source keeps to these rules.
type MarketSource interface {
	// Assets returns every index and company, indexes first.
	Assets(ctx context.Context) ([]market.Asset, error)
	// Days returns every trading day, in date order.
	Days(ctx context.Context) ([]market.Day, error)
	// Quotes returns one day's closing quotes for derivatives on the given assets, or on every
	// asset if none are given. A whole market has too many to load for every day at once. The
	// error is market.ErrNoData if the date is not a trading day.
	Quotes(ctx context.Context, date market.Date, symbols ...string) (market.Quotes, error)
}

// TradeSource supplies a portfolio's trades. It is separate from MarketSource because trades
// and prices often come from different places.
type TradeSource interface {
	Trades(ctx context.Context) ([]portfolio.Trade, error)
}

// Service combines a source of each kind with the calculations.
type Service struct {
	market MarketSource
	trades TradeSource
}

func NewService(market MarketSource, trades TradeSource) *Service {
	return &Service{market, trades}
}

// Overview returns how every asset and sector moved on every day.
func (s *Service) Overview(ctx context.Context) (overview.Overview, error) {
	assets, err := s.market.Assets(ctx)
	if err != nil {
		return overview.Overview{}, err
	}
	days, err := s.market.Days(ctx)
	if err != nil {
		return overview.Overview{}, err
	}
	return overview.Build(assets, days), nil
}

// Alerts returns everything out of the ordinary, on every day.
func (s *Service) Alerts(ctx context.Context) ([]alerts.Alert, error) {
	o, err := s.Overview(ctx)
	if err != nil {
		return nil, err
	}
	return alerts.Find(o), nil
}

// Options returns the options on one asset at the close of one day. The error is
// market.ErrNoData if there are none.
func (s *Service) Options(ctx context.Context, date market.Date, symbol string) ([]overview.OptionPair, error) {
	quotes, err := s.market.Quotes(ctx, date, symbol)
	if err != nil {
		return nil, err
	}
	pairs := overview.Options(quotes, symbol)
	if len(pairs) == 0 {
		return nil, fmt.Errorf("%w for options on %q on %s", market.ErrNoData, symbol, date)
	}
	return pairs, nil
}

// Portfolio returns what the portfolio held and was worth on every day.
func (s *Service) Portfolio(ctx context.Context) ([]portfolio.Day, error) {
	trades, err := s.trades.Trades(ctx)
	if err != nil {
		return nil, err
	}
	days, err := s.market.Days(ctx)
	if err != nil {
		return nil, err
	}
	return portfolio.History(days, trades, func(date market.Date, symbols []string) (market.Quotes, error) {
		return s.market.Quotes(ctx, date, symbols...)
	})
}
