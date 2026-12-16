package generate

import "math"

const (
	longRunVolatility = 0.16
	// reversion is how fast volatility returns to its long-run level, per year.
	reversion = 5.0
	// tilt makes low strikes more volatile than high ones, as in real index options.
	tilt = -0.7
	// maxSkew keeps the surface free of arbitrage: skew*(1+|tilt|) must not exceed 2.
	minSkew, maxSkew = 0.4, 1.1
)

// surface is the hidden state behind one day's option prices. It gives a volatility for
// every strike and expiry, using the SSVI formula of Gatheral and Jacquier ("Arbitrage-free
// SVI volatility surfaces"), which avoids prices that would allow a risk-free profit.
type surface struct {
	volatility float64 // of an option at today's price that is about to expire
	skew       float64 // how much volatility depends on the strike
}

func (s surface) at(strike, forward, years float64) float64 {
	// Expected variance up to expiry, for a strike equal to the forward price.
	longRun := longRunVolatility * longRunVolatility
	variance := longRun*years + (s.volatility*s.volatility-longRun)*(1-math.Exp(-reversion*years))/reversion

	steepness := s.skew / math.Sqrt(variance*(1+variance))
	x := steepness * math.Log(strike/forward)
	total := variance / 2 * (1 + tilt*x + math.Sqrt((x+tilt)*(x+tilt)+1-tilt*tilt))
	return math.Sqrt(total / years)
}
