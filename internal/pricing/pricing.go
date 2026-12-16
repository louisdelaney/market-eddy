// Package pricing values European options with the Black-Scholes-Merton formula.
package pricing

import (
	"fmt"
	"math"
)

type Kind string

const (
	Call Kind = "call" // the right to buy at the strike
	Put  Kind = "put"  // the right to sell at the strike
)

// Inputs is everything the formula needs. Rates and volatility are yearly, with 0.05
// meaning 5%, and both rates are continuously compounded.
type Inputs struct {
	Kind          Kind
	Price         float64 // of the asset the option is on
	Strike        float64
	Years         float64 // until expiry
	Rate          float64
	DividendYield float64
	Volatility    float64
}

// Value returns what one option is worth, in the same units as the asset price.
func Value(in Inputs) (float64, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	asset := in.Price * math.Exp(-in.DividendYield*in.Years)
	strike := in.Strike * math.Exp(-in.Rate*in.Years)
	sign := 1.0
	if in.Kind == Put {
		sign = -1
	}

	spread := in.Volatility * math.Sqrt(in.Years)
	if spread == 0 { // nothing is uncertain, so only the difference in value is left
		return math.Max(0, sign*(asset-strike)), nil
	}
	d1 := math.Log(asset/strike)/spread + spread/2
	d2 := d1 - spread
	return sign * (asset*normalCDF(sign*d1) - strike*normalCDF(sign*d2)), nil
}

func (in Inputs) validate() error {
	for _, v := range []float64{in.Price, in.Strike, in.Years, in.Rate, in.DividendYield, in.Volatility} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("pricing inputs must be ordinary numbers: %+v", in)
		}
	}
	switch {
	case in.Kind != Call && in.Kind != Put:
		return fmt.Errorf("unknown option kind %q", in.Kind)
	case in.Price <= 0 || in.Strike <= 0:
		return fmt.Errorf("price and strike must be positive, got %g and %g", in.Price, in.Strike)
	case in.Years < 0 || in.Volatility < 0:
		return fmt.Errorf("time and volatility cannot be negative, got %g and %g", in.Years, in.Volatility)
	}
	return nil
}

// normalCDF is the chance that a standard normal variable is below x.
func normalCDF(x float64) float64 {
	return math.Erfc(-x/math.Sqrt2) / 2
}
