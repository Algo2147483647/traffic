package metro

import (
	"math"
	"sort"
	geometry "traffic/core/foundation/geometry"
	metroops "traffic/core/operations/metro"
)

type TransferSpec struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	A       [2]int  `json:"a"`
	B       [2]int  `json:"b"`
	Seconds float64 `json:"seconds"`
}
type Layout struct {
	HighestLayer int             `json:"highest_layer,omitempty"`
	Transfers    []TransferSpec  `json:"transfers,omitempty"`
	CarLength    float64         `json:"car_length" legacy:"car_length_m,1"`
	CarWidth     float64         `json:"car_width" legacy:"car_width_m,1"`
	TunnelWidth  float64         `json:"tunnel_inner_diameter" legacy:"tunnel_inner_diameter_m,1"`
	TunnelOuter  float64         `json:"tunnel_outer_diameter" legacy:"tunnel_outer_diameter_m,1"`
	TrackSpacing float64         `json:"track_spacing" legacy:"track_spacing_m,1"`
	Defaults     metroops.Config `json:"defaults"`
	Lines        []LineSpec      `json:"lines"`
}
type LineSpec struct {
	Circular        bool         `json:"circular,omitempty"`
	ReverseRoute    []Point      `json:"reverse_route,omitempty"`
	ID              int          `json:"id"`
	Name            string       `json:"name"`
	Layer           int          `json:"layer"`
	Stations        []Point      `json:"stations"`
	Route           []Point      `json:"route"`
	Stops           [][2]float64 `json:"stop_chainages"`
	CrossingStation int          `json:"crossing_station"`
	LoopSpeed       float64      `json:"loop_speed" legacy:"loop_speed_kmh,3.6"`
}

func SamplePose(route []Point, chain []float64, d float64) CarPose {
	total := chain[len(chain)-1]
	d = math.Mod(d, total)
	if d < 0 {
		d += total
	}
	i := sort.Search(len(chain), func(i int) bool { return chain[i] >= d })
	if i == 0 {
		i = 1
	}
	a, b := route[i-1], route[i]
	f := (d - chain[i-1]) / (chain[i] - chain[i-1])
	return CarPose{Position: Point{X: a.X + (b.X-a.X)*f, Y: a.Y + (b.Y-a.Y)*f, Z: a.Z + (b.Z-a.Z)*f}, Heading: math.Atan2(b.Y-a.Y, b.X-a.X)}
}

type Point = geometry.Point
type CarPose = geometry.Pose
