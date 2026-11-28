package junction

import (
	"context"
	"math"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

// RegionPort is one immutable physical approach, independent of signals.
type RegionPort struct {
	WayID    string                    `json:"way_id"`
	Incoming bool                      `json:"incoming"`
	Length   float64                   `json:"length"`
	MaxTrim  float64                   `json:"max_trim"`
	Path     geometry.Path3D           `json:"path"`
	Surface  []geometry.SurfaceSection `json:"surface"`
}
type RegionRequest struct {
	ClassifyOnly bool         `json:"classify_only,omitempty"`
	ID           string       `json:"id"`
	Position     maths.Vec3   `json:"position"`
	Radius       float64      `json:"radius"`
	Ports        []RegionPort `json:"ports"`
}
type RegionBoundary struct {
	Points []maths.Vec3 `json:"points"`
	Mouth  bool         `json:"mouth"`
}
type JunctionRegion struct {
	Surface            *geometry.Surface `json:"-"`
	footprintVertices  []maths.Vec3
	footprintTriangles [][3]int
	ID                 string             `json:"id"`
	Kind               string             `json:"kind"`
	Trims              map[string]float64 `json:"trims"`
	Vertices           []maths.Vec3       `json:"vertices"`
	Triangles          [][3]int           `json:"triangles"`
	Boundary           []RegionBoundary   `json:"boundary"`
}
type RegionGenerator func(context.Context, RegionRequest) (JunctionRegion, error)

func (p RegionPort) Station(distance float64) float64 {
	if p.Incoming {
		return p.Length - distance
	}
	return distance
}
func (p RegionPort) Edges(s float64) []maths.Vec3 {
	if len(p.Surface) == 0 {
		return nil
	}
	i := 0
	for i < len(p.Surface) && p.Surface[i].S < s {
		i++
	}
	if i == 0 {
		return p.Surface[0].Edges
	}
	if i == len(p.Surface) {
		return p.Surface[i-1].Edges
	}
	a, b := p.Surface[i-1], p.Surface[i]
	t := (s - a.S) / (b.S - a.S)
	out := make([]maths.Vec3, len(a.Edges))
	for j := range out {
		out[j] = a.Edges[j].Mul(1 - t).Add(b.Edges[j].Mul(t))
	}
	return out
}

// RegionHeight queries the compiled surface; route geometry cannot invent height.
func (r *JunctionRegion) Contains(p maths.Vec3) bool {
	_, ok := r.footprintAt(p)
	return ok
}
func (r *JunctionRegion) HeightAt(p maths.Vec3) (float64, bool) {
	z, ok := r.footprintAt(p)
	if ok && r.Surface != nil {
		return r.Surface.Height(p), true
	}
	return z, ok
}
func (r *JunctionRegion) footprintAt(p maths.Vec3) (float64, bool) {
	vertices, triangles := r.Vertices, r.Triangles
	if r.Surface != nil {
		vertices, triangles = r.footprintVertices, r.footprintTriangles
	}
	if r.Surface != nil {
		p = r.Surface.Coordinates(p)
	}
	for _, t := range triangles {
		a, b, c := vertices[t[0]], vertices[t[1]], vertices[t[2]]
		d := (b.Y-c.Y)*(a.X-c.X) + (c.X-b.X)*(a.Y-c.Y)
		if math.Abs(d) < 1e-10 {
			continue
		}
		u := ((b.Y-c.Y)*(p.X-c.X) + (c.X-b.X)*(p.Y-c.Y)) / d
		v := ((c.Y-a.Y)*(p.X-c.X) + (a.X-c.X)*(p.Y-c.Y)) / d
		w := 1 - u - v
		if u >= -1e-6 && v >= -1e-6 && w >= -1e-6 {
			return u*a.Z + v*b.Z + w*c.Z, true
		}
	}
	return 0, false
}
