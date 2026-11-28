package geometry

import (
	"math"
	"testing"
)

func closeVec(t *testing.T, a, b Vec3) {
	t.Helper()
	if a.Sub(b).Length() > 1e-7 {
		t.Fatalf("jet mismatch: %v %v", a, b)
	}
}
func TestConnectorG2(t *testing.T) {
	a := Jet{Position: Vec3{}, Tangent: Vec3{X: 1}, Curvature: Vec3{Y: .002, Z: .001}}
	b := Jet{Position: Vec3{X: 80, Y: 50, Z: 4}, Tangent: Vec3{Y: 1}, Curvature: Vec3{X: -.001, Z: .001}}
	curves, e := Connect(a, b, Constraints{Spacing: .5})
	if e != nil {
		t.Fatal(e)
	}
	for i, c := range curves {
		p, d, dd := c.Eval(0)
		q, v, aa := c.Eval(1)
		if i == 0 {
			closeVec(t, p, a.Position)
			closeVec(t, d.Unit(), a.Tangent)
			closeVec(t, Curvature(d, dd), a.Curvature)
		}
		if i == len(curves)-1 {
			closeVec(t, q, b.Position)
			closeVec(t, v.Unit(), b.Tangent)
			closeVec(t, Curvature(v, aa), b.Curvature)
		}
		if i > 0 {
			x, dx, ddx := curves[i-1].Eval(1)
			closeVec(t, p, x)
			closeVec(t, d, dx)
			closeVec(t, dd, ddx)
		}
	}
}
func TestConnectorRejectsInfeasibleGrade(t *testing.T) {
	a := Jet{Tangent: Vec3{X: 1, Z: 1}.Unit()}
	b := Jet{Position: Vec3{X: 10, Z: 10}, Tangent: a.Tangent}
	if _, e := Connect(a, b, Constraints{MaxGrade: .1, Spacing: 1}); e == nil {
		t.Fatal("infeasible grade accepted")
	}
}
func TestConnectorSurfaceAndRadius(t *testing.T) {
	a := Jet{Tangent: Vec3{X: 1}}
	b := Jet{Position: Vec3{X: 40, Y: 20}, Tangent: Vec3{Y: 1}}
	c := Constraints{MinRadius: 2, MaxGrade: .1, Spacing: .25, Surface: &Surface{U: Vec3{X: 1}, V: Vec3{Y: 1}, N: Vec3{Z: 1}, Mouths: []MouthJet{{A: Vec3{X: -100, Y: -100}, B: Vec3{X: 100, Y: -100}}}}, Contains: func(p Vec3) bool {
		return p.X >= -1e-7 && p.Y >= -1e-7 && p.X <= 40.00001 && p.Y <= 20.00001
	}}
	curves, e := Connect(a, b, c)
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i < len(curves); i++ {
		p, d, dd := curves[i-1].Eval(1)
		q, e, ee := curves[i].Eval(0)
		closeVec(t, p, q)
		closeVec(t, d, e)
		closeVec(t, dd, ee)
	}
	for _, curve := range curves {
		for i := 0; i <= 500; i++ {
			p, d, dd := curve.Eval(float64(i) / 500)
			if math.Abs(p.Z) > .001 || Curvature(d, dd).Length() > .5001 {
				t.Fatal("constraint violation")
			}
		}
	}
}
