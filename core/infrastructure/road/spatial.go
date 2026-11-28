package model

import (
	"fmt"
	"math"
	"sort"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

func QuinticHermite(a, b, ta, tb maths.Vec3, handle float64) geometry.Curve {
	da, db := ta.Unit().Mul(handle), tb.Unit().Mul(handle)
	return geometry.Curve{Controls: []maths.Vec3{a, a.Add(da), a.Add(da.Mul(2)), b.Sub(db.Mul(2)), b.Sub(db), b}}
}
func CompilePath3D(curves []geometry.Curve, spacing float64) (geometry.Path3D, error) {
	out := geometry.Path3D{}
	var lateral maths.Vec3
	for curveIndex, c := range curves {
		length := 0.
		for i, p := range c.Controls {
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
				lateral = maths.Vec3{-t.Y, t.X, 0}.Unit()
			} else {
				lateral = lateral.Sub(t.Mul(lateral.Dot(t))).Unit()
			}
			bank := c.BankStart + (c.BankEnd-c.BankStart)*float64(i)/float64(count)
			up := t.Cross(lateral).Unit()
			side := lateral.Mul(math.Cos(bank)).Add(up.Mul(math.Sin(bank)))
			out.Samples = append(out.Samples, geometry.Pose3D{CurveIndex: curveIndex, Parameter: float64(i) / float64(count), S: out.Length, Position: p, Tangent: t, Lateral: side, Normal: t.Cross(side).Unit(), Grade: t.Z / math.Max(1e-9, math.Hypot(t.X, t.Y)), Curvature: d.Cross(dd).Length() / math.Pow(d.Length(), 3)})
		}
	}
	return out, nil
}
func (w *Way) Sample3D(s, lane float64) geometry.Pose3D {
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
func compileWaySpatial(w *Way, curves []geometry.Curve) error {
	w.connectorCache = map[connectorKey]geometry.Path3D{}
	path, err := CompilePath3D(curves, 2)
	if err != nil {
		return err
	}

	w.Spatial = path
	w.Length = path.Length
	if err = w.compileCrossSections(); err != nil {
		return err
	}

	w.compileSurface()
	path = w.Spatial
	w.cumulative = nil
	for _, p := range path.Samples {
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
