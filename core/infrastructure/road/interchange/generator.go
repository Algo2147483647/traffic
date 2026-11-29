package interchange

import (
	"context"
	"fmt"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/clone"
	"traffic/core/utils/maths"
)

// Generator is language-independent capability injection. Implementations own
// topology and geometry; callers own city assembly and runtime state.
type Generator func(context.Context, Input) (Result, error)
type SpatialPort struct {
	PositionOnly bool       `json:"position_only,omitempty"`
	ID           string     `json:"id"`
	Position     maths.Vec3 `json:"position"`
	Forward      maths.Vec3 `json:"forward"`
	Up           maths.Vec3 `json:"up"`
	Lanes        int        `json:"lanes"`
	LaneWidth    float64    `json:"lane_width" legacy:"lane_width_m,1"`
}

// TerminalMouths are the directed inner endpoints of the two cross-street carriageways.
type TerminalMouths struct {
	Entrance SpatialPort `json:"entrance"`
	Exit     SpatialPort `json:"exit"`
}
type Input struct {
	Terminals    map[string]TerminalMouths `json:"terminals,omitempty"`
	Assess       func(Result) error        `json:"-"`
	Ports        []SpatialPort             `json:"ports,omitempty"`
	Constraints  road.SpatialConstraints   `json:"constraints"`
	ID           string                    `json:"id"`
	Type         string                    `json:"type"`
	Center       maths.Vec3                `json:"center"`
	Direction    maths.Vec3                `json:"direction"`
	BoundaryWays []road.WayConfig          `json:"boundary_ways,omitempty"`
	Conditions   *DesignConditions         `json:"conditions"`
}

// DesignConditions describe external boundaries and service requirements, not control points.
type DesignConditions struct {
	RightTurnMainlineStation float64 `json:"right_turn_mainline_station,omitempty" legacy:"right_turn_mainline_station_m,1"`
	RightTurnBranchStation   float64 `json:"right_turn_branch_station,omitempty" legacy:"right_turn_branch_station_m,1"`
	ApproachReach            float64 `json:"approach_reach" legacy:"approach_reach_m,1"`
	BranchReach              float64 `json:"branch_reach,omitempty" legacy:"branch_reach_m,1"`
	CarriagewayOffset        float64 `json:"carriageway_offset" legacy:"carriageway_offset_m,1"`
	LaneWidth                float64 `json:"lane_width" legacy:"lane_width_m,1"`
	SpeedLimit               float64 `json:"speed_limit" legacy:"speed_limit_kmh,3.6"`
	Rotation                 float64 `json:"rotation_radians,omitempty"`
	MainlineLanes            int     `json:"mainline_lanes"`
	CollectorLanes           int     `json:"collector_lanes,omitempty"`
}

type Result struct {
	SolvedLayout    map[string]float64           `json:"solved_layout,omitempty"`
	Layout          *road.LayoutMetrics          `json:"layout,omitempty"`
	GeometryVersion string                       `json:"geometry_version,omitempty"`
	Nodes           junction.IntersectionConfigs `json:"nodes"`
	Ways            []road.WayConfig             `json:"ways"`
	Interchange     road.Interchange             `json:"interchange"`
}

// Generate detaches input and rejects malformed local graphs before assembly.
func Generate(ctx context.Context, capability Generator, in Input) (Result, error) {
	if capability == nil {
		return Result{}, fmt.Errorf("missing interchange capability")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	detached := clone.Value(in)
	out, err := capability(ctx, detached)
	if err != nil {
		return Result{}, err
	}
	if err = ctx.Err(); err != nil {
		return Result{}, err
	}
	return out, nil
}
