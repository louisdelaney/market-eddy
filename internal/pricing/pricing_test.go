package pricing

import (
	"math"
	"testing"
)

func value(t *testing.T, in Inputs) float64 {
	t.Helper()
	v, err := Value(in)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Textbook examples, to the number of decimals each book prints.
func TestPublishedValues(t *testing.T) {
	for _, tt := range []struct {
		source   string
		in       Inputs
		want     float64
		decimals int
	}{
		{"Hull, Options, Futures and Other Derivatives, stock option example",
			Inputs{Call, 42, 40, 0.5, 0.10, 0, 0.20}, 4.76, 2},
		{"Hull, same example, put",
			Inputs{Put, 42, 40, 0.5, 0.10, 0, 0.20}, 0.81, 2},
		{"Hull, index option example",
			Inputs{Call, 930, 900, 2.0 / 12, 0.08, 0.03, 0.20}, 51.83, 2},
		{"Haug, Complete Guide to Option Pricing Formulas, Black-Scholes example",
			Inputs{Call, 60, 65, 0.25, 0.08, 0, 0.30}, 2.1334, 4},
		{"Haug, dividend yield example",
			Inputs{Put, 100, 95, 0.5, 0.10, 0.05, 0.20}, 2.4648, 4},
	} {
		t.Run(tt.source, func(t *testing.T) {
			scale := math.Pow(10, float64(tt.decimals))
			if got := value(t, tt.in); math.Round(got*scale) != math.Round(tt.want*scale) {
				t.Errorf("got %.6f, want %v", got, tt.want)
			}
		})
	}
}

// Buying a call and selling a put must cost the same as the asset minus the strike,
// both in today's money. This holds whatever the volatility is.
func TestPutCallParity(t *testing.T) {
	for _, strike := range []float64{3000, 4500, 5000, 5500, 8000} {
		for _, years := range []float64{0, 1.0 / 365, 0.25, 2} {
			for _, volatility := range []float64{0, 0.05, 0.2, 0.9} {
				in := Inputs{Call, 5000, strike, years, 0.04, 0.015, volatility}
				call := value(t, in)
				in.Kind = Put
				put := value(t, in)
				want := 5000*math.Exp(-0.015*years) - strike*math.Exp(-0.04*years)
				if math.Abs(call-put-want) > 1e-9 {
					t.Errorf("strike %g, %g years, volatility %g: gap of %g", strike, years, volatility, call-put-want)
				}
			}
		}
	}
}

func TestValueAtExpiry(t *testing.T) {
	for _, tt := range []struct {
		kind         Kind
		strike, want float64
	}{{Call, 4900, 100}, {Call, 5100, 0}, {Put, 4900, 0}, {Put, 5100, 100}} {
		if got := value(t, Inputs{tt.kind, 5000, tt.strike, 0, 0.04, 0.015, 0.2}); got != tt.want {
			t.Errorf("%s at %g: got %g, want %g", tt.kind, tt.strike, got, tt.want)
		}
	}
}

func TestRejectsBadInputs(t *testing.T) {
	good := Inputs{Call, 5000, 5000, 1, 0.04, 0.015, 0.2}
	for name, change := range map[string]func(*Inputs){
		"unknown kind":        func(in *Inputs) { in.Kind = "swap" },
		"zero price":          func(in *Inputs) { in.Price = 0 },
		"negative strike":     func(in *Inputs) { in.Strike = -1 },
		"already expired":     func(in *Inputs) { in.Years = -0.1 },
		"negative volatility": func(in *Inputs) { in.Volatility = -0.1 },
		"not a number":        func(in *Inputs) { in.Rate = math.NaN() },
	} {
		in := good
		change(&in)
		if _, err := Value(in); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
