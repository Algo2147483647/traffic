package model

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/geometry"
)

// ConnectorLimits are independent of through-road design speed/radius limits.
type ConnectorLimits struct {
	MaxGrade  float64 `json:"max_grade,omitempty"`
	MinRadius float64 `json:"min_radius,omitempty" legacy:"min_radius_m,1"`
	Spacing   float64 `json:"sample_spacing" legacy:"sample_spacing_m,1"`
}

type connectorKey struct {
	to                            string
	exit, entry, fromLane, toLane float64
}

func ConnectorPath3D(a, b *Way, fromLane, toLane, entry float64) geometry.Path3D {
	path, err := BuildConnectorPath3D(a, b, fromLane, toLane, entry)
	if err != nil {
		panic(err)
	}
	return path
}

func BuildConnectorPath3D(a, b *Way, fromLane, toLane, entry float64) (geometry.Path3D, error) {
	key := connectorKey{b.ID, a.EndTrim, entry, fromLane, toLane}
	if p, ok := a.connectorCache[key]; ok {
		return p, nil
	}
	p, q := a.Sample3D(a.Length-a.EndTrim, fromLane), b.Sample3D(entry, toLane)
	if p.Position.Sub(q.Position).Length() < 1e-6 {
		if p.Tangent.Dot(q.Tangent) < 1-1e-8 {
			return geometry.Path3D{}, fmt.Errorf("coincident connector endpoints have incompatible tangents")
		}
		return geometry.Path3D{Samples: []geometry.Pose3D{p, q}}, nil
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
		return geometry.Path3D{}, err
	}

	path, err := CompilePath3D(curves, limits.Spacing)
	if err != nil {
		return geometry.Path3D{}, err
	}
	path.Curves = curves
	for _, pose := range path.Samples {
		if constraints.Contains != nil && !constraints.Contains(pose.Position) {
			return geometry.Path3D{}, fmt.Errorf("connector leaves surface domain")
		}
		if limits.MinRadius > 0 && pose.Curvature > 1/limits.MinRadius+1e-9 {
			return geometry.Path3D{}, fmt.Errorf("connector radius constraint exceeded")
		}
		if limits.MaxGrade > 0 && math.Abs(pose.Tangent.Z)/math.Hypot(pose.Tangent.X, pose.Tangent.Y) > limits.MaxGrade+1e-9 {
			return geometry.Path3D{}, fmt.Errorf("connector grade constraint exceeded")
		}
	}

	if !a.geometrySealed && a.connectorCache != nil {
		a.connectorCache[key] = path
	}
	return path, nil
}

func (w *Way) SealGeometry() { w.geometrySealed = true }
func (w *Way) SetAlignment(curves []geometry.Curve, limits ConnectorLimits) error {
	w.connectorLimits = limits
	return compileWaySpatial(w, curves)
}
