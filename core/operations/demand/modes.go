package demand

import (
	"math/rand"
)

type Shares struct{ Car, Taxi, Metro float64 }

func (s Shares) Choose(r *rand.Rand) string {
	x := r.Float64()
	if x < s.Car {
		return "car"
	}
	if x < s.Car+s.Taxi {
		return "taxi"
	}
	return "metro"
}
