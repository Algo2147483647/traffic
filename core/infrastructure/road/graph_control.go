package model

import (
	"sort"
	"traffic/core/infrastructure/road/signals"
)

func compileGraphTraffic(graph *Graph, trafficInputs map[string]TrafficControlConfig) error {
	for _, intersection := range graph.Intersections {
		compileNodeApproaches(graph, intersection)
		input := trafficInputs[intersection.ID]
		if intersection.Kind == "continuation" && len(input.Phases) == 0 {
			input = continuousTrafficInput(graph, intersection)
		}
		control, err := buildTrafficControl(intersection, input, graph.Incoming[intersection.ID], graph.Outgoing[intersection.ID], graph.MovementRules, graph.DrivingSide, graph.Simulation.Intersection)
		if err != nil {
			return err
		}
		intersection.TrafficControl = control
	}

	return nil
}
func compileNodeApproaches(graph *Graph, intersection *Intersection) {
	for _, way := range graph.Incoming[intersection.ID] {
		segment := way.Segments[len(way.Segments)-1]
		intersection.Approaches = append(intersection.Approaches, Approach{
			WayID: way.ID, Direction: "inbound", Lanes: way.Lanes,
			Transform: segment.Transform, SubSegments: segment.SubSegments,
		})
	}
	for _, way := range graph.Outgoing[intersection.ID] {
		segment := way.Segments[0]
		intersection.Approaches = append(intersection.Approaches, Approach{
			WayID: way.ID, Direction: "outbound", Lanes: way.Lanes,
			Transform: segment.Transform, SubSegments: segment.SubSegments,
		})
	}
	sort.Slice(intersection.Approaches, func(i, j int) bool {
		return intersection.Approaches[i].WayID < intersection.Approaches[j].WayID
	})

}
func continuousTrafficInput(graph *Graph, intersection *Intersection) TrafficControlConfig {
	input := TrafficControlConfig{Mode: "flow"}
	for _, a := range graph.Incoming[intersection.ID] {
		for _, b := range graph.Outgoing[intersection.ID] {
			m := TrafficMovementConfig{FromWayID: a.ID, ToWayID: b.ID, Turn: "through"}
			for i := 0; i < a.Lanes; i++ {
				p := a.Sample3D(a.Length, float64(i))
				for j := 0; j < b.Lanes; j++ {
					q := b.Sample3D(0, float64(j))
					if p.Position.Sub(q.Position).Length() < .05 && p.Tangent.Dot(q.Tangent) > .999 {
						m.LaneConnections = append(m.LaneConnections, LaneConnectionConfig{FromLane: i, ToLane: j})
					}
				}
			}
			if len(m.LaneConnections) > 0 {
				m.FromLanes = signals.ConnectionLaneUnion(m.LaneConnections, true)
				m.ToLanes = signals.ConnectionLaneUnion(m.LaneConnections, false)
				input.Connections = append(input.Connections, m)
			}
		}
	}
	return input
}
