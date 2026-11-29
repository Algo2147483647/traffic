package model

import (
	"encoding/json"
	"sync"
	"traffic/core/config"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

type SpeedTransition struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

func (w *Way) SpeedAt(s float64) float64 {
	if w.SpeedTransition == nil {
		return w.SpeedLimit
	}
	t := max(0, min(1, s/w.Length))
	return w.SpeedTransition.Start + t*(w.SpeedTransition.End-w.SpeedTransition.Start)
}

// WayAttributes are the authored properties shared by a source and compiled road.
type WayAttributes struct {
	Name       string  `json:"name"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Lanes      int     `json:"lanes"`
	LaneWidth  float64 `json:"lane_width"`
	SpeedLimit float64 `json:"speed_limit"`
}
type CityInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
type RoadPolicy struct {
	DrivingSide   string                     `json:"driving_side"`
	MovementRules config.MovementRulesConfig `json:"movement_rules"`
	Bounds        config.Bounds              `json:"bounds"`
}

type WayConfig struct {
	WayAttributes
	SpeedTransition *SpeedTransition `json:"speed_transition,omitempty"`
	CrossSections   []CrossSection   `json:"cross_sections,omitempty"`
	Alignment       []geometry.Curve `json:"reference_line,omitempty"`
	TripAccess      *bool            `json:"trip_access,omitempty"`
	Role            string           `json:"role,omitempty"`
	Geometry        string           `json:"geometry,omitempty"`
	ID              string           `json:"id"`

	Demand float64 `json:"demand_weight,omitempty"`
}

const (
	DrivingSideRight = "right"
	DrivingSideLeft  = "left"
)

// MovementRulesConfig controls the geometry-only classification used when a
// city does not provide an explicit signal movement plan.

type LayoutMetrics struct {
	EnvelopeArea float64 `json:"envelope_area" legacy:"envelope_area_m2,1"`
	RampLength   float64 `json:"ramp_length" legacy:"ramp_length_m,1"`
	MaxGrade     float64 `json:"max_grade"`
	MinRadius    float64 `json:"min_radius" legacy:"min_radius_m,1"`
	Candidates   int     `json:"candidates"`
}

type Interchange struct {
	ID string `json:"id"`
	InterchangeConfig
}

type PortConfig struct {
	Way           string     `json:"way"`
	Position      maths.Vec3 `json:"position"`
	Direction     maths.Vec3 `json:"direction"`
	Up            maths.Vec3 `json:"up"`
	ApproachReach float64    `json:"approach_reach"`
	Lanes         int        `json:"lanes"`
	LaneWidth     float64    `json:"lane_width"`
}

type InterchangeConfig struct {
	SpeedLimit     float64                    `json:"speed_limit,omitempty"`
	Ports          []PortConfig               `json:"ports,omitempty"`
	GeometryParams map[string]json.RawMessage `json:"geometry_params,omitempty"`

	Layout *LayoutMetrics `json:"layout,omitempty"`
	Name   string         `json:"name"`
	Type   string         `json:"type"`
	Center maths.Vec3     `json:"center"`
}

type RoadSettings struct {
	RoadPolicy
	SpatialConstraints SpatialConstraints `json:"spatial_constraints"`
}

type CityConfig struct {
	CityInfo
	RoadSettings    `json:"settings"`
	ConnectorLimits ConnectorLimits `json:"connector_constraints"`

	RegionGenerator junction.RegionGenerator `json:"-"`

	GeometryAlgorithm string `json:"geometry_algorithm,omitempty"`
	PhaseAlgorithm    string `json:"phase_algorithm,omitempty"`

	Interchanges  map[string]InterchangeConfig `json:"interchanges,omitempty"`
	Simulation    config.SimulationConfig      `json:"-"`
	Intersections junction.IntersectionConfigs `json:"intersections"`
	Ways          []WayConfig                  `json:"ways"`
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
	WayAttributes
	SpeedTransition *SpeedTransition `json:"speed_transition,omitempty"`
	CrossSections   []CrossSection   `json:"cross_sections,omitempty"`
	connectorLimits ConnectorLimits

	Surface        []geometry.SurfaceSection `json:"surface"`
	connectorCache map[connectorKey]geometry.Path3D
	exitRegion     *junction.JunctionRegion
	geometrySealed bool
	laneCumulative [][]float64

	Spatial    geometry.Path3D `json:"spatial"`
	StartTrim  float64         `json:"start_trim"`
	EndTrim    float64         `json:"end_trim"`
	TripAccess bool            `json:"trip_access"`
	Role       string          `json:"role,omitempty"`
	Geometry   string          `json:"geometry,omitempty"`

	StartPosition maths.Vec3 `json:"start_position"`
	EndPosition   maths.Vec3 `json:"end_position"`
	ID            string     `json:"id"`

	Demand float64 `json:"demand_weight"`
	Weight int     `json:"weight"`
	Length float64 `json:"length"`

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
	RoadPolicy
	CityInfo
	finalized bool

	SpatialAudit SpatialAudit `json:"spatial_audit"`

	derived         sync.Map
	WorldUnitsPerKM float64                           `json:"world_units_per_km"`
	Interchanges    map[string]InterchangeConfig      `json:"interchanges,omitempty"`
	Simulation      config.SimulationConfig           `json:"simulation"`
	Intersections   map[string]*junction.Intersection `json:"intersections"`
	Ways            map[string]*Way                   `json:"ways"`
	Edges           []Edge                            `json:"edges"`
	Outgoing        map[string][]*Way                 `json:"-"`
	Incoming        map[string][]*Way                 `json:"-"`
}
