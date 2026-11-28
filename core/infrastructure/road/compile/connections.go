package compile

import (
	"fmt"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
)

func compileSpatialConnections(g *road.Graph) error {
	for _, n := range g.Intersections {
		seen := map[string]map[signals.LaneConnectionConfig]bool{}
		for _, phase := range n.TrafficControl.Phases {
			for _, m := range phase.AllowedMovements {
				a, b := g.Ways[m.FromWayID], g.Ways[m.ToWayID]
				key := a.ID + "/" + b.ID
				if seen[key] == nil {
					seen[key] = map[signals.LaneConnectionConfig]bool{}
				}
				for _, lane := range m.LaneConnections {
					if seen[key][lane] {
						continue
					}
					seen[key][lane] = true
					path := road.ConnectorPath3D(a, b, float64(lane.FromLane), float64(lane.ToLane), b.StartTrim)
					if n.Region != nil && len(n.Region.Triangles) > 0 {
						for _, s := range path.Samples {
							if _, ok := n.Region.HeightAt(s.Position); !ok {
								return fmt.Errorf("region %s: lane %s/%d -> %s/%d leaves physical surface at %+v (s=%.3f)", n.ID, a.ID, lane.FromLane, b.ID, lane.ToLane, s.Position, s.S)
							}
						}
					}
					n.SpatialConnections = append(n.SpatialConnections, junction.SpatialConnection{FromWay: a.ID, ToWay: b.ID, FromLane: lane.FromLane, ToLane: lane.ToLane, Path: path})
				}
			}
		}
	}
	return nil
}
