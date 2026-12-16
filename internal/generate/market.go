package generate

import (
	"math"
	"math/rand/v2"
	"time"

	"derivatives-analysis/internal/market"
)

const (
	tradingDays = 252 // in a year
	dayLength   = 1.0 / tradingDays

	startRate   = 0.04
	rateMoves   = 0.008 // yearly standard deviation
	riskPremium = 0.04  // extra yearly return for a company with a beta of 1

	marketVolatility = 0.13 // long-run size of the moves shared by every company
	sectorVolatility = 0.10 // and of those shared by a sector, which stays the same

	// How fast volatility itself moves, relative to its level.
	marketVolatilityMoves = 1.0
	ownVolatilityMoves    = 0.6
	// Volatility usually rises when the market falls.
	fallVolatilityLink = -0.7

	haltsPerYear = 0.1 // for each company

	startSkew        = 0.8
	skewMoves        = 0.6
	minSkew, maxSkew = 0.4, 1.1
)

// shocks are sudden moves on top of the ordinary ones.
type shocks struct{ perYear, smallest, largest float64 }

var (
	crashes      = shocks{4, 0.02, 0.05} // always down, for the whole market
	sectorShocks = shocks{2, 0.015, 0.04}
	companyNews  = shocks{4, 0.02, 0.09} // for each company
)

// variance is how much the shocks add to the expected variance of a year.
func (s shocks) variance() float64 {
	return s.perYear * (s.smallest*s.smallest + s.smallest*s.largest + s.largest*s.largest) / 3
}

// next decides whether a shock happens on a day, and how large it is.
func (s shocks) next(random *rand.Rand) (size float64, happened bool) {
	if random.Float64() >= s.perYear*dayLength {
		return 0, false
	}
	return between(random, s.smallest, s.largest), true
}

// eitherWay makes a shock as likely to be down as up.
func eitherWay(random *rand.Rand, size float64) float64 {
	if random.IntN(2) == 0 {
		return -size
	}
	return size
}

var firstDay = market.NewDate(2025, time.January, 2)

// cause is one hidden reason for price moves.
type cause struct {
	move       float64 // added to the logarithm of the price
	volatility float64 // of this cause, at the close
	shock      bool    // a sudden extra move was added
}

// hiddenDay is everything behind one day's prices. Companies' prices move by their beta
// times the market's move, plus their sector's move, plus their own.
type hiddenDay struct {
	market  cause
	skew    float64
	sectors []cause // in the order of the sectors list

	// These are in the order of the companies.
	own    []cause
	halted []bool
	prices []float64 // including halted companies, whose prices are not published
}

// makeDays makes up closing prices and the reasons behind them. Values are rounded as they
// are made, so saved files hold exactly what was used.
func makeDays(seed uint64, companies []company, count int) ([]market.Day, []hiddenDay) {
	// Each cause has its own random numbers, so adding a company never changes the others.
	stream := func(kind, i int) *rand.Rand {
		return rand.New(rand.NewPCG(seed, uint64(kind)<<32|uint64(i)))
	}
	marketRandom := stream(1, 0)
	sectorRandom := make([]*rand.Rand, len(sectors))
	for i := range sectorRandom {
		sectorRandom[i] = stream(2, i)
	}
	ownRandom := make([]*rand.Rand, len(companies))
	for i := range ownRandom {
		ownRandom[i] = stream(3, i)
	}

	rate := startRate
	hidden := hiddenDay{
		market: cause{volatility: marketVolatility}, skew: startSkew,
		sectors: make([]cause, len(sectors)), own: make([]cause, len(companies)),
		halted: make([]bool, len(companies)), prices: make([]float64, len(companies)),
	}
	for i := range hidden.sectors {
		hidden.sectors[i].volatility = sectorVolatility
	}
	for i, c := range companies {
		hidden.prices[i], hidden.own[i].volatility = c.startPrice, c.ownVolatility
	}

	var days []market.Day
	var causes []hiddenDay
	for date := firstDay; len(days) < count; date++ {
		if !isTradingDay(date) {
			continue
		}
		if len(days) > 0 {
			rate = round(clamp(rate+rateMoves*dayScale*marketRandom.NormFloat64(), 0.001, 0.15), 5)
			hidden = nextHidden(hidden, companies, marketRandom, sectorRandom, ownRandom)
		}
		day := market.Day{Date: date, Rate: rate, Closes: make(map[string]float64, len(companies)+1)}
		day.Closes[indexSymbol] = indexLevel(companies, hidden.prices)
		for i, c := range companies {
			if !hidden.halted[i] {
				day.Closes[c.asset.Symbol] = hidden.prices[i]
			}
		}
		days = append(days, day)
		causes = append(causes, hidden)
	}
	return days, causes
}

var dayScale = math.Sqrt(dayLength)

func nextHidden(last hiddenDay, companies []company, marketRandom *rand.Rand, sectorRandom, ownRandom []*rand.Rand) hiddenDay {
	next := hiddenDay{
		skew:    last.skew + reversion*(startSkew-last.skew)*dayLength + skewMoves*dayScale*marketRandom.NormFloat64(),
		sectors: make([]cause, len(last.sectors)), own: make([]cause, len(last.own)),
		halted: make([]bool, len(last.own)), prices: make([]float64, len(last.own)),
	}
	next.skew = round(clamp(next.skew, minSkew, maxSkew), 5)

	surprise := marketRandom.NormFloat64()
	volatilitySurprise := fallVolatilityLink*surprise +
		math.Sqrt(1-fallVolatilityLink*fallVolatilityLink)*marketRandom.NormFloat64()
	move := riskPremium*dayLength + last.market.volatility*dayScale*surprise
	volatility := nextVolatility(last.market.volatility, marketVolatility, marketVolatilityMoves*volatilitySurprise)
	size, crash := crashes.next(marketRandom)
	if crash {
		move -= size
		volatility *= between(marketRandom, 1.2, 1.5)
	}
	next.market = cause{round(move, 6), round(clamp(volatility, 0.06, 0.9), 5), crash}

	for i, random := range sectorRandom {
		move := sectorVolatility * dayScale * random.NormFloat64()
		size, shock := sectorShocks.next(random)
		if shock {
			move += eitherWay(random, size)
		}
		next.sectors[i] = cause{round(move, 6), sectorVolatility, shock}
	}

	for i, random := range ownRandom {
		volatility := last.own[i].volatility
		move := volatility * dayScale * random.NormFloat64()
		volatility = nextVolatility(volatility, companies[i].ownVolatility, ownVolatilityMoves*random.NormFloat64())
		size, news := companyNews.next(random)
		if news {
			move += eitherWay(random, size)
			volatility *= between(random, 1.05, 1.25)
		}
		next.own[i] = cause{round(move, 6), round(clamp(volatility, 0.05, 1.5), 5), news}
		next.halted[i] = random.Float64() < haltsPerYear*dayLength

		total := companies[i].beta*next.market.move + next.sectors[i%len(sectors)].move + next.own[i].move
		next.prices[i] = max(0.01, round(last.prices[i]*math.Exp(total), 2))
	}
	return next
}

func nextVolatility(now, longRun, surprise float64) float64 {
	return math.Exp(math.Log(now) + reversion*(math.Log(longRun)-math.Log(now))*dayLength + dayScale*surprise)
}

func between(random *rand.Rand, low, high float64) float64 {
	return low + random.Float64()*(high-low)
}

func round(v float64, decimals int) float64 {
	scale := math.Pow10(decimals)
	return math.Round(v*scale) / scale
}

func clamp(v, low, high float64) float64 { return min(max(v, low), high) }
