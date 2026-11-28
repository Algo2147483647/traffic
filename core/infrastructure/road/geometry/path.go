package geometry

import (
	"math"
	"sort"
	"traffic/core/utils/maths"
)

type Pose3D struct {
	CurveIndex int        `json:"-"`
	Parameter  float64    `json:"-"`
	S          float64    `json:"s"`
	Position   maths.Vec3 `json:"position"`
	Tangent    maths.Vec3 `json:"tangent"`
	Lateral    maths.Vec3 `json:"lateral"`
	Normal     maths.Vec3 `json:"normal"`
	Grade      float64    `json:"grade"`
	Curvature  float64    `json:"curvature"`
}
type Path3D struct {
	Curves  []Curve  `json:"-"`
	Length  float64  `json:"length"`
	Samples []Pose3D `json:"samples"`
}

// QuinticHermite has zero endpoint second derivatives and prescribed spatial tangents.
func (p *Path3D) Sample(s float64) Pose3D {
	if len(p.Samples) == 0 {
		return Pose3D{}
	}
	s = math.Max(0, math.Min(p.Length, s))
	i := sort.Search(len(p.Samples), func(i int) bool { return p.Samples[i].S >= s })
	if i == 0 {
		return p.Samples[0]
	}
	if i >= len(p.Samples) {
		return p.Samples[len(p.Samples)-1]
	}
	a, b := p.Samples[i-1], p.Samples[i]
	u := (s - a.S) / math.Max(1e-12, b.S-a.S)
	mix := func(a, b maths.Vec3) maths.Vec3 { return a.Mul(1 - u).Add(b.Mul(u)) }
	position := mix(a.Position, b.Position)
	curvature := a.Curvature + (b.Curvature-a.Curvature)*u
	t := mix(a.Tangent, b.Tangent).Unit()
	if len(p.Curves) > 0 {
		index := b.CurveIndex
		start := a.Parameter
		if a.CurveIndex != index {
			start = 0
		}
		parameter := start + (b.Parameter-start)*u
		point, d, dd := p.Curves[index].Eval(parameter)
		position = point
		t = d.Unit()
		curvature = Curvature(d, dd).Length()
	}
	l := mix(a.Lateral, b.Lateral)
	l = l.Sub(t.Mul(l.Dot(t))).Unit()
	return Pose3D{S: s, Position: position, Tangent: t, Lateral: l, Normal: t.Cross(l).Unit(), Grade: t.Z / math.Max(1e-9, math.Hypot(t.X, t.Y)), Curvature: curvature}
}

type SurfaceSection struct {
	S     float64      `json:"s"`
	Edges []maths.Vec3 `json:"edges"`
}
