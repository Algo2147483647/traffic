package model

import (
	"sync"
	"traffic/core/config"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

type WayConfig struct {
	CrossSections []CrossSection   `json:"cross_sections,omitempty"`
	Alignment     []geometry.Curve `json:"reference_line,omitempty"`
	TripAccess    *bool            `json:"trip_access,omitempty"`
	Role          string           `json:"role,omitempty"`
	Geometry      string           `json:"geometry,omitempty"`
	Structure     string           `json:"structure,omitempty"`
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	From          string           `json:"from"`
	To            string           `json:"to"`
	Lanes         int              `json:"lanes"`
	LaneWidth     float64          `json:"lane_width"`
	SpeedLimit    float64          `json:"speed_limit"`
	RoadClass     string           `json:"road_class,omitempty"`
	Demand        float64          `json:"demand_weight,omitempty"`
}

const (
	DrivingSideRight = "right"
	DrivingSideLeft  = "left"
)

// MovementRulesConfig controls the geometry-only classification used when a
// city does not provide an explicit signal movement plan.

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
	ID string `json:"id"`
	InterchangeConfig
}

type InterchangeConfig struct {
	Layout *LayoutMetrics     `json:"layout,omitempty"`
	Name   string             `json:"name"`
	Type   string             `json:"type"`
	Center maths.Vec3         `json:"center"`
	Routes []InterchangeRoute `json:"routes"`
}

type CityConfig struct {
	ConnectorLimits ConnectorLimits `json:"connector_constraints"`

	RegionGenerator    junction.RegionGenerator     `json:"-"`
	SchemaVersion      string                       `json:"schema_version,omitempty"`
	SpatialConstraints SpatialConstraints           `json:"spatial_constraints"`
	GeometryAlgorithm  string                       `json:"geometry_algorithm,omitempty"`
	PhaseAlgorithm     string                       `json:"phase_algorithm,omitempty"`
	WorldUnitsPerKM    float64                      `json:"world_units_per_km"`
	Interchanges       map[string]InterchangeConfig `json:"interchanges,omitempty"`
	Name               string                       `json:"name"`
	Description        string                       `json:"description"`
	DrivingSide        string                       `json:"driving_side"`
	MovementRules      config.MovementRulesConfig   `json:"movement_rules"`
	Bounds             config.Bounds                `json:"bounds"`
	Simulation         config.SimulationConfig      `json:"simulation"`
	Intersections      junction.IntersectionConfigs `json:"intersections"`
	Ways               []WayConfig                  `json:"ways"`
}

type Segment struct {
	ID          string                `json:"id"`
	WayID       string                `json:"way_id"`
	Index       int                   `json:"index"`
	Start       maths.Vec3            `json:"start"`
	End         maths.Vec3            `json:"end"`
	Length      float64               `json:"length"`
	Transform   maths.Matrix3         `json:"transform"`
	SubSegments []junction.SubSegment `json:"sub_segments"`
}

type Way struct {
	connectorLimits ConnectorLimits
	CrossSections   []CrossSection            `json:"cross_sections"`
	Surface         []geometry.SurfaceSection `json:"surface"`
	connectorCache  map[connectorKey]geometry.Path3D
	exitRegion      *junction.JunctionRegion
	geometrySealed  bool
	laneCumulative  [][]float64

	Spatial    geometry.Path3D `json:"spatial"`
	StartTrim  float64         `json:"start_trim"`
	EndTrim    float64         `json:"end_trim"`
	TripAccess bool            `json:"trip_access"`
	Role       string          `json:"role,omitempty"`
	Geometry   string          `json:"geometry,omitempty"`
	Structure  string          `json:"structure"`

	StartPosition maths.Vec3 `json:"start_position"`
	EndPosition   maths.Vec3 `json:"end_position"`
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	From          string     `json:"from"`
	To            string     `json:"to"`
	Lanes         int        `json:"lanes"`
	LaneWidth     float64    `json:"lane_width"`
	// CarriagewayOffset separates opposite directed ways while keeping every
	// lane transform relative to the configured road centre line.
	CarriagewayOffset float64 `json:"carriageway_offset"`
	SpeedLimit        float64 `json:"speed_limit"`
	RoadClass         string  `json:"road_class"`
	Demand            float64 `json:"demand_weight"`
	Weight            int     `json:"weight"`
	Length            float64 `json:"length"`

	Segments   []Segment `json:"segments"`
	cumulative []float64
}

type Edge struct {
	WayID  string `json:"way_id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Weight int    `json:"weight"`
}

// Graph is an immutable compiled topology. Changes require a new BuildGraph.
type Graph struct {
	finalized bool

	SpatialAudit SpatialAudit `json:"spatial_audit"`

	derived         sync.Map
	WorldUnitsPerKM float64                           `json:"world_units_per_km"`
	Interchanges    []Interchange                     `json:"interchanges,omitempty"`
	Name            string                            `json:"name"`
	Description     string                            `json:"description"`
	DrivingSide     string                            `json:"driving_side"`
	MovementRules   config.MovementRulesConfig        `json:"movement_rules"`
	Bounds          config.Bounds                     `json:"bounds"`
	Simulation      config.SimulationConfig           `json:"simulation"`
	Intersections   map[string]*junction.Intersection `json:"intersections"`
	Ways            map[string]*Way                   `json:"ways"`
	Edges           []Edge                            `json:"edges"`
	Outgoing        map[string][]*Way                 `json:"-"`
	Incoming        map[string][]*Way                 `json:"-"`
}
