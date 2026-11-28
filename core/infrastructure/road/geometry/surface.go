package geometry

import (
	"math"
	"traffic/core/utils/maths"
)

// Surface is a local three-dimensional chart derived from road mouth jets.
// Triangles are consumers of this evaluator, never its source.
type Surface struct {
	Origin, U, V, N maths.Vec3
	Mouths          []MouthJet
}
type MouthJet struct {
	A, B       maths.Vec3
	Origin     maths.Vec3
	Gradient   maths.Vec3
	XX, XY, YY float64
}
type differential struct{ v, x, y, xx, xy, yy float64 }

func constant(v float64) differential { return differential{v: v} }
func (a differential) add(b differential) differential {
	return differential{a.v + b.v, a.x + b.x, a.y + b.y, a.xx + b.xx, a.xy + b.xy, a.yy + b.yy}
}
func (a differential) scale(v float64) differential {
	return differential{a.v * v, a.x * v, a.y * v, a.xx * v, a.xy * v, a.yy * v}
}
func (a differential) mul(b differential) differential {
	return differential{a.v * b.v, a.x*b.v + a.v*b.x, a.y*b.v + a.v*b.y, a.xx*b.v + 2*a.x*b.x + a.v*b.xx, a.xy*b.v + a.x*b.y + a.y*b.x + a.v*b.xy, a.yy*b.v + 2*a.y*b.y + a.v*b.yy}
}
func (a differential) pow(n float64) differential {
	v := math.Pow(a.v, n)
	d := n * math.Pow(a.v, n-1)
	dd := n * (n - 1) * math.Pow(a.v, n-2)
	return differential{v, d * a.x, d * a.y, d*a.xx + dd*a.x*a.x, d*a.xy + dd*a.x*a.y, d*a.yy + dd*a.y*a.y}
}
func (s *Surface) Coordinates(p maths.Vec3) maths.Vec3 {
	v := p.Sub(s.Origin)
	return maths.Vec3{X: v.Dot(s.U), Y: v.Dot(s.V), Z: v.Dot(s.N)}
}
func (s *Surface) field(u, v float64) differential {
	flat := len(s.Mouths) > 0
	for _, m := range s.Mouths {
		if m.Origin.Z != s.Mouths[0].Origin.Z || m.Gradient.X != 0 || m.Gradient.Y != 0 || m.XX != 0 || m.XY != 0 || m.YY != 0 {
			flat = false
			break
		}
	}
	if flat {
		return constant(s.Mouths[0].Origin.Z)
	}
	x, y := differential{v: u, x: 1}, differential{v: v, y: 1}
	num, den := constant(0), constant(0)
	// Relative weights avoid numerical overflow near a mouth; common scaling cancels.
	var distanceBuffer, polynomialBuffer [16]differential
	distances, polynomials := distanceBuffer[:], polynomialBuffer[:]
	if len(s.Mouths) > 16 {
		distances = make([]differential, len(s.Mouths))
		polynomials = make([]differential, len(s.Mouths))
	}
	distances, polynomials = distances[:len(s.Mouths)], polynomials[:len(s.Mouths)]
	minimum := math.Inf(1)
	for i, m := range s.Mouths {
		dx, dy := x.add(constant(-m.Origin.X)), y.add(constant(-m.Origin.Y))
		poly := constant(m.Origin.Z).add(dx.scale(m.Gradient.X)).add(dy.scale(m.Gradient.Y)).add(dx.mul(dx).scale(.5 * m.XX)).add(dx.mul(dy).scale(m.XY)).add(dy.mul(dy).scale(.5 * m.YY))
		ex, ey := m.B.X-m.A.X, m.B.Y-m.A.Y
		length := math.Hypot(ex, ey)
		ex /= length
		ey /= length
		ax, ay := x.add(constant(-m.A.X)), y.add(constant(-m.A.Y))
		along := ax.scale(ex).add(ay.scale(ey))
		normal := ax.scale(-ey).add(ay.scale(ex))
		distance := normal.mul(normal)
		// Fourth-power end caps make the finite-mouth distance C2, including its ends.
		if along.v < 0 {
			distance = distance.add(along.pow(4).scale(1 / (length * length)))
		} else if along.v > length {
			distance = distance.add(along.add(constant(-length)).pow(4).scale(1 / (length * length)))
		}
		if distance.v < 1e-18 {
			return poly
		}
		distances[i], polynomials[i] = distance, poly
		minimum = math.Min(minimum, distance.v)
	}
	for i, d := range distances {
		weight := d.scale(1 / minimum).pow(-3)
		num = num.add(weight.mul(polynomials[i]))
		den = den.add(weight)
	}
	return num.mul(den.pow(-1))
}
func (s *Surface) Point(u, v float64) maths.Vec3 {
	h := s.field(u, v)
	return s.Origin.Add(s.U.Mul(u)).Add(s.V.Mul(v)).Add(s.N.Mul(h.v))
}

// Compose differentiates S(u(t),v(t)) analytically, including the Hessian terms.
func (s *Surface) Compose(p, d, dd maths.Vec3) (maths.Vec3, maths.Vec3, maths.Vec3) {
	q := s.Coordinates(p)
	h := s.field(q.X, q.Y)
	du, dv := d.Dot(s.U), d.Dot(s.V)
	ddu, ddv := dd.Dot(s.U), dd.Dot(s.V)
	position := s.Origin.Add(s.U.Mul(q.X)).Add(s.V.Mul(q.Y)).Add(s.N.Mul(h.v))
	tangent := s.U.Mul(du).Add(s.V.Mul(dv)).Add(s.N.Mul(h.x*du + h.y*dv))
	acceleration := s.U.Mul(ddu).Add(s.V.Mul(ddv)).Add(s.N.Mul(h.x*ddu + h.y*ddv + h.xx*du*du + 2*h.xy*du*dv + h.yy*dv*dv))
	return position, tangent, acceleration
}

// Height is only a vertical query adapter for display/picking, not a curve builder.
func (s *Surface) Height(p maths.Vec3) float64 {
	q := s.Coordinates(p)
	u, v := q.X, q.Y
	for i := 0; i < 12; i++ {
		h := s.field(u, v)
		a := s.Origin.Add(s.U.Mul(u)).Add(s.V.Mul(v)).Add(s.N.Mul(h.v))
		dx, dy := a.X-p.X, a.Y-p.Y
		if math.Hypot(dx, dy) < 1e-10 {
			return a.Z
		}
		du, dv := s.U.Add(s.N.Mul(h.x)), s.V.Add(s.N.Mul(h.y))
		det := du.X*dv.Y - du.Y*dv.X
		u -= (dx*dv.Y - dy*dv.X) / det
		v -= (dy*du.X - dx*du.Y) / det
	}
	return s.Point(u, v).Z
}
