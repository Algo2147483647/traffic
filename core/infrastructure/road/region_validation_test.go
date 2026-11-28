package model

import (
	"testing"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

func TestRegionClearanceUsesInteriorFacets(t *testing.T) {
	region := func(id string, z float64) *junction.Intersection {
		return &junction.Intersection{IntersectionConfig: junction.IntersectionConfig{ID: id}, Region: &junction.JunctionRegion{Vertices: []maths.Vec3{{X: 0, Y: 0, Z: z}, {X: 20, Y: 0, Z: z}, {X: 0, Y: 20, Z: z}}, Triangles: [][3]int{{0, 1, 2}}}}
	}
	g := &Graph{Intersections: map[string]*junction.Intersection{"lower": region("lower", 0), "upper": region("upper", 5)}, Ways: map[string]*Way{}}
	if e := AuditRegionClearance(g, 3.8, .8); e != nil {
		t.Fatal(e)
	}
	for i := range g.Intersections["upper"].Region.Vertices {
		g.Intersections["upper"].Region.Vertices[i].Z = 2
	}
	if e := AuditRegionClearance(g, 3.8, .8); e == nil {
		t.Fatal("accepted overlapping interiors without clearance")
	}
	for i := range g.Intersections["upper"].Region.Vertices {
		g.Intersections["upper"].Region.Vertices[i].X += 20
		g.Intersections["upper"].Region.Vertices[i].Z = 0
	}
	if e := AuditRegionClearance(g, 3.8, .8); e != nil {
		t.Fatal("touching boundary treated as overlap", e)
	}
}
