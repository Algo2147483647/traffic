package model

import (
	"fmt"
	"math"
)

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
		return Path3D{Samples: []Pose3D{p, q}}
	}
	h := math.Min(p.Position.Sub(q.Position).Length()/5, math.Max(a.EndTrim, b.StartTrim)*.4)
	if h < 1e-6 {
		h = p.Position.Sub(q.Position).Length() / 5
	}
	curve := QuinticHermite(p.Position, q.Position, p.Tangent, q.Tangent, h)
	path, err := CompilePath3D([]Curve3D{curve}, 1)
	if err != nil {
		panic(err)
	} // All graph coordinates and nonzero tangents are validated before compilation.
	if r := a.exitRegion; r != nil && len(r.Triangles) > 0 {
		covered := func(candidate Path3D) bool {
			for _, s := range candidate.Samples {
				if _, ok := r.HeightAt(s.Position); !ok {
					return false
				}
			}
			return true
		}
		if !covered(path) {
			for _, scale := range []float64{1.5, 2, 2.5, 3, .75, .5, .25} {
				candidate, e := CompilePath3D([]Curve3D{QuinticHermite(p.Position, q.Position, p.Tangent, q.Tangent, h*scale)}, 1)
				if e == nil && covered(candidate) {
					path = candidate
					break
				}
			}
		}
		if !covered(path) {
			// Skewed, unequal-width mouths need independent approach/departure
			// handle lengths; a symmetric connector can cut the inner curb.
		search:
			for _, u := range []float64{.125, .25, .5, .75, 1, 1.5, 2, 2.5, 3} {
				for _, v := range []float64{.125, .25, .5, .75, 1, 1.5, 2, 2.5, 3} {
					da, db := p.Tangent.Mul(h*u), q.Tangent.Mul(h*v)
					c := Curve3D{Controls: []Vec3{p.Position, p.Position.Add(da), p.Position.Add(da.Mul(2)), q.Position.Sub(db.Mul(2)), q.Position.Sub(db), q.Position}}
					candidate, e := CompilePath3D([]Curve3D{c}, 1)
					if e == nil && covered(candidate) {
						path = candidate
						break search
					}
				}
			}
		}
		// Routes use the height of the physical mesh, never an independent deck.
		for i := range path.Samples {
			if z, ok := r.HeightAt(path.Samples[i].Position); ok {
				path.Samples[i].Position.Z = z
			}
		}
		path.Length = 0
		for i := range path.Samples {
			s := &path.Samples[i]
			if i > 0 {
				path.Length += s.Position.Sub(path.Samples[i-1].Position).Length()
			}
			s.S = path.Length
			if i > 0 && i+1 < len(path.Samples) {
				s.Tangent = path.Samples[i+1].Position.Sub(path.Samples[i-1].Position).Unit()
			}
			s.Lateral = s.Lateral.Sub(s.Tangent.Mul(s.Lateral.Dot(s.Tangent))).Unit()
			s.Normal = s.Tangent.Cross(s.Lateral).Unit()
			s.Grade = s.Tangent.Z / math.Max(1e-9, math.Hypot(s.Tangent.X, s.Tangent.Y))
		}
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
