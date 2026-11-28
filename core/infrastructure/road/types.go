package model

import (
	"sync"
	"traffic/core/config"
	"traffic/core/infrastructure/communications"
	"traffic/core/infrastructure/metro"
	"traffic/core/utils/maths"
)

// Compatibility names; the mathematical types are owned by utils/maths.
type Matrix3 = maths.Matrix3

type Bounds = config.Bounds

type SimulationConfig = config.SimulationConfig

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
	Connections   []TrafficMovementConfig `json:"connections,omitempty"`
	Mode          string                  `json:"mode,omitempty"`
	OffsetSeconds float64                 `json:"offset_seconds"`
	Phases        []TrafficPhaseConfig    `json:"phases"`
}

type IntersectionConfig struct {
	Layer       int                  `json:"layer,omitempty"`
	Interchange string               `json:"interchange,omitempty"`
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Position    Vec3                 `json:"position"`
	Rotation    float64              `json:"rotation_degrees,omitempty"`
	Traffic     TrafficControlConfig `json:"traffic_control,omitempty"`
}

type WayConfig struct {
	CrossSections []CrossSection `json:"cross_sections,omitempty"`
	Alignment     []Curve3D      `json:"alignment_3d,omitempty"`
	TripAccess    *bool          `json:"trip_access,omitempty"`
	Role          string         `json:"role,omitempty"`
	Geometry      string         `json:"geometry,omitempty"`
	Structure     string         `json:"structure,omitempty"`
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	From          string         `json:"from"`
	To            string         `json:"to"`
	Lanes         int            `json:"lanes"`
	LaneWidth     float64        `json:"lane_width"`
	SpeedLimit    float64        `json:"speed_limit"`
	RoadClass     string         `json:"road_class,omitempty"`
	Demand        float64        `json:"demand_weight,omitempty"`
	Points        []Vec3         `json:"points,omitempty"`
}

const (
	DrivingSideRight = "right"
	DrivingSideLeft  = "left"
)

// MovementRulesConfig controls the geometry-only classification used when a
// city does not provide an explicit signal movement plan.
type MovementRulesConfig = config.MovementRulesConfig

// CityConfig is the JSON input contract for the simulator.
type InterchangeRoute struct {
	Origin      string   `json:"origin"`
	Destination string   `json:"destination"`
	Turn        string   `json:"turn"`
	WayIDs      []string `json:"way_ids"`
}
type Interchange struct {
	ID     string             `json:"id"`
	Name   string             `json:"name"`
	Type   string             `json:"type"`
	Center Vec3               `json:"center"`
	Routes []InterchangeRoute `json:"routes"`
}

type CityConfig struct {
	TaxiDefaults       config.TaxiConfig      `json:"-"`
	MetroDefaults      config.MetroConfig     `json:"-"`
	RegionGenerator    RegionGenerator        `json:"-"`
	SchemaVersion      string                 `json:"schema_version,omitempty"`
	SpatialConstraints SpatialConstraints     `json:"spatial_constraints"`
	CommunicationsFile string                 `json:"communications_file,omitempty"`
	Communications     *communications.Layout `json:"-"`
	MetroFile          string                 `json:"metro_file,omitempty"`
	Metro              *metro.Layout          `json:"-"`
	GeometryAlgorithm  string                 `json:"geometry_algorithm,omitempty"`
	PhaseAlgorithm     string                 `json:"phase_algorithm,omitempty"`
	WorldUnitsPerKM    float64                `json:"world_units_per_km"`
	Interchanges       []Interchange          `json:"interchanges,omitempty"`
	Name               string                 `json:"name"`
	Description        string                 `json:"description"`
	DrivingSide        string                 `json:"driving_side"`
	MovementRules      MovementRulesConfig    `json:"movement_rules"`
	Bounds             Bounds                 `json:"bounds"`
	Simulation         SimulationConfig       `json:"simulation"`
	Intersections      []IntersectionConfig   `json:"intersections"`
	Ways               []WayConfig            `json:"ways"`
}

type SubSegment struct {
	ID        string  `json:"id"`
	Lane      int     `json:"lane"`
	Start     Vec3    `json:"start"`
	End       Vec3    `json:"end"`
	Length    float64 `json:"length"`
	Transform Matrix3 `json:"transform"`
}

