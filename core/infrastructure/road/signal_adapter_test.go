package model

import (
	"fmt"
	"traffic/core/infrastructure/road/signals"
)

func makeApproachMovements(from *Way, out []*Way, rules MovementRulesConfig, side string) []TrafficMovementConfig {
	a, b := signalViews([]*Way{from}, out)
	return signals.MakeApproachMovements(a[0], b, rules, side)
}
func movementsConflict(a, b TrafficMovementConfig, in, out map[string]*Way, radius float64) bool {
	var ai, bi []*Way
	for _, w := range in {
		ai = append(ai, w)
	}
	for _, w := range out {
		bi = append(bi, w)
	}
	x, y := signalViews(ai, bi)
	xx, yy := map[string]*signals.Way{}, map[string]*signals.Way{}
	for _, w := range x {
		xx[w.ID] = w
	}
	for _, w := range y {
		yy[w.ID] = w
	}
	return signals.MovementsConflict(a, b, xx, yy, radius)
}

var lanesForTurn = signals.LanesForTurn
var connectLaneSets = signals.ConnectLaneSets
var allLanes = signals.AllLanes

func classifyMovement(a, b *Way, r MovementRulesConfig) string {
	x, y := signalViews([]*Way{a}, []*Way{b})
	return signals.ClassifyMovement(x[0], y[0], r)
}
func validateCompatiblePhase(id string, p TrafficPhaseConfig, in, out map[string]*Way, radius float64) error {
	var a, b []*Way
	for _, w := range in {
		a = append(a, w)
	}
	for _, w := range out {
		b = append(b, w)
	}
	x, y := signalViews(a, b)
	xx, yy := map[string]*signals.Way{}, map[string]*signals.Way{}
	for _, w := range x {
		xx[w.ID] = w
	}
	for _, w := range y {
		yy[w.ID] = w
	}
	for i, a := range p.AllowedMovements {
		for _, b := range p.AllowedMovements[i+1:] {
			if signals.MovementsConflict(a, b, xx, yy, radius) {
				return fmt.Errorf("conflicting phase")
			}
		}
	}
	return nil
}

var spatialPathsConflict = signals.SpatialPathsConflict
