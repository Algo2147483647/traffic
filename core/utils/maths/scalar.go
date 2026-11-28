package maths

import "math"

func Finite(v float64) bool       { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func Distance3(a, b Vec3) float64 { return a.Sub(b).Length() }

func NonNegativeFinite(value float64) float64 {
	if value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

func WrapDegrees(a float64) float64 { return math.Remainder(a, 360) }