type Segment struct {
	ID          string       `json:"id"`
	WayID       string       `json:"way_id"`
	Index       int          `json:"index"`
	Start       Vec3         `json:"start"`
	End         Vec3         `json:"end"`
	Length      float64      `json:"length"`
	Transform   Matrix3      `json:"transform"`
	SubSegments []SubSegment `json:"sub_segments"`
}

type Approach struct {
	WayID       string       `json:"way_id"`
	Direction   string       `json:"direction"`
	Lanes       int          `json:"lanes"`
	Transform   Matrix3      `json:"transform"`
	SubSegments []SubSegment `json:"sub_segments"`
}

type Intersection struct {
	Region             *JunctionRegion     `json:"region,omitempty"`
	SpatialConnections []SpatialConnection `json:"spatial_connections"`
	Kind               string              `json:"kind"`
	Layer              int                 `json:"layer"`
	Interchange        string              `json:"interchange,omitempty"`
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	Position           Vec3                `json:"position"`
	Transform          Matrix3             `json:"transform"`
	Approaches         []Approach          `json:"approaches"`
	TrafficControl     TrafficControl      `json:"traffic_control"`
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

type Way struct {
	CrossSections  []CrossSection   `json:"cross_sections"`
	Surface        []SurfaceSection `json:"surface"`
	connectorCache map[connectorKey]Path3D
	exitRegion     *JunctionRegion
	geometrySealed bool
	laneCumulative [][]float64
	Native3D       bool    `json:"native_3d"`
	Spatial        Path3D  `json:"spatial"`
	StartTrim      float64 `json:"start_trim"`
	EndTrim        float64 `json:"end_trim"`
	TripAccess     bool    `json:"trip_access"`
	Role           string  `json:"role,omitempty"`
	Geometry       string  `json:"geometry,omitempty"`
	Structure      string  `json:"structure"`
	StartLayer     int     `json:"start_layer"`
	EndLayer       int     `json:"end_layer"`
	StartPosition  Vec3    `json:"start_position"`
	EndPosition    Vec3    `json:"end_position"`
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	From           string  `json:"from"`
	To             string  `json:"to"`
	Lanes          int     `json:"lanes"`
	LaneWidth      float64 `json:"lane_width"`
	// CarriagewayOffset separates opposite directed ways while keeping every
	// lane transform relative to the configured road centre line.
	CarriagewayOffset float64   `json:"carriageway_offset"`
	SpeedLimit        float64   `json:"speed_limit"`
	RoadClass         string    `json:"road_class"`
	Demand            float64   `json:"demand_weight"`
	Weight            int       `json:"weight"`
	Length            float64   `json:"length"`
	Points            []Vec3    `json:"points"`
	Segments          []Segment `json:"segments"`
	cumulative        []float64
}

type Edge struct {
	WayID  string `json:"way_id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Weight int    `json:"weight"`
}

// Graph is an immutable compiled topology. Changes require a new BuildGraph.
type Graph struct {
	TaxiDefaults    config.TaxiConfig  `json:"-"`
	MetroDefaults   config.MetroConfig `json:"-"`
	SpatialAudit    SpatialAudit       `json:"spatial_audit"`
	version         uint64
	derived         sync.Map
	Communications  *communications.Layout
	Metro           *metro.Layout            `json:"-"`
	WorldUnitsPerKM float64                  `json:"world_units_per_km"`
	Interchanges    []Interchange            `json:"interchanges,omitempty"`
	Name            string                   `json:"name"`
	Description     string                   `json:"description"`
	DrivingSide     string                   `json:"driving_side"`
	MovementRules   MovementRulesConfig      `json:"movement_rules"`
	Bounds          Bounds                   `json:"bounds"`
	Simulation      SimulationConfig         `json:"simulation"`
	Intersections   map[string]*Intersection `json:"intersections"`
	Ways            map[string]*Way          `json:"ways"`
	Edges           []Edge                   `json:"edges"`
	Outgoing        map[string][]*Way        `json:"-"`
	Incoming        map[string][]*Way        `json:"-"`
}
