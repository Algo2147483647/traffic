package signals

import (
	"traffic/core/config"
	"traffic/core/utils/maths"
)

type TrafficPhaseConfig struct {
	ID               string                  `json:"id"`
	Name             string                  `json:"name"`
	DurationSeconds  float64                 `json:"duration_seconds"`
	MinGreenSeconds  float64                 `json:"min_green_seconds,omitempty"`
	MaxGreenSeconds  float64                 `json:"max_green_seconds,omitempty"`
	AmberSeconds     float64                 `json:"amber_seconds,omitempty"`
	AllRedSeconds    float64                 `json:"all_red_seconds,omitempty"`
	DemandScore      float64                 `json:"demand_score,omitempty"`
	FlowRatio        float64                 `json:"critical_flow_ratio,omitempty"`
	AllowedIncoming  []string                `json:"allowed_incoming_way_ids,omitempty"`
	AllowedMovements []TrafficMovementConfig `json:"allowed_movements,omitempty"`
}

// LaneConnectionConfig is one traversable lane-centre connector through an
// intersection. Lane indices are zero based from the driver's left to right in
// the direction of travel.
type LaneConnectionConfig struct {
	FromLane int `json:"from_lane"`
	ToLane   int `json:"to_lane"`
}

// TrafficMovementConfig is a protected movement from one directed approach to
// one directed exit. FromLanes and ToLanes are convenient unions used by the
// signal controller; LaneConnections is the authoritative lane-to-lane
// topology used by routing and vehicle turns.
type TrafficMovementConfig struct {
	FromWayID       string                 `json:"from_way_id"`
	ToWayID         string                 `json:"to_way_id"`
	FromLanes       []int                  `json:"from_lanes"`
	ToLanes         []int                  `json:"to_lanes"`
	LaneConnections []LaneConnectionConfig `json:"lane_connections"`
	Turn            string                 `json:"turn"`
	DemandScore     float64                `json:"demand_score,omitempty"`
}

type TrafficControlConfig struct {
	GeneratedConnections bool                    `json:"generated_connections,omitempty"`
	Connections          []TrafficMovementConfig `json:"connections,omitempty"`
	Mode                 string                  `json:"mode,omitempty"`
	OffsetSeconds        float64                 `json:"offset_seconds"`
	Phases               []TrafficPhaseConfig    `json:"phases"`
}

type TrafficControl struct {
	Mode          string               `json:"mode,omitempty"`
	OffsetSeconds float64              `json:"offset_seconds"`
	CycleSeconds  float64              `json:"cycle_seconds"`
	Phases        []TrafficPhaseConfig `json:"phases"`
	Generated     bool                 `json:"generated"`
	PlanningBasis string               `json:"planning_basis"`
	TimingMethod  string               `json:"timing_method"`
	Adaptive      bool                 `json:"adaptive"`
	LostTime      float64              `json:"lost_time_seconds"`
	VolumeRatio   float64              `json:"design_volume_ratio"`
	// MaxRedSeconds bounds phase starvation in generated max-pressure plans.
	// Explicit fixed-time plans leave it at zero because their configured cycle
	// already provides the red-time bound.
	MaxRedSeconds float64 `json:"max_red_seconds"`
}
type Vec3 = maths.Vec3
type MovementRulesConfig = config.MovementRulesConfig

const DrivingSideLeft = "left"

// Approach is a read-only signal-planning view; geometry stays owned by road.
type Way struct {
	ID, From, To, RoadClass                       string
	Lanes                                         int
	Length, StartTrim, EndTrim, Demand, LaneWidth float64
	Sample                                        func(float64, int) (Vec3, Vec3)
	LaneOpen                                      func(float64, int) bool
	PathTo                                        func(string, int, int, float64) []Vec3
}
type Intersection struct{ ID, Kind string }
