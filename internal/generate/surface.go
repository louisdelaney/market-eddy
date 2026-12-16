package generate

import "math"

// reversion is how fast volatility returns to its long-run level, per year.
const reversion = 5.0

// smile is how volatility depends on the strike, using the SSVI formula of Gatheral and
// Jacquier ("Arbitrage-free SVI volatility surfaces"). It avoids prices that would allow a
// risk-free profit, as long as size*(1+|tilt|) is at most 2.
type smile struct {
	size float64
	tilt float64 // negative makes low strikes more volatile than high ones
}

// volatility returns the yearly volatility for one strike. The variance is the total
// expected up to expiry, for a strike equal to the forward price.
func (s smile) volatility(strike, forward, years, variance float64) float64 {
	x := s.size / math.Sqrt(variance*(1+variance)) * math.Log(strike/forward)
	total := variance / 2 * (1 + s.tilt*x + math.Sqrt((x+s.tilt)*(x+s.tilt)+1-s.tilt*s.tilt))
	return math.Sqrt(total / years)
}

// expectedVariance is the total variance up to expiry, when volatility starts at one level
// and drifts back to another.
func expectedVariance(volatility, longRun, years float64) float64 {
	longRun *= longRun
	return longRun*years + (volatility*volatility-longRun)*(1-math.Exp(-reversion*years))/reversion
}
