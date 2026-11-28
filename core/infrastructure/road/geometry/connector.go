package geometry

import (
	"fmt"
	"math"
	"traffic/core/utils/maths"
)

// Jet is position, unit tangent and arc-length curvature dT/ds.
type Jet struct{ Position, Tangent, Curvature maths.Vec3 }
type Constraints struct {
	Surface                      *Surface
	Contains                     func(maths.Vec3) bool
	MaxGrade, MinRadius, Spacing float64
}

// Connect optimizes fair quintic guide curves in a common surface chart.
// Spatial positions and derivatives are evaluated by composing S(u(t),v(t)).
func Connect(a, b Jet, c Constraints) ([]Curve, error) {
	length := b.Position.Sub(a.Position).Length()
	if length < 1e-6 {
		return nil, fmt.Errorf("coincident connector endpoints")
	}
	build := func(x []float64) []Curve {
		da, db := a.Tangent.Mul(length*x[0]), b.Tangent.Mul(length*x[1])
		root := Quintic(a.Position, b.Position, da, db, a.Curvature.Mul(da.Dot(da)), b.Curvature.Mul(db.Dot(db)))
		if x[2] == 0 && x[3] == 0 {
			root.Surface = c.Surface
			return []Curve{root}
		}
		p, d, dd := root.Eval(.5)
		u, v := maths.Vec3{X: 1}, maths.Vec3{Y: 1}
		if c.Surface != nil {
			u, v = c.Surface.U, c.Surface.V
		}
		p = p.Add(u.Mul(x[2] * length)).Add(v.Mul(x[3] * length))
		curves := []Curve{Quintic(a.Position, p, da.Mul(.5), d.Mul(.5), a.Curvature.Mul(da.Dot(da)*.25), dd.Mul(.25)), Quintic(p, b.Position, d.Mul(.5), db.Mul(.5), dd.Mul(.25), b.Curvature.Mul(db.Dot(db)*.25))}
		for i := range curves {
			curves[i].Surface = c.Surface
		}
		return curves
	}
	score := func(curves []Curve) (float64, bool) {
		total, bending, variation, penalty := 0., 0., 0., 0.
		var last maths.Vec3
		lastK := 0.
		first := true
		steps := 64 // Optimization quadrature; final path compilation samples at requested spacing.
		for _, curve := range curves {
			for i := 0; i <= steps; i++ {
				p, d, dd := curve.Eval(float64(i) / float64(steps))
				if d.Length() < 1e-8 || !p.Finite() {
					return math.Inf(1), false
				}
				k := Curvature(d, dd).Length()
				if c.Contains != nil && !c.Contains(p) {
					return math.Inf(1), false
				}
				if c.MinRadius > 0 {
					penalty += math.Max(0, k-1/c.MinRadius)
				}
				if c.MaxGrade > 0 {
					penalty += math.Max(0, math.Abs(d.Z)/math.Max(1e-9, math.Hypot(d.X, d.Y))-c.MaxGrade)
				}
				if !first {
					ds := p.Sub(last).Length()
					if ds > 1e-8 {
						total += ds
						bending += k * k * ds
						variation += (k - lastK) * (k - lastK) / ds
					}
				}
				last, lastK, first = p, k, false
			}
		}
		return length*bending + .05*length*length*length*variation + .15*total/length + 1e6*penalty, penalty < 1e-9
	}
	best := math.Inf(1)
	var result []Curve
	bestX := []float64{1, 1, 0, 0}
	consider := func(x []float64) {
		curves := build(x)
		cost, ok := score(curves)
		if ok && cost < best {
			best, result, bestX = cost, curves, append([]float64(nil), x...)
		}
	}
	consider([]float64{1, 1, 0, 0})
	if result != nil && best <= .150000001 {
		return result, nil
	}
	// Compare handle lengths instead of accepting the first merely feasible path.
	for _, u := range []float64{.6, 1.2, 1.8} {
		for _, v := range []float64{.6, 1.2, 1.8} {
			consider([]float64{u, v, 0, 0})
		}
	}
	if result == nil {
		for _, u := range []float64{.125, .25, .5, 1, 2, 3} {
			for _, v := range []float64{.125, .25, .5, 1, 2, 3} {
				consider([]float64{u, v, 0, 0})
			}
		}
	}
	if result == nil {
		for _, du := range []float64{-.2, -.1, 0, .1, .2} {
			for _, dv := range []float64{-.2, -.1, 0, .1, .2} {
				consider([]float64{1, 1, du, dv})
			}
		}
	}
	if result == nil {
		for _, curve := range build([]float64{1, 1, 0, 0}) {
			for i := 0; i <= 64; i++ {
				p, d, dd := curve.Eval(float64(i) / 64)
				if !p.Finite() || d.Length() < 1e-8 || (c.Contains != nil && !c.Contains(p)) {
					return nil, fmt.Errorf("shared surface domain failure at t=%g p=%+v d=%+v dd=%+v ", float64(i)/64, p, d, dd)
				}
			}
		}
		return nil, fmt.Errorf("no feasible connector in the shared junction surface domain")
	}
	// Refine tangent lengths without adding unnecessary knots or curb oscillations.
	for step := .15; step > .015; step *= .5 {
		for i := 0; i < 2; i++ {
			for _, sign := range []float64{-1, 1} {
				x := append([]float64(nil), bestX...)
				x[i] += step * sign
				if x[i] > .05 && x[i] < 3.5 {
					consider(x)
				}
			}
		}
	}
	return result, nil
}
