package model

import (
	"fmt"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
)

func buildJunctionPaths(g *Graph, n *junction.Intersection, movements []signals.TrafficMovementConfig) error {
	seen := map[[2]string]map[signals.LaneConnectionConfig]bool{}
	for _, m := range movements {
		a, b := g.Ways[m.FromWayID], g.Ways[m.ToWayID]
		key := [2]string{a.ID, b.ID}
		if seen[key] == nil {
			seen[key] = map[signals.LaneConnectionConfig]bool{}
		}
		for _, lane := range m.LaneConnections {
			if seen[key][lane] {
				continue
			}
			seen[key][lane] = true
			path, err := BuildConnectorPath3D(a, b, float64(lane.FromLane), float64(lane.ToLane), b.StartTrim)
			if err != nil {
				return fmt.Errorf("junction %s: %s/%d to %s/%d: %w", n.ID, a.ID, lane.FromLane, b.ID, lane.ToLane, err)
			}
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
	return nil
}
