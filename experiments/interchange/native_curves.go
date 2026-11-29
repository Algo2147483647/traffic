package interchange

import (
	"fmt"
	"math"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

// spatialBend constructs all XYZ control points together. Endpoint tangents are
// horizontal and endpoint second derivatives vanish, allowing smooth road joins.
func spatialBend(a, b, c, d maths.Vec3, za, zd float64, xy func(maths.Vec3) maths.Vec3) []geometry.Curve {
	a, b, c, d = xy(a), xy(b), xy(c), xy(d)
	p, q := maths.Vec3{X: a.X, Y: a.Y, Z: za}, maths.Vec3{X: d.X, Y: d.Y, Z: zd}
	u, v := maths.Vec3{X: b.X - a.X, Y: b.Y - a.Y}.Mul(.6), maths.Vec3{X: d.X - c.X, Y: d.Y - c.Y}.Mul(.6)
	return []geometry.Curve{{Controls: []maths.Vec3{p, p.Add(u), p.Add(u.Mul(2)), q.Sub(v.Mul(2)), q.Sub(v), q}}}
}

// spatialArc is a piecewise quintic spatial Hermite curve. XYZ derivatives are
// evaluated analytically before discretisation; no sampled XY geometry is lifted.
func spatialArc(center maths.Vec3, r, start, sweep, za, zb float64, xy func(maths.Vec3) maths.Vec3) []geometry.Curve {
	n := int(math.Ceil(math.Abs(sweep) / (math.Pi / 4)))
	out := []geometry.Curve{}
	origin := xy(maths.Vec3{})
	vector := func(v maths.Vec3) maths.Vec3 { return xy(v).Sub(origin) }
	jet := func(t float64) (maths.Vec3, maths.Vec3, maths.Vec3) {
		angle := start + sweep*t
		h := t * t * t * (10 + t*(-15+6*t))
		dh := 30 * t * t * (1 - t) * (1 - t)
		ddh := 60 * t * (1 - t) * (1 - 2*t)
		p := xy(center.Add(maths.Vec3{X: r * math.Cos(angle), Y: r * math.Sin(angle)}))
		v := vector(maths.Vec3{X: -r * math.Sin(angle) * sweep, Y: r * math.Cos(angle) * sweep})
		a := vector(maths.Vec3{X: -r * math.Cos(angle) * sweep * sweep, Y: -r * math.Sin(angle) * sweep * sweep})
		return maths.Vec3{X: p.X, Y: p.Y, Z: za + (zb-za)*h}, maths.Vec3{X: v.X, Y: v.Y, Z: (zb - za) * dh}, maths.Vec3{X: a.X, Y: a.Y, Z: (zb - za) * ddh}
	}
	for i := 0; i < n; i++ {
		dt := 1 / float64(n)
		a, va, aa := jet(float64(i) * dt)
		b, vb, ab := jet(float64(i+1) * dt)
		if i == 0 {
			aa = maths.Vec3{}
		}
		if i == n-1 {
			ab = maths.Vec3{}
		}
		va = va.Mul(dt)
		vb = vb.Mul(dt)
		aa = aa.Mul(dt * dt)
		ab = ab.Mul(dt * dt)
		out = append(out, geometry.Curve{Controls: []maths.Vec3{a, a.Add(va.Mul(.2)), a.Add(va.Mul(.4)).Add(aa.Mul(.05)), b.Sub(vb.Mul(.4)).Add(ab.Mul(.05)), b.Sub(vb.Mul(.2)), b}})
	}
	return out
}
func (b *builder) finishSpatial() error {
	index := map[string]*road.WayConfig{}
	for i := range b.out.Ways {
		w := &b.out.Ways[i]
		index[w.ID] = w
		if len(w.Alignment) == 0 {
			a, c := b.nodes[w.From], b.nodes[w.To]
			p, q := maths.Vec3{X: a.Position.X, Y: a.Position.Y, Z: a.Position.Z}, maths.Vec3{X: c.Position.X, Y: c.Position.Y, Z: c.Position.Z}
			t := maths.Vec3{X: q.X - p.X, Y: q.Y - p.Y}.Unit()
			w.Alignment = []geometry.Curve{road.QuinticHermite(p, q, t, t, p.Sub(q).Length()/5)}
		}
	}
	if b.in.Type != "stack" {
		for _, port := range b.in.Ports {
			if !port.Position.Finite() || !port.Forward.Finite() || !port.Up.Finite() || math.Abs(port.Forward.Length()-1) > 1e-5 || math.Abs(port.Up.Length()-1) > 1e-5 || math.Abs(port.Forward.Dot(port.Up)) > 1e-5 {
				return fmt.Errorf("invalid spatial boundary port %s", port.ID)
			}
			node := b.out.Nodes[port.ID]
			if node == nil {
				return fmt.Errorf("unknown spatial boundary port %s", port.ID)
			}
			node.Position = port.Position
			b.nodes[port.ID] = *node
			for _, w := range index {
				if w.Role == "cross_street" && port.PositionOnly {
					continue
				}
				if w.From == port.ID {
					c := &w.Alignment[0]
					if port.PositionOnly {
						delta := port.Position.Sub(c.Controls[0])
						for i := 0; i < 3; i++ {
							c.Controls[i] = c.Controls[i].Add(delta)
						}
						continue
					}
					_, d, _ := c.Eval(0)
					v := port.Forward.Mul(d.Length() / 5)
					c.Controls[0] = port.Position
					c.Controls[1] = port.Position.Add(v)
					c.Controls[2] = port.Position.Add(v.Mul(2))
				}
				if w.To == port.ID {
					c := &w.Alignment[len(w.Alignment)-1]
					if port.PositionOnly {
						delta := port.Position.Sub(c.Controls[len(c.Controls)-1])
						for i := len(c.Controls) - 3; i < len(c.Controls); i++ {
							c.Controls[i] = c.Controls[i].Add(delta)
						}
						continue
					}
					_, d, _ := c.Eval(1)
					v := port.Forward.Mul(d.Length() / 5)
					n := len(c.Controls)
					c.Controls[n-1] = port.Position
					c.Controls[n-2] = port.Position.Sub(v)
					c.Controls[n-3] = port.Position.Sub(v.Mul(2))
				}
			}
		}
	}
	if b.in.Type != "stack" {
		// Resolve the geometric lane ports from the same movements used for routing.
		// Move endpoint jets, not just the endpoint, to preserve tangent/curvature joins.
		offset := func(lanes []int, count int, width float64) float64 {
			lo, hi := lanes[0], lanes[0]
			for _, v := range lanes {
				lo = min(lo, v)
				hi = max(hi, v)
			}
			return (float64(lo+hi)/2 - float64(count-1)/2) * width
		}
		for _, n := range b.out.Nodes {
			if n.Traffic.Mode != "flow" {
				continue
			}
			for _, m := range n.Traffic.Connections {
				a, c := index[m.FromWayID], index[m.ToWayID]
				if a == nil || c == nil || a.Lanes == c.Lanes || len(m.FromLanes) == 0 || len(m.ToLanes) == 0 {
					continue
				}
				small, atStart := a, false
				if c.Lanes < a.Lanes {
					small, atStart = c, true
				}
				curve := &small.Alignment[len(small.Alignment)-1]
				t := 1.
				if atStart {
					curve = &small.Alignment[0]
					t = 0
				}
				// Exact arcs must not be warped by moving a subset of controls.
				// Lane transitions are represented by the connected road surface.
				if len(curve.Weights) > 0 {
					continue
				}
				_, tangent, _ := curve.Eval(t)
				normal := maths.Vec3{X: -tangent.Y, Y: tangent.X}.Unit()
				shift := offset(m.ToLanes, c.Lanes, c.LaneWidth) - offset(m.FromLanes, a.Lanes, a.LaneWidth)
				if atStart {
					shift = -shift
				}
				delta := normal.Mul(shift)
				begin, end := len(curve.Controls)-3, len(curve.Controls)
				if atStart {
					begin, end = 0, 3
				}
				for i := begin; i < end; i++ {
					curve.Controls[i] = curve.Controls[i].Add(delta)
				}
			}
		}
	}
	grade, radius := b.in.Constraints.MaxGrade, b.in.Constraints.MinRadius
	if grade <= 0 {
		grade = .10
	}
	if radius <= 0 {
		radius = 20
	}
	for index := range b.out.Ways {
		w := &b.out.Ways[index]
		p, e := road.CompilePath3D(w.Alignment, 2)
		if e != nil {
			return fmt.Errorf("%s: %w", w.ID, e)
		}
		for _, s := range p.Samples {
			if math.Abs(s.Grade) > grade {
				return fmt.Errorf("%s grade %.4f exceeds %.4f", w.ID, math.Abs(s.Grade), grade)
			}
			if s.Curvature > 1/radius {
				return fmt.Errorf("%s radius %.2fm below %.2fm", w.ID, 1/s.Curvature, radius)
			}
		}
	}
	for _, port := range b.in.Ports {
		if port.PositionOnly {
			continue
		}
		lateral := maths.Vec3{X: -port.Forward.Y, Y: port.Forward.X}.Unit()
		bank := math.Atan2(-port.Up.Dot(lateral), port.Up.Dot(port.Forward.Cross(lateral)))
		for i := range b.out.Ways {
			w := &b.out.Ways[i]
			if w.From == port.ID {
				w.Alignment[0].BankStart = bank
			}
			if w.To == port.ID {
				w.Alignment[len(w.Alignment)-1].BankEnd = bank
			}
		}
	}
	b.out.GeometryVersion = GeometryVersion
	return nil
}

// circularArc uses rational Bezier segments: circular in the local frame,
// retaining exact conic geometry under the boundary frame's affine mapping.
func circularArc(center maths.Vec3, radius, start, sweep, za, zb float64, transform func(maths.Vec3) maths.Vec3) []geometry.Curve {
	count := int(math.Ceil(math.Abs(sweep) / (math.Pi / 2)))
	curves := make([]geometry.Curve, 0, count)
	for segment := 0; segment < count; segment++ {
		a := start + sweep*float64(segment)/float64(count)
		b := start + sweep*float64(segment+1)/float64(count)
		weight := math.Cos((b - a) / 2)
		points := []maths.Vec3{
			center.Add(v(radius*math.Cos(a), radius*math.Sin(a))),
			center.Add(v(radius*math.Cos((a+b)/2)/weight, radius*math.Sin((a+b)/2)/weight)),
			center.Add(v(radius*math.Cos(b), radius*math.Sin(b))),
		}
		weights := []float64{1, weight, 1}
		// Elevate homogeneous controls to degree five for the shared curve contract.
		for len(points) < 6 {
			degree := len(points)
			next := make([]maths.Vec3, degree+1)
			nextWeights := make([]float64, degree+1)
			next[0], next[degree] = points[0], points[degree-1]
			nextWeights[0], nextWeights[degree] = weights[0], weights[degree-1]
			for i := 1; i < degree; i++ {
				alpha := float64(i) / float64(degree)
				nextWeights[i] = alpha*weights[i-1] + (1-alpha)*weights[i]
				next[i] = points[i-1].Mul(alpha * weights[i-1]).Add(points[i].Mul((1 - alpha) * weights[i])).Mul(1 / nextWeights[i])
			}
			points, weights = next, nextWeights
		}
		for i := range points {
			points[i] = transform(points[i])
			fraction := (float64(segment) + float64(i)/5) / float64(count)
			points[i].Z = za + (zb-za)*fraction
		}
		curves = append(curves, geometry.Curve{Controls: points, Weights: weights, ArcElevation: &geometry.ArcElevation{Start: za, End: zb, From: float64(segment) / float64(count), Span: 1 / float64(count)}})
	}
	return curves
}
