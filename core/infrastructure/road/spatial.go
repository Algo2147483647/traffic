package model

import (
	"fmt"
	"math"
	"sort"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

type Vec3 = maths.Vec3

type Curve3D = geometry.Curve

type Pose3D struct {
	CurveIndex int     `json:"-"`
	Parameter  float64 `json:"-"`
	S          float64 `json:"s"`
	Position   Vec3    `json:"position"`
	Tangent    Vec3    `json:"tangent"`
	Lateral    Vec3    `json:"lateral"`
	Normal     Vec3    `json:"normal"`
	Grade      float64 `json:"grade"`
	Curvature  float64 `json:"curvature"`
}
type Path3D struct {
	Curves  []Curve3D `json:"-"`
	Length  float64   `json:"length"`
	Samples []Pose3D  `json:"samples"`
}

// QuinticHermite has zero endpoint second derivatives and prescribed spatial tangents.
func QuinticHermite(a, b, ta, tb Vec3, handle float64) Curve3D {
	da, db := ta.Unit().Mul(handle), tb.Unit().Mul(handle)
	return Curve3D{Controls: []Vec3{a, a.Add(da), a.Add(da.Mul(2)), b.Sub(db.Mul(2)), b.Sub(db), b}}
}
func CompilePath3D(curves []Curve3D, spacing float64) (Path3D, error) {
	out := Path3D{}
	if !maths.Finite(spacing) || spacing < .25 {
		return out, fmt.Errorf("sampling spacing must be finite and at least 0.25 metres")
	}
	var lateral Vec3
	for curveIndex, c := range curves {
		if len(c.Controls) < 2 || len(c.Controls) > 6 {
			return out, fmt.Errorf("spatial curve requires 2 to 6 controls")
		}
		if math.IsNaN(c.BankStart) || math.IsNaN(c.BankEnd) || math.IsInf(c.BankStart, 0) || math.IsInf(c.BankEnd, 0) {
			return out, fmt.Errorf("nonfinite bank angle")
		}
		length := 0.
		for i, p := range c.Controls {
			if !p.Finite() {
				return out, fmt.Errorf("nonfinite spatial control")
			}
			if i > 0 {
				length += p.Sub(c.Controls[i-1]).Length()
			}
		}
		if length < 1e-6 {
			return out, fmt.Errorf("degenerate spatial curve")
		}
		count := int(math.Max(2, math.Ceil(length/spacing)))
		// A straight, unbanked segment is represented exactly by its endpoints.
		if len(c.Controls) == 2 && c.BankStart == c.BankEnd {
			count = 1
		}
		if count > 10000 {
			return out, fmt.Errorf("spatial sampling budget exceeded")
		}
		for i := 0; i <= count; i++ {
			p, d, dd := c.Eval(float64(i) / float64(count))
			if d.Length() < 1e-9 {
				return out, fmt.Errorf("stationary spatial tangent")
			}
			t := d.Unit()
			if len(out.Samples) > 0 {
				prev := out.Samples[len(out.Samples)-1]
				gap := p.Sub(prev.Position).Length()
				if i == 0 {
					if gap > 1e-5 || prev.Tangent.Dot(t) < .99999 {
						return out, fmt.Errorf("discontinuous spatial segments")
					}
					continue
				}
				out.Length += gap
			}
			// Superelevation is measured against gravity. Transporting the previous
			// crossfall accumulates torsion around a 3D loop and leaves its exit
			// tilted even when the specified bank is zero.
			if math.Hypot(t.X, t.Y) > 1e-9 {
				lateral = Vec3{-t.Y, t.X, 0}.Unit()
			} else {
				lateral = lateral.Sub(t.Mul(lateral.Dot(t))).Unit()
			}
			bank := c.BankStart + (c.BankEnd-c.BankStart)*float64(i)/float64(count)
			up := t.Cross(lateral).Unit()
			side := lateral.Mul(math.Cos(bank)).Add(up.Mul(math.Sin(bank)))
			out.Samples = append(out.Samples, Pose3D{CurveIndex: curveIndex, Parameter: float64(i) / float64(count), S: out.Length, Position: p, Tangent: t, Lateral: side, Normal: t.Cross(side).Unit(), Grade: t.Z / math.Max(1e-9, math.Hypot(t.X, t.Y)), Curvature: d.Cross(dd).Length() / math.Pow(d.Length(), 3)})
		}
	}
	return out, nil
}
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
	mix := func(a, b Vec3) Vec3 { return a.Mul(1 - u).Add(b.Mul(u)) }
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
		curvature = geometry.Curvature(d, dd).Length()
	}
	l := mix(a.Lateral, b.Lateral)
	l = l.Sub(t.Mul(l.Dot(t))).Unit()
	return Pose3D{S: s, Position: position, Tangent: t, Lateral: l, Normal: t.Cross(l).Unit(), Grade: t.Z / math.Max(1e-9, math.Hypot(t.X, t.Y)), Curvature: curvature}
}
func (w *Way) Sample3D(s, lane float64) Pose3D {
	if len(w.Spatial.Samples) == 0 {
		panic("road spatial path was not compiled")
	}
	p := w.Spatial.Sample(s)
	offset := w.SectionAt(s).LaneOffset(lane)
	p.Position = w.LanePoint(s, lane)
	if math.Abs(offset) > 1e-9 || len(w.CrossSections) > 0 {
		d := w.LanePoint(s+.25, lane).Sub(w.LanePoint(s-.25, lane))
		if d.Length() > 1e-9 {
			p.Tangent = d.Unit()
			p.Normal = p.Tangent.Cross(p.Lateral).Unit()
			p.Lateral = p.Normal.Cross(p.Tangent).Unit()
			p.Grade = p.Tangent.Z / math.Max(1e-9, math.Hypot(p.Tangent.X, p.Tangent.Y))
		}
	}
	return p
}

