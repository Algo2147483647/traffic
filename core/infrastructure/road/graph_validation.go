package model

import (
	"fmt"
)

func validateInterchangeRoutes(graph *Graph) error {
	for _, interchange := range graph.Interchanges {
		for _, route := range interchange.Routes {
			if len(route.WayIDs) < 1 {
				return fmt.Errorf("interchange %s has empty route", interchange.ID)
			}
			for i, id := range route.WayIDs {
				way := graph.Ways[id]
				if way == nil {
					return fmt.Errorf("interchange route references missing road %s", id)
				}
				if i > 0 {
					before := graph.Ways[route.WayIDs[i-1]]
					if before.To != way.From {
						return fmt.Errorf("disconnected interchange route %s", id)
					}
				}
			}
		}
	}

	return nil
}
func validateMovementLaneAccess(graph *Graph) error {
	for _, n := range graph.Intersections {
		for _, phase := range n.TrafficControl.Phases {
			for _, m := range phase.AllowedMovements {
				a, b := graph.Ways[m.FromWayID], graph.Ways[m.ToWayID]
				for _, lane := range m.LaneConnections {
					if !a.LaneOpen(a.Length-a.EndTrim, lane.FromLane) || !b.LaneOpen(b.StartTrim, lane.ToLane) {
						return fmt.Errorf("movement %s/%s uses a closed taper lane; update lane_connections", a.ID, b.ID)
					}
				}
			}
		}
	}

	return nil
}
func auditGraphGeometry(graph *Graph, constraints SpatialConstraints) error {
	audit, e := AuditSpatial(graph, constraints.MinClearance, constraints.DeckThickness)
	if e != nil {
		return e
	}
	graph.SpatialAudit = audit
	if constraints.MaxGrade > 0 && audit.MaxGrade > constraints.MaxGrade {
		return fmt.Errorf("network grade %.4f exceeds %.4f", audit.MaxGrade, constraints.MaxGrade)
	}
	if constraints.MinRadius > 0 && audit.MinRadius > 0 && audit.MinRadius < constraints.MinRadius {
		return fmt.Errorf("network radius %.2fm below %.2fm", audit.MinRadius, constraints.MinRadius)
	}
	if e := AuditRegionClearance(graph, constraints.MinClearance, constraints.DeckThickness); e != nil {
		return e
	}

	return nil
}
