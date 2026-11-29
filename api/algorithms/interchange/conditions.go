package interchange

import (
	"fmt"
	"math"
	contract "traffic/core/infrastructure/road/interchange"
)

// NormalizeDesign is the external boundary for native layout requests.
func NormalizeDesign(in *contract.Input) error {
	c := in.Conditions
	if c == nil {
		return fmt.Errorf("interchange conditions are required; geometric parameters are solver outputs")
	}
	for _, v := range []float64{c.ApproachReach, c.CarriagewayOffset, c.LaneWidth, c.SpeedLimit} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return fmt.Errorf("invalid interchange design conditions")
		}
	}
	if c.MainlineLanes < 1 || c.MainlineLanes > 16 {
		return fmt.Errorf("invalid mainline lane count")
	}
	if in.Type == "trumpet" && (c.BranchReach <= 0 || math.IsNaN(c.BranchReach) || math.IsInf(c.BranchReach, 0)) {
		return fmt.Errorf("branch boundary is required")
	}
	if in.Type == "cloverleaf" && (c.CollectorLanes < 1 || c.CollectorLanes > 16) {
		return fmt.Errorf("collector lane count is required")
	}
	if math.IsNaN(c.Rotation) || math.IsInf(c.Rotation, 0) {
		return fmt.Errorf("invalid boundary orientation")
	}
	if in.Constraints.MaxGrade == 0 {
		in.Constraints.MaxGrade = .1
	}
	if in.Constraints.MinRadius == 0 {
		in.Constraints.MinRadius = 50
	}
	if in.Constraints.MinClearance == 0 {
		in.Constraints.MinClearance = 3.8
	}
	if in.Constraints.DeckThickness == 0 {
		in.Constraints.DeckThickness = .8
	}
	for _, v := range []float64{in.Constraints.MaxGrade, in.Constraints.MinRadius, in.Constraints.MinClearance, in.Constraints.DeckThickness} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return fmt.Errorf("invalid interchange constraints")
		}
	}
	return nil
}
