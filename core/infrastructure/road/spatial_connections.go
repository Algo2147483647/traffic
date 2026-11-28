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
type SpatialConnection struct {
	FromWay  string `json:"from_way_id"`
	ToWay    string `json:"to_way_id"`
	FromLane int    `json:"from_lane"`
	ToLane   int    `json:"to_lane"`
	Path     Path3D `json:"path"`
}

type connectorKey struct {
	to                            string
	exit, entry, fromLane, toLane float64
}

func ConnectorPath3D(a, b *Way, fromLane, toLane, entry float64) Path3D {
	key := connectorKey{b.ID, a.EndTrim, entry, fromLane, toLane}
	if p, ok := a.connectorCache[key]; ok {
		return p
	}
	p, q := a.Sample3D(a.Length-a.EndTrim, fromLane), b.Sample3D(entry, toLane)
	if p.Position.Sub(q.Position).Length() < 1e-6 {
		if p.Tangent.Dot(q.Tangent) < 1-1e-8 {
			panic("coincident connector endpoints have incompatible tangents")
		}
		return Path3D{Samples: []Pose3D{p, q}}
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

func compileSpatialConnections(g *Graph) error {
	for _, n := range g.Intersections {
		seen := map[string]map[LaneConnectionConfig]bool{}
		for _, phase := range n.TrafficControl.Phases {
			for _, m := range phase.AllowedMovements {
				a, b := g.Ways[m.FromWayID], g.Ways[m.ToWayID]
				key := a.ID + "/" + b.ID
				if seen[key] == nil {
					seen[key] = map[LaneConnectionConfig]bool{}
				}
				for _, lane := range m.LaneConnections {
					if seen[key][lane] {
						continue
					}
					seen[key][lane] = true
					path := ConnectorPath3D(a, b, float64(lane.FromLane), float64(lane.ToLane), b.StartTrim)
					if n.Region != nil && len(n.Region.Triangles) > 0 {
						for _, s := range path.Samples {
							if _, ok := n.Region.HeightAt(s.Position); !ok {
								return fmt.Errorf("region %s: lane %s/%d -> %s/%d leaves physical surface at %+v (s=%.3f)", n.ID, a.ID, lane.FromLane, b.ID, lane.ToLane, s.Position, s.S)
							}
						}
					}
					n.SpatialConnections = append(n.SpatialConnections, SpatialConnection{FromWay: a.ID, ToWay: b.ID, FromLane: lane.FromLane, ToLane: lane.ToLane, Path: path})
				}
			}
		}
	}
	return nil
}
