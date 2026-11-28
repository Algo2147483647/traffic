package geometry

import "testing"

func TestSharedSurfaceAnalyticDerivatives(t *testing.T) {
	s := &Surface{Origin: Vec3{Z: 3}, U: Vec3{X: 1}, V: Vec3{Y: 1}, N: Vec3{Z: 1}, Mouths: []MouthJet{{A: Vec3{X: -10}, B: Vec3{X: 10}, Gradient: Vec3{Y: .1}, YY: .02}, {A: Vec3{X: -10, Y: 30}, B: Vec3{X: 10, Y: 30}, Origin: Vec3{Y: 30, Z: 6}, Gradient: Vec3{Y: .2}, YY: .01}}}
	c := Quintic(Vec3{Y: 0, Z: 3}, Vec3{X: 2, Y: 30, Z: 9}, Vec3{Y: 30}, Vec3{Y: 30}, Vec3{}, Vec3{})
	c.Surface = s
	for _, u := range []float64{.13, .37, .61, .83} {
		p, d, dd := c.Eval(u)
		q := s.Coordinates(p)
		closeVec(t, p, s.Point(q.X, q.Y))
		h := 1e-4
		left, ld, _ := c.Eval(u - h)
		right, rd, _ := c.Eval(u + h)
		if right.Sub(left).Mul(.5/h).Sub(d).Length() > 1e-5 || rd.Sub(ld).Mul(.5/h).Sub(dd).Length() > 1e-4 {
			t.Fatal("incorrect composed derivatives")
		}
	}
	for _, x := range []float64{-9, 0, 9} {
		closeVec(t, s.Point(x, 0), Vec3{X: x, Z: 3})
		closeVec(t, s.Point(x, 30), Vec3{X: x, Y: 30, Z: 9})
	}
}

func TestSurfaceUsesRotatedThreeDimensionalChart(t *testing.T) {
	s := &Surface{Origin: Vec3{X: 11, Y: 7, Z: 19}, U: Vec3{X: .6, Z: .8}, V: Vec3{Y: 1}, N: Vec3{X: -.8, Z: .6}, Mouths: []MouthJet{{A: Vec3{X: -10}, B: Vec3{X: 10}, Gradient: Vec3{Y: .2}, YY: .01}}}
	p := s.Point(3, 4)
	q := s.Coordinates(p)
	closeVec(t, q, Vec3{X: 3, Y: 4, Z: .88})
	guide := s.Origin.Add(s.U.Mul(3)).Add(s.V.Mul(4))
	position, d, dd := s.Compose(guide, s.V, Vec3{})
	closeVec(t, position, p)
	closeVec(t, d, s.V.Add(s.N.Mul(.24)))
	closeVec(t, dd, s.N.Mul(.01))
}
