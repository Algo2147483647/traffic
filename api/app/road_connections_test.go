package app

import (
	"testing"
	road "traffic/core/infrastructure/road"
)

func TestMap3ContinuousRoadMouths(t *testing.T) {
	g, e := NewFacilityLoader().Load("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"S0_through_in", "S2_through_out", "S0_left_in", "S3_left_out"} {
		n := g.Intersections[id]
		if n.Kind != "continuation" && n.Kind != "grade_transition" {
			t.Fatalf("%s still treated as %s", id, n.Kind)
		}
		for _, w := range g.Incoming[id] {
			if w.EndTrim != 0 {
				t.Fatal("continuous exit cropped")
			}
		}
		for _, w := range g.Outgoing[id] {
			if w.StartTrim != 0 {
				t.Fatal("continuous entry cropped")
			}
		}
	}
	for _, id := range []string{"S0_in", "S0_out"} {
		n := g.Intersections[id]
		if n.Kind != "merge" && n.Kind != "diverge" {
			t.Fatal("lost merge/diverge", id, n.Kind)
		}
		if n.Region == nil || len(n.Region.Triangles) == 0 {
			t.Fatal("missing whole physical region")
		}
		for _, c := range n.SpatialConnections {
			a, b := g.Ways[c.FromWay], g.Ways[c.ToWay]
			motion := road.ConnectorPath3D(a, b, float64(c.FromLane), float64(c.ToLane), b.StartTrim)
			if c.Path.Length != motion.Length || c.Path.Sample(0).Position != motion.Sample(0).Position {
				t.Fatal("render/motion disagreement")
			}
		}
	}
}