// LaneAdvance converts travelled lane arc length back to the shared road station.
func (w *Way) LaneAdvance(s, lane, distance float64) float64 {
	if len(w.Spatial.Samples) < 2 {
		return s + distance
	}

	i := sort.Search(len(w.Spatial.Samples), func(i int) bool { return w.Spatial.Samples[i].S > s })
	if i < 1 {
		i = 1
	}
	for ; i < len(w.Spatial.Samples); i++ {
		a, b := w.Spatial.Samples[i-1], w.Spatial.Samples[i]
		ref := b.S - a.S
		arc := w.LanePoint(b.S, lane).Sub(w.LanePoint(a.S, lane)).Length()
		ratio := arc / math.Max(ref, 1e-9)
		available := (b.S - s) * ratio
		if distance <= available {
			return s + distance/math.Max(ratio, 1e-9)
		}
		distance -= available
		s = b.S
	}
	return s + distance
}
func compileWaySpatial(w *Way, curves []Curve3D) error {
	w.connectorCache = map[connectorKey]Path3D{}
	w.Native3D = len(curves) > 0
	if !w.Native3D {
		for i := 1; i < len(w.Points); i++ {
			curves = append(curves, Curve3D{Controls: []Vec3{w.Points[i-1], w.Points[i]}})
		}
	}
	// Legacy polylines intentionally have corners. Native alignments are validated as one path.
	var path Path3D
	if w.Native3D {
		var err error
		path, err = CompilePath3D(curves, 2)
		if err != nil {
			return err
		}
	} else {
		for _, c := range curves {
			p, err := CompilePath3D([]Curve3D{c}, 100000)
			if err != nil {
				return err
			}
			for i, v := range p.Samples {
				if len(path.Samples) > 0 && i == 0 {
					continue
				}
				v.S += path.Length
				path.Samples = append(path.Samples, v)
			}
			path.Length += p.Length
		}
	}
	w.Spatial = path
	w.Length = path.Length
	if err := w.compileCrossSections(); err != nil {
		return err
	}
	w.compileSurface()
	path = w.Spatial
	w.Points = nil
	w.cumulative = nil
	for _, p := range path.Samples {
		w.Points = append(w.Points, p.Position)
		w.cumulative = append(w.cumulative, p.S)
	}
	w.laneCumulative = make([][]float64, w.Lanes)
	for lane := 0; lane < w.Lanes; lane++ {
		ls := make([]float64, len(path.Samples))

		for i := 1; i < len(ls); i++ {
			a, b := path.Samples[i-1], path.Samples[i]
			ls[i] = ls[i-1] + w.LanePoint(b.S, float64(lane)).Sub(w.LanePoint(a.S, float64(lane))).Length()
		}
		w.laneCumulative[lane] = ls
	}
	return nil
}

func (w *Way) LaneDistance(a, b, lane float64) float64 {
	if len(w.laneCumulative) == 0 {
		return b - a
	}
	lane = math.Max(0, math.Min(float64(w.Lanes-1), lane))
	lo := int(math.Floor(lane))
	hi := min(w.Lanes-1, lo+1)
	f := lane - float64(lo)
	arc := func(s float64) float64 {
		s = math.Max(0, math.Min(w.Length, s))
		i := sort.Search(len(w.cumulative), func(i int) bool { return w.cumulative[i] >= s })
		if i == 0 {
			return 0
		}
		t := (s - w.cumulative[i-1]) / math.Max(1e-9, w.cumulative[i]-w.cumulative[i-1])
		at := func(l int) float64 { v := w.laneCumulative[l]; return v[i-1] + t*(v[i]-v[i-1]) }
		return at(lo)*(1-f) + at(hi)*f
	}
	return arc(b) - arc(a)
}
