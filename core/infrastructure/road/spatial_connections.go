package model

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/geometry"
)

// ConnectorLimits are independent of through-road design speed/radius limits.
type ConnectorLimits struct {
	MaxGrade  float64 `json:"max_grade,omitempty"`
	MinRadius float64 `json:"min_radius_m,omitempty"`
	Spacing   float64 `json:"sample_spacing_m"`
}

type connectorKey struct {
	to                            string
	exit, entry, fromLane, toLane float64
}

func ConnectorPath3D(a, b *Way, fromLane, toLane, entry float64) geometry.Path3D {
	key := connectorKey{b.ID, a.EndTrim, entry, fromLane, toLane}
	if p, ok := a.connectorCache[key]; ok {
		return p
	}
	p, q := a.Sample3D(a.Length-a.EndTrim, fromLane), b.Sample3D(entry, toLane)
	if p.Position.Sub(q.Position).Length() < 1e-6 {
		if p.Tangent.Dot(q.Tangent) < 1-1e-8 {
			panic("coincident connector endpoints have incompatible tangents")
		}
		return geometry.Path3D{Samples: []geometry.Pose3D{p, q}}
	}
	jet := func(w *Way, s, lane float64) geometry.Jet {
		pose := w.Sample3D(s, lane)
		lo, hi := math.Max(0, s-.05), math.Min(w.Length, s+.05)
		left, right := w.Sample3D(lo, lane), w.Sample3D(hi, lane)
		distance := right.Position.Sub(left.Position).Length()
		curvature := right.Tangent.Sub(left.Tangent).Mul(1 / distance)
		curvature = curvature.Sub(pose.Tangent.Mul(curvature.Dot(pose.Tangent)))
		return geometry.Jet{Position: pose.Position, Tangent: pose.Tangent, Curvature: curvature}
	}
	limits := a.connectorLimits
	constraints := geometry.Constraints{Spacing: limits.Spacing, MaxGrade: limits.MaxGrade, MinRadius: limits.MinRadius}
	if r := a.exitRegion; r != nil && r.Surface != nil {
		constraints.Surface = r.Surface
		constraints.Contains = r.Contains
	}
	curves, err := geometry.Connect(jet(a, a.Length-a.EndTrim, fromLane), jet(b, entry, toLane), constraints)
	if err != nil {
		panic(fmt.Errorf("connector %s/%g -> %s/%g: %w", a.ID, fromLane, b.ID, toLane, err))
	}

	path, err := CompilePath3D(curves, limits.Spacing)
	path.Curves = curves
	for _, pose := range path.Samples {
		if constraints.Contains != nil && !constraints.Contains(pose.Position) {
			panic(fmt.Errorf("connector %s -> %s leaves surface domain", a.ID, b.ID))
		}
		if limits.MinRadius > 0 && pose.Curvature > 1/limits.MinRadius+1e-9 {
			panic("connector radius constraint exceeded")
		}
		if limits.MaxGrade > 0 && math.Abs(pose.Tangent.Z)/math.Hypot(pose.Tangent.X, pose.Tangent.Y) > limits.MaxGrade+1e-9 {
			panic("connector grade constraint exceeded")
		}
	}

	if err != nil {
		panic(err)
	}
	if !a.geometrySealed && a.connectorCache != nil {
		a.connectorCache[key] = path
	}
	return path
}

func (w *Way) SealGeometry() { w.geometrySealed = true }
func (w *Way) SetAlignment(curves []geometry.Curve, limits ConnectorLimits) error {
	w.connectorLimits = limits
	return compileWaySpatial(w, curves)
}
