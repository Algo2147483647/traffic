package model

import (
	"sort"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
)

func BuildJunctionTraffic(graph *Graph, nodes junction.IntersectionConfigs) error {
	for _, intersection := range graph.Intersections {
		compileNodeApproaches(graph, intersection)
		input := nodes[intersection.ID].Traffic
		if input.GeneratedConnections {
			input.Connections = generateFlowConnections(graph, intersection)
		}
		if intersection.Kind == "continuation" && len(input.Phases) == 0 {
			input = continuousTrafficInput(graph, intersection)
		}
		incoming, outgoing := SignalViews(graph.Incoming[intersection.ID], graph.Outgoing[intersection.ID])
		moves := signals.JunctionMovements(input, incoming, outgoing, graph.MovementRules, graph.DrivingSide)
		if err := buildJunctionPaths(graph, intersection, moves); err != nil {
			return err
		}
		control, err := signals.PlanMovements(input, incoming, outgoing, graph.MovementRules, graph.Simulation.Intersection, moves)
		if err != nil {
			return err
		}
		intersection.TrafficControl = control
	}

	return nil
}
func compileNodeApproaches(graph *Graph, intersection *junction.Intersection) {
	for _, way := range graph.Incoming[intersection.ID] {
		segment := way.Segments[len(way.Segments)-1]
		intersection.Approaches = append(intersection.Approaches, junction.Approach{
			WayID: way.ID, Direction: "inbound", Lanes: way.Lanes,
			Transform: segment.Transform, SubSegments: segment.SubSegments,
		})
	}
	for _, way := range graph.Outgoing[intersection.ID] {
		segment := way.Segments[0]
		intersection.Approaches = append(intersection.Approaches, junction.Approach{
			WayID: way.ID, Direction: "outbound", Lanes: way.Lanes,
			Transform: segment.Transform, SubSegments: segment.SubSegments,
		})
	}
	sort.Slice(intersection.Approaches, func(i, j int) bool {
		return intersection.Approaches[i].WayID < intersection.Approaches[j].WayID
	})

}
func continuousTrafficInput(graph *Graph, intersection *junction.Intersection) signals.TrafficControlConfig {
	input := signals.TrafficControlConfig{Mode: "flow"}
	for _, a := range graph.Incoming[intersection.ID] {
		for _, b := range graph.Outgoing[intersection.ID] {
			m := signals.TrafficMovementConfig{FromWayID: a.ID, ToWayID: b.ID, Turn: "through"}
			for i := 0; i < a.Lanes; i++ {
				if !a.LaneOpen(a.Length-a.EndTrim, i) {
					continue
				}
				p := a.Sample3D(a.Length, float64(i))
				for j := 0; j < b.Lanes; j++ {
					if !b.LaneOpen(b.StartTrim, j) {
						continue
					}
					q := b.Sample3D(0, float64(j))
					if p.Position.Sub(q.Position).Length() < .05 && p.Tangent.Dot(q.Tangent) > .999 {
						m.LaneConnections = append(m.LaneConnections, signals.LaneConnectionConfig{FromLane: i, ToLane: j})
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

func generateFlowConnections(g *Graph, n *junction.Intersection) []signals.TrafficMovementConfig {
	ins, outs := g.Incoming[n.ID], g.Outgoing[n.ID]
	ramp := func(role string) bool {
		switch role {
		case "loop_ramp", "right_ramp", "semi_direct_ramp", "cd_transition", "exit_ramp", "entry_ramp":
			return true
		}
		return false
	}
	movements := []signals.TrafficMovementConfig{}
	for _, a := range ins {
		for _, b := range outs {
			if a.From == b.To {
				continue
			}
			from, to := []int{}, []int{}
			for i := 0; i < a.Lanes; i++ {
				if a.LaneOpen(a.Length-a.EndTrim, i) {
					from = append(from, i)
				}
			}
			for i := 0; i < b.Lanes; i++ {
				if b.LaneOpen(b.StartTrim, i) {
					to = append(to, i)
				}
			}
			if len(from) == 0 || len(to) == 0 {
				continue
			}
			if len(outs) > 1 && ramp(b.Role) {
				from = from[len(from)-1:]
				to = to[len(to)-1:]
			} else if len(ins) > 1 && ramp(a.Role) {
				to = to[len(to)-1:]
			} else if len(outs) > 1 && a.Role == "branch" && b.Role == "branch" {
				from = from[:max(1, len(from)-1)]
				to = to[:1]
			}
			pairs := signals.ConnectLaneSets(from, to)
			movements = append(movements, signals.TrafficMovementConfig{FromWayID: a.ID, ToWayID: b.ID, FromLanes: signals.ConnectionLaneUnion(pairs, true), ToLanes: signals.ConnectionLaneUnion(pairs, false), LaneConnections: pairs})
		}
	}
	return movements
}
