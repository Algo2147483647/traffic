package road

import (
	"fmt"
	"math"
	domain "traffic/core/infrastructure/road"
	. "traffic/core/infrastructure/road/signals"
)

func containsLane(a []int, v int) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}
func validateLaneConnections(movement TrafficMovementConfig) error {
	if len(movement.LaneConnections) == 0 {
		return fmt.Errorf("has no lane connections")
	}
	fromSeen, toSeen := make(map[int]bool), make(map[int]bool)
	pairs := make(map[[2]int]bool, len(movement.LaneConnections))
	for _, connection := range movement.LaneConnections {
		if !containsLane(movement.FromLanes, connection.FromLane) {
			return fmt.Errorf("connection source lane %d is not declared in from_lanes", connection.FromLane)
		}
		if !containsLane(movement.ToLanes, connection.ToLane) {
			return fmt.Errorf("connection target lane %d is not declared in to_lanes", connection.ToLane)
		}
		pair := [2]int{connection.FromLane, connection.ToLane}
		if pairs[pair] {
			return fmt.Errorf("connection %d -> %d is duplicated", connection.FromLane, connection.ToLane)
		}
		pairs[pair], fromSeen[connection.FromLane], toSeen[connection.ToLane] = true, true, true
	}
	for first, a := range movement.LaneConnections {
		for _, b := range movement.LaneConnections[first+1:] {
			if (a.FromLane-b.FromLane)*(a.ToLane-b.ToLane) < 0 {
				return fmt.Errorf("connections %d -> %d and %d -> %d cross", a.FromLane, a.ToLane, b.FromLane, b.ToLane)
			}
		}
	}
	for _, lane := range movement.FromLanes {
		if !fromSeen[lane] {
			return fmt.Errorf("source lane %d has no connection", lane)
		}
	}
	for _, lane := range movement.ToLanes {
		if !toSeen[lane] {
			return fmt.Errorf("target lane %d has no connection", lane)
		}
	}
	return nil
}
func validateLaneIndices(indices []int, lanes int) error {
	seen := make(map[int]bool, len(indices))
	for _, lane := range indices {
		if lane < 0 || lane >= lanes {
			return fmt.Errorf("lane %d outside [0,%d)", lane, lanes)
		}
		if seen[lane] {
			return fmt.Errorf("lane %d is duplicated", lane)
		}
		seen[lane] = true
	}
	return nil
}
func ValidateCompatiblePhase(intersectionID string, phase TrafficPhaseConfig, incoming, outgoing map[string]*Way, radius float64) error {
	for first := 0; first < len(phase.AllowedMovements); first++ {
		for second := first + 1; second < len(phase.AllowedMovements); second++ {
			a, b := phase.AllowedMovements[first], phase.AllowedMovements[second]
			if MovementsConflict(a, b, incoming, outgoing, radius) {
				return fmt.Errorf("intersection %q phase %q contains geometrically conflicting movements %s L%v -> %s L%v and %s L%v -> %s L%v",
					intersectionID, phase.ID, a.FromWayID, a.FromLanes, a.ToWayID, a.ToLanes,
					b.FromWayID, b.FromLanes, b.ToWayID, b.ToLanes)
			}
		}
	}
	return nil
}
func signalMaps(g *domain.Graph, id string) (map[string]*Way, map[string]*Way, []*Way) {
	in, out := domain.SignalViews(g.Incoming[id], g.Outgoing[id])
	a, b := map[string]*Way{}, map[string]*Way{}
	for _, w := range in {
		a[w.ID] = w
	}
	for _, w := range out {
		b[w.ID] = w
	}
	return a, b, out
}
func prepareTraffic(g *domain.Graph, c *domain.CityConfig) error {
	for i := range c.Intersections {
		node := &c.Intersections[i]
		input := &node.Traffic
		if input.Mode != "" && input.Mode != "flow" {
			return fmt.Errorf("unknown traffic mode %s", input.Mode)
		}
		in, out, exits := signalMaps(g, node.ID)
		complete := func(m *TrafficMovementConfig) error {
			a, b := in[m.FromWayID], out[m.ToWayID]
			if a == nil || b == nil {
				return fmt.Errorf("movement %s/%s outside junction %s", m.FromWayID, m.ToWayID, node.ID)
			}
			turn := ClassifyMovement(a, b, c.MovementRules)
			if m.Turn != "" && m.Turn != turn {
				return fmt.Errorf("movement turn disagrees with road geometry")
			}
			m.Turn = turn
			*m = CompleteMovement(*m, a, b, c.DrivingSide)
			return acceptMovement(*m, a, b)
		}
		if !input.GeneratedConnections {
			for j := range input.Connections {
				if e := complete(&input.Connections[j]); e != nil {
					return e
				}
			}
		}
		for j := range input.Phases {
			phase := &input.Phases[j]
			if len(phase.AllowedMovements) == 0 {
				for _, id := range phase.AllowedIncoming {
					w := in[id]
					if w == nil {
						return fmt.Errorf("unknown incoming road %s", id)
					}
					phase.AllowedMovements = append(phase.AllowedMovements, MakeApproachMovements(w, exits, c.MovementRules, c.DrivingSide)...)
				}
			}
			for k := range phase.AllowedMovements {
				if e := complete(&phase.AllowedMovements[k]); e != nil {
					return e
				}
			}
			if e := acceptPhase(*phase, in, out, c.Simulation.Intersection); e != nil {
				return e
			}
		}
	}
	return nil
}
func acceptMovement(m TrafficMovementConfig, a, b *Way) error {
	if e := validateLaneIndices(m.FromLanes, a.Lanes); e != nil {
		return e
	}
	if e := validateLaneIndices(m.ToLanes, b.Lanes); e != nil {
		return e
	}
	if e := validateLaneConnections(m); e != nil {
		return e
	}
	for _, l := range m.LaneConnections {
		if !a.LaneOpen(a.Length-a.EndTrim, l.FromLane) || !b.LaneOpen(b.StartTrim, l.ToLane) {
			return fmt.Errorf("movement %s/%s uses closed mouth lane %d/%d", a.ID, b.ID, l.FromLane, l.ToLane)
		}
	}
	return nil
}
func acceptPhase(p TrafficPhaseConfig, in, out map[string]*Way, radius float64) error {
	for _, v := range []float64{p.DurationSeconds, p.MinGreenSeconds, p.MaxGreenSeconds, p.AmberSeconds, p.AllRedSeconds} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("invalid phase timing")
		}
	}
	if p.DurationSeconds <= 0 || p.MinGreenSeconds > p.DurationSeconds || p.MaxGreenSeconds < p.DurationSeconds {
		return fmt.Errorf("invalid green duration")
	}
	for _, m := range p.AllowedMovements {
		a, b := in[m.FromWayID], out[m.ToWayID]
		if a == nil || b == nil {
			return fmt.Errorf("phase references unrelated road")
		}
		if e := acceptMovement(m, a, b); e != nil {
			return e
		}
	}
	return ValidateCompatiblePhase("", p, in, out, radius)
}
func acceptTraffic(g *domain.Graph) error {
	for id, n := range g.Intersections {
		in, out, _ := signalMaps(g, id)
		ids := map[string]bool{}
		covered := map[string]map[int]bool{}
		for _, p := range n.TrafficControl.Phases {
			if p.ID == "" || ids[p.ID] {
				return fmt.Errorf("empty or duplicate phase %s", p.ID)
			}
			ids[p.ID] = true
			if n.TrafficControl.Mode == "flow" {
				for _, m := range p.AllowedMovements {
					a, b := in[m.FromWayID], out[m.ToWayID]
					if a == nil || b == nil {
						return fmt.Errorf("invalid flow reference")
					}
					if e := acceptMovement(m, a, b); e != nil {
						return e
					}
				}
			} else if e := acceptPhase(p, in, out, g.Simulation.Intersection); e != nil {
				return e
			}
			for _, m := range p.AllowedMovements {
				if covered[m.FromWayID] == nil {
					covered[m.FromWayID] = map[int]bool{}
				}
				for _, l := range m.FromLanes {
					covered[m.FromWayID][l] = true
				}
			}
		}
		for _, w := range in {
			if len(out) > 0 && len(covered[w.ID]) == 0 {
				return fmt.Errorf("traffic plan blocks incoming road %s", w.ID)
			}
			if n.TrafficControl.Mode == "flow" {
				for _, l := range OpenLanes(w, w.Length-w.EndTrim) {
					if !covered[w.ID][l] {
						return fmt.Errorf("flow leaves lane %s/%d disconnected", w.ID, l)
					}
				}
			}
		}
	}
	return nil
}
