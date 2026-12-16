package market

import (
	"fmt"
	"strconv"

	"derivatives-analysis/internal/pricing"
)

// Option is a listed index option that can only be exercised at expiry.
type Option struct {
	Expiry Date
	Strike float64
	Kind   pricing.Kind
}

func (o Option) String() string {
	return fmt.Sprintf("%s %s %s", o.Expiry, strconv.FormatFloat(o.Strike, 'f', -1, 64), o.Kind)
}

func (o Option) Expires() Date { return o.Expiry }

func (o Option) PointValue() float64 { return 100 }
