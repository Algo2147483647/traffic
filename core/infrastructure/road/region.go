package model

import (
	"context"
	"fmt"
	"math"
	"traffic/core/infrastructure/road/geometry"
)

// RegionPort is one immutable physical approach, independent of signals.
type RegionPort struct {
	WayID    string           `json:"way_id"`
	Incoming bool             `json:"incoming"`
	Length   float64          `json:"length"`
	MaxTrim  float64          `json:"max_trim"`
	Path     Path3D           `json:"path"`
	Surface  []SurfaceSection `json:"surface"`
}
type RegionRequest struct {
	ClassifyOnly bool         `json:"classify_only,omitempty"`
	ID           string       `json:"id"`
	Position     Vec3         `json:"position"`
	Radius       float64      `json:"radius"`
	Ports        []RegionPort `json:"ports"`
}
type RegionBoundary struct {
	Points []Vec3 `json:"points"`
	Mouth  bool   `json:"mouth"`
}
type JunctionRegion struct {
	Surface            *geometry.Surface `json:"-"`
	footprintVertices  []Vec3
	footprintTriangles [][3]int
	ID                 string             `json:"id"`
	Kind               string             `json:"kind"`
	Trims              map[string]float64 `json:"trims"`
	Vertices           []Vec3             `json:"vertices"`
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
func (p RegionPort) Edges(s float64) []Vec3 {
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
	out := make([]Vec3, len(a.Edges))
	for j := range out {
		out[j] = a.Edges[j].Mul(1 - t).Add(b.Edges[j].Mul(t))
	}
	return out
}
func compileRegions(g *Graph, generate RegionGenerator) error {
	if generate == nil {
		return nil
	}
	requests := map[string]RegionRequest{}
	regions := map[string]JunctionRegion{}
	for _, n := range g.SortedIntersections() {
		r := RegionRequest{ClassifyOnly: true, ID: n.ID, Position: Vec3{X: n.Position.X, Y: n.Position.Y, Z: n.Position.Z}, Radius: g.Simulation.Intersection}
		for _, w := range g.Incoming[n.ID] {
			r.Ports = append(r.Ports, RegionPort{WayID: w.ID, Incoming: true, Length: w.Length, Path: w.Spatial, Surface: w.Surface})
		}
		for _, w := range g.Outgoing[n.ID] {
			r.Ports = append(r.Ports, RegionPort{WayID: w.ID, Length: w.Length, Path: w.Spatial, Surface: w.Surface})
		}
		region, err := generate(context.Background(), r)
		if err != nil {
			return err
		}
		requests[n.ID], regions[n.ID] = r, region
	}
	// Resolve shared road ownership before cutting. A continuous neighbouring
	// node needs no pavement region, so a short ramp can be consumed beyond its
	// midpoint without leaving overlapping independently owned regions.
	for _, n := range g.SortedIntersections() {
		r, region := requests[n.ID], regions[n.ID]
		r.ClassifyOnly = false
		for i := range r.Ports {
			p := &r.Ports[i]
			w := g.Ways[p.WayID]
			other := w.To
			if p.Incoming {
				other = w.From
			}
			p.MaxTrim = p.Length * .45
			if regions[other].Kind == "continuation" || regions[other].Kind == "terminal" {
				p.MaxTrim = p.Length * .95
			}
		}
		{
			var err error
			region, err = generate(context.Background(), r)
			if err != nil {
				return err
			}
		}
		compileRegionSurface(r, &region)
		if err := validateRegion(r, region); err != nil {
			return err
		}
		n.Kind = region.Kind
		n.Region = &region
		for _, p := range r.Ports {
			w := g.Ways[p.WayID]
			if p.Incoming {
				w.EndTrim = region.Trims[p.WayID]
				w.exitRegion = n.Region
			} else {
				w.StartTrim = region.Trims[p.WayID]
			}
		}
	}
	return nil
}

func validateRegion(r RegionRequest, region JunctionRegion) error {
	fail := func(reason string) error { return fmt.Errorf("region %s: %s", r.ID, reason) }
	if region.ID != r.ID {
		return fail("identity mismatch")
	}
	for _, v := range region.Vertices {
		if !v.Finite() {
			return fail("nonfinite surface vertex")
		}
	}
	for _, t := range region.Triangles {
		for _, i := range t {
			if i < 0 || i >= len(region.Vertices) {
				return fail("invalid triangle index")
			}
		}
		a, b, c := region.Vertices[t[0]], region.Vertices[t[1]], region.Vertices[t[2]]
		if b.Sub(a).Cross(c.Sub(a)).Length() < 1e-9 {
			return fail("degenerate surface triangle")
		}
	}
	for _, p := range r.Ports {
		trim, ok := region.Trims[p.WayID]
		if !ok || math.IsNaN(trim) || math.IsInf(trim, 0) || trim < 0 || trim > p.MaxTrim+1e-6 {
			return fail("invalid approach ownership")
		}
		if len(region.Triangles) == 0 {
			if trim != 0 {
				return fail("trim without a surface")
			}
			continue
		}
		edges := p.Edges(p.Station(trim))
		for i := 0; i+1 < len(edges); i++ {
			for j := 0; j <= 4; j++ {
				u := float64(j) / 4
				v := edges[i].Mul(1 - u).Add(edges[i+1].Mul(u))
				z, inside := region.HeightAt(v)
				if !inside || math.Abs(z-v.Z) > 1e-7 {
					return fail("surface does not share the complete approach mouth")
				}
			}
		}
	}
	return nil
}

// RegionHeight queries the compiled surface; route geometry cannot invent height.
func (r *JunctionRegion) Contains(p Vec3) bool {
	_, ok := r.footprintAt(p)
	return ok
}
func (r *JunctionRegion) HeightAt(p Vec3) (float64, bool) {
	z, ok := r.footprintAt(p)
	if ok && r.Surface != nil {
		return r.Surface.Height(p), true
	}
	return z, ok
}
func (r *JunctionRegion) footprintAt(p Vec3) (float64, bool) {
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
