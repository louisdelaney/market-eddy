package generate

import (
	"fmt"
	"math"
	"math/rand/v2"

	"market-eddy/internal/market"
)

const (
	indexSymbol = "IDX"
	startIndex  = 5000
	marketSize  = 50e12 // dollars, for all the companies together
)

// company holds the hidden facts that decide how one company's price behaves.
type company struct {
	asset      market.Asset
	startPrice float64
	// beta is how far the price moves for each 1% move shared by the whole market.
	beta float64
	// ownVolatility is the long-run size of moves that only affect this company.
	ownVolatility float64
}

// sectors are groups of companies that share some of their price moves.
var sectors = []struct {
	code, name, business string
	beta, volatility     float64 // typical for its companies
	dividendYield        float64
}{
	{"TEC", "Technology", "Systems", 1.30, 0.26, 0.004},
	{"SFT", "Software", "Software", 1.25, 0.28, 0.002},
	{"BNK", "Banks", "Bank", 1.15, 0.20, 0.028},
	{"INS", "Insurance", "Insurance", 0.80, 0.17, 0.022},
	{"ENR", "Energy", "Energy", 0.95, 0.25, 0.033},
	{"UTL", "Utilities", "Power", 0.55, 0.15, 0.034},
	{"RET", "Retail", "Stores", 1.00, 0.23, 0.014},
	{"FOD", "Food and drink", "Foods", 0.60, 0.15, 0.027},
	{"TRV", "Travel", "Travel", 1.25, 0.28, 0.008},
	{"IND", "Industry", "Works", 1.05, 0.21, 0.016},
}

// Company names join one part from each list.
var (
	nameStarts = []string{
		"Amber", "Ash", "Birch", "Bramble", "Bright", "Copper", "Crag", "Dusk", "Elder", "Fallow",
		"Fern", "Flint", "Frost", "Glen", "Hazel", "Heather", "Iron", "Kestrel", "Lark", "Linden",
		"Marsh", "Mill", "Moss", "Oak", "Otter", "Quill", "Raven", "Rowan", "Thistle", "Wren",
	}
	nameEnds = []string{
		"bourne", "bridge", "brook", "combe", "dale", "field", "ford", "gate", "hollow", "hurst",
		"ley", "low", "mere", "moor", "ridge", "shaw", "stead", "stone", "well", "wick",
	}
)

// makeCompanies makes up companies of very different sizes. A few are large, and most are
// small, as in a real index.
func makeCompanies(rng *rand.Rand, count int) []company {
	names := rng.Perm(len(nameStarts) * len(nameEnds))
	inSector := make([]int, len(sectors))
	companies := make([]company, count)
	sizes := make([]float64, count)
	var totalSize float64
	for i := range companies {
		s := i % len(sectors) // so that every sector has large and small companies
		inSector[s]++
		sizes[i] = math.Pow(float64(i)+10, -0.9) * between(rng, 0.8, 1.2)
		totalSize += sizes[i]

		// With more companies than names, the same name can appear in different sectors.
		name := names[i%len(names)]
		companies[i] = company{
			asset: market.Asset{
				Symbol: fmt.Sprintf("%s%d", sectors[s].code, inSector[s]),
				Name: fmt.Sprintf("%s%s %s",
					nameStarts[name/len(nameEnds)], nameEnds[name%len(nameEnds)], sectors[s].business),
				Sector:        sectors[s].name,
				DividendYield: round(sectors[s].dividendYield*between(rng, 0.5, 1.5), 4),
			},
			startPrice:    round(math.Exp(between(rng, math.Log(20), math.Log(500))), 2),
			beta:          round(sectors[s].beta*between(rng, 0.75, 1.25), 3),
			ownVolatility: round(sectors[s].volatility*between(rng, 0.7, 1.4), 3),
		}
	}
	for i := range companies {
		thousands := math.Round(marketSize * sizes[i] / totalSize / companies[i].startPrice / 1000)
		companies[i].asset.SharesOutstanding = thousands * 1000
	}
	return companies
}

// indexAsset describes the index made of all the companies.
func indexAsset(companies []company) market.Asset {
	var yield float64
	for _, c := range companies {
		yield += c.asset.SharesOutstanding * c.startPrice / marketSize * c.asset.DividendYield
	}
	return market.Asset{Symbol: indexSymbol, Name: "The index", DividendYield: round(yield, 4)}
}

// indexLevel is proportional to the size of all the companies together. The prices must be
// in the same order as the companies.
func indexLevel(companies []company, prices []float64) float64 {
	var total float64
	for i, c := range companies {
		total += c.asset.SharesOutstanding * prices[i]
	}
	return round(total*startIndex/marketSize, 2)
}

// weight is a company's share of the index.
func (c company) weight(price, index float64) float64 {
	return c.asset.SharesOutstanding * price * startIndex / marketSize / index
}
