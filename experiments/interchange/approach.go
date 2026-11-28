package interchange

import (
	"fmt"

	"traffic/core/utils/maths"
)

type approachAxis struct{ origin, t maths.Vec3 }

func (a approachAxis) point(x, y float64) maths.Vec3 {
	return a.origin.Add(a.t.Mul(x)).Add(maths.Vec3{X: -a.t.Y, Y: a.t.X}.Mul(y))
}
func (b *builder) axis(k int) approachAxis {
	t := []maths.Vec3{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}}[k]
	prefix := fmt.Sprintf("%s_S%d_", b.in.ID, k)
	if b.in.Type == "cloverleaf" {
		prefix = fmt.Sprintf("%s_D%d_", b.in.ID, k)
	}
	o := b.in.Center.XY()
	var in, out *maths.Vec3
	for _, p := range b.in.Ports {
		pos := p.Position.XY()
		switch p.ID {
		case prefix + "in":
			in = &pos
			if !p.PositionOnly && p.Forward.XY().Length() > 0 {
				t = p.Forward.XY().Unit()
			}
		case prefix + "out":
			out = &pos
			if !p.PositionOnly && p.Forward.XY().Length() > 0 {
				t = p.Forward.XY().Unit()
			}
		}
	}
	if in != nil && out != nil && out.Sub(*in).Length() > 0 {
		t = out.Sub(*in).Unit()
		o = in.Add(*out).Mul(.5).Sub(maths.Vec3{X: -t.Y, Y: t.X}.Mul(b.in.Conditions.CarriagewayOffset))
	}
	if (in == nil) != (out == nil) {
		anchor := in
		distance := -b.in.Conditions.ApproachReach
		if anchor == nil {
			anchor = out
			distance = -distance
		}
		o = anchor.Sub(t.Mul(distance)).Sub(v(-t.Y, t.X).Mul(b.in.Conditions.CarriagewayOffset))
	}
	return approachAxis{o, t}
}

// Map a local road frame through three independent boundary anchors.
func (b *builder) boundaryMap(ids [3]string, local [3]maths.Vec3, fallback func(maths.Vec3) maths.Vec3) func(maths.Vec3) maths.Vec3 {
	var shift [3]maths.Vec3
	for i, id := range ids {
		for _, port := range b.in.Ports {
			if port.ID == id {
				shift[i] = port.Position.XY().Sub(fallback(local[i]))
				break
			}
		}
	}
	a, c := local[1].Sub(local[0]), local[2].Sub(local[0])
	det := a.X*c.Y - a.Y*c.X
	return func(p maths.Vec3) maths.Vec3 {
		q := p.Sub(local[0])
		u := (q.X*c.Y - q.Y*c.X) / det
		v := (a.X*q.Y - a.Y*q.X) / det
		return fallback(p).Add(shift[0].Mul(1 - u - v)).Add(shift[1].Mul(u)).Add(shift[2].Mul(v))
	}
}
