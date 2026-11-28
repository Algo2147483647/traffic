package signals

import "math"

type ActivePhase struct {
	Index     int
	Phase     TrafficPhaseConfig
	Stage     string
	Remaining float64
}

func (control TrafficControl) Active(simulationTime float64) ActivePhase {
	if len(control.Phases) == 0 || control.CycleSeconds <= 0 {
		return ActivePhase{Index: -1}
	}
	position := math.Mod(simulationTime+control.OffsetSeconds, control.CycleSeconds)
	if position < 0 {
		position += control.CycleSeconds
	}
	elapsed := 0.0
	for index, phase := range control.Phases {
		greenEnd := elapsed + phase.DurationSeconds
		if position < greenEnd {
			return ActivePhase{Index: index, Phase: phase, Stage: "green", Remaining: greenEnd - position}
		}
		amberEnd := greenEnd + phase.AmberSeconds
		if position < amberEnd {
			return ActivePhase{Index: index, Phase: phase, Stage: "amber", Remaining: amberEnd - position}
		}
		redEnd := amberEnd + phase.AllRedSeconds
		if position < redEnd {
			return ActivePhase{Index: index, Phase: phase, Stage: "all_red", Remaining: redEnd - position}
		}
		elapsed = redEnd
	}
	last := control.Phases[len(control.Phases)-1]
	return ActivePhase{Index: len(control.Phases) - 1, Phase: last, Stage: "all_red", Remaining: last.AllRedSeconds}
}

func (control TrafficControl) Allows(incomingWayID string, simulationTime float64) bool {
	active := control.Active(simulationTime)
	if active.Index < 0 {
		return true
	}
	if active.Stage != "green" {
		return false
	}
	for _, wayID := range active.Phase.AllowedIncoming {
		if wayID == incomingWayID {
			return true
		}
	}
	return false
}

func (control TrafficControl) AllowsMovement(fromWayID, toWayID string, lane int, simulationTime float64) bool {
	active := control.Active(simulationTime)
	if active.Index < 0 {
		return true
	}
	if active.Stage != "green" {
		return false
	}
	for _, movement := range active.Phase.AllowedMovements {
		if movement.FromWayID == fromWayID && movement.ToWayID == toWayID && len(movement.TargetLanes(lane)) > 0 {
			return true
		}
	}
	return false
}
