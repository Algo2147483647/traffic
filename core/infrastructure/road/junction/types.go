package junction

import (
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
)

type IntersectionConfig struct {
	Interchange string     `json:"interchange,omitempty"`
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Position    maths.Vec3 `json:"position"`

	Traffic signals.TrafficControlConfig `json:"traffic_control,omitempty"`
}

type SubSegment struct {
	ID        string        `json:"id"`
	Lane      int           `json:"lane"`
	Start     maths.Vec3    `json:"start"`
	End       maths.Vec3    `json:"end"`
	Length    float64       `json:"length"`
	Transform maths.Matrix3 `json:"transform"`
}

type Approach struct {
	WayID       string        `json:"way_id"`
	Direction   string        `json:"direction"`
	Lanes       int           `json:"lanes"`
	Transform   maths.Matrix3 `json:"transform"`
	SubSegments []SubSegment  `json:"sub_segments"`
}

type Intersection struct {
	Region             *JunctionRegion     `json:"region,omitempty"`
	SpatialConnections []SpatialConnection `json:"spatial_connections"`
	Kind               string              `json:"kind"`

	IntersectionConfig
	Transform      maths.Matrix3          `json:"transform"`
	Approaches     []Approach             `json:"approaches"`
	TrafficControl signals.TrafficControl `json:"traffic_control"`
}

type SpatialConnection struct {
	FromWay  string          `json:"from_way_id"`
	ToWay    string          `json:"to_way_id"`
	FromLane int             `json:"from_lane"`
	ToLane   int             `json:"to_lane"`
	Path     geometry.Path3D `json:"path"`
}
