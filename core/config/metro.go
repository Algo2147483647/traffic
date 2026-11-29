package config

import "traffic/core/utils/maths"

type MetroServiceConfig struct {
	Algorithm string  `json:"algorithm"`
	Headway   float64 `json:"target_headway_s"`
}
type MetroConfig struct {
	Service       *MetroServiceConfig   `json:"service,omitempty"`
	LinePositions map[string]maths.Vec3 `json:"line_positions,omitempty"`
	LineLayers    map[string]int        `json:"line_layers,omitempty"`
	Cars          int                   `json:"cars"`
	MaxSpeed      float64               `json:"max_speed" legacy:"max_speed_kmh,3.6"`
	Enabled       bool                  `json:"enabled"`
	Headway       float64               `json:"headway_s"`
	Demand        float64               `json:"passengers_per_minute"`
	Capacity      int                   `json:"capacity"`
	Dwell         float64               `json:"dwell_s"`
	Seed          int64                 `json:"seed"`
}
