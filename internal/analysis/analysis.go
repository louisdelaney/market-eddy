// Package analysis answers questions about the portfolio. It is the middle of the program:
// data sources plug in below it, and the command line and web API sit on top.
package analysis

import (
	"context"

	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
)

// MarketSource supplies market data, in date order. Any type with this method will do:
// files, a database or a web service.
type MarketSource interface {
	Days(ctx context.Context) ([]market.Day, error)
}

// TradeSource supplies the portfolio's trades. It is separate from MarketSource because
// trades and prices often come from different places.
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

// Day is one day's market level next to the portfolio's value.
type Day struct {
	portfolio.DayValue
	Index float64
}

// Days returns every day in order.
func (s *Service) Days(ctx context.Context) ([]Day, error) {
	days, trades, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	values, err := portfolio.Value(days, trades)
	if err != nil {
		return nil, err
	}
	result := make([]Day, len(days))
	for i, v := range values {
		result[i] = Day{v, days[i].Index}
	}
	return result, nil
}

// Positions returns what is held at the close of one day. The error is
// portfolio.ErrNoMarketData if the date is not in the data.
func (s *Service) Positions(ctx context.Context, date market.Date) ([]portfolio.Position, error) {
	days, trades, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	return portfolio.Positions(days, trades, date)
}

func (s *Service) load(ctx context.Context) ([]market.Day, []portfolio.Trade, error) {
	days, err := s.market.Days(ctx)
	if err != nil {
		return nil, nil, err
	}
	trades, err := s.trades.Trades(ctx)
	return days, trades, err
}
