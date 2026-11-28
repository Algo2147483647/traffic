package model

import (
	"sync"
	"traffic/core/config"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
)

// Compatibility names; the mathematical types are owned by utils/maths.
type Matrix3 = maths.Matrix3

type Bounds = config.Bounds

type SimulationConfig = config.SimulationConfig

type TrafficPhaseConfig = signals.TrafficPhaseConfig
type LaneConnectionConfig = signals.LaneConnectionConfig
type TrafficMovementConfig = signals.TrafficMovementConfig
type TrafficControlConfig = signals.TrafficControlConfig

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
type LayoutMetrics struct {
	EnvelopeArea float64 `json:"envelope_area_m2"`
	RampLength   float64 `json:"ramp_length_m"`
	MaxGrade     float64 `json:"max_grade"`
	MinRadius    float64 `json:"min_radius_m"`
	Candidates   int     `json:"candidates"`
}

type Interchange struct {
	Layout *LayoutMetrics     `json:"layout,omitempty"`
	ID     string             `json:"id"`
	Name   string             `json:"name"`
	Type   string             `json:"type"`
	Center Vec3               `json:"center"`
	Routes []InterchangeRoute `json:"routes"`
}

type CityConfig struct {
	ConnectorLimits    ConnectorLimits      `json:"connector_constraints"`
	TaxiDefaults       config.TaxiConfig    `json:"-"`
	RegionGenerator    RegionGenerator      `json:"-"`
	SchemaVersion      string               `json:"schema_version,omitempty"`
	SpatialConstraints SpatialConstraints   `json:"spatial_constraints"`
	GeometryAlgorithm  string               `json:"geometry_algorithm,omitempty"`
	PhaseAlgorithm     string               `json:"phase_algorithm,omitempty"`
	WorldUnitsPerKM    float64              `json:"world_units_per_km"`
	Interchanges       []Interchange        `json:"interchanges,omitempty"`
	Name               string               `json:"name"`
	Description        string               `json:"description"`
	DrivingSide        string               `json:"driving_side"`
	MovementRules      MovementRulesConfig  `json:"movement_rules"`
	Bounds             Bounds               `json:"bounds"`
	Simulation         SimulationConfig     `json:"simulation"`
	Intersections      []IntersectionConfig `json:"intersections"`
	Ways               []WayConfig          `json:"ways"`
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

type TrafficControl = signals.TrafficControl

type Way struct {
	connectorLimits ConnectorLimits
	CrossSections   []CrossSection   `json:"cross_sections"`
	Surface         []SurfaceSection `json:"surface"`
	connectorCache  map[connectorKey]Path3D
	exitRegion      *JunctionRegion
	geometrySealed  bool
	laneCumulative  [][]float64
	Native3D        bool    `json:"native_3d"`
	Spatial         Path3D  `json:"spatial"`
	StartTrim       float64 `json:"start_trim"`
	EndTrim         float64 `json:"end_trim"`
	TripAccess      bool    `json:"trip_access"`
	Role            string  `json:"role,omitempty"`
	Geometry        string  `json:"geometry,omitempty"`
	Structure       string  `json:"structure"`
	StartLayer      int     `json:"start_layer"`
	EndLayer        int     `json:"end_layer"`
	StartPosition   Vec3    `json:"start_position"`
	EndPosition     Vec3    `json:"end_position"`
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	From            string  `json:"from"`
	To              string  `json:"to"`
	Lanes           int     `json:"lanes"`
	LaneWidth       float64 `json:"lane_width"`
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
	TaxiDefaults    config.TaxiConfig `json:"-"`
	SpatialAudit    SpatialAudit      `json:"spatial_audit"`
	version         uint64
	derived         sync.Map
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
