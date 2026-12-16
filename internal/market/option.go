package market

import (
	"cmp"
	"fmt"
	"strconv"

	"derivatives-analysis/internal/pricing"
)

// Option is one listed option.
type Option struct {
	Asset  string // symbol
	Expiry Date
	Strike float64
	Kind   pricing.Kind
}

func (o Option) String() string {
	return fmt.Sprintf("%s %s %s %s", o.Asset, o.Expiry, strconv.FormatFloat(o.Strike, 'f', -1, 64), o.Kind)
}

func (o Option) Underlying() string { return o.Asset }

func (o Option) Expires() Date { return o.Expiry }

func (o Option) PointValue() float64 { return 100 }

func (o Option) Payoff(close float64) float64 {
	if o.Kind == pricing.Put {
		return max(0, o.Strike-close)
	}
	return max(0, close-o.Strike)
}

// CompareOptions orders options by asset, expiry, strike and then kind.
func CompareOptions(a, b Option) int {
	return cmp.Or(
		cmp.Compare(a.Asset, b.Asset), cmp.Compare(a.Expiry, b.Expiry),
		cmp.Compare(a.Strike, b.Strike), cmp.Compare(a.Kind, b.Kind),
	)
}
