package app

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	roadapi "traffic/api/road"
)

func TestJunctionRegionsCoverTrafficAndBoundaryFacilities(t *testing.T) {
	cfg, e := LoadCityConfig("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	g, e := roadapi.BuildGraph(cfg)
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"DW2000_inbound_terminal", "G-4000_-1000", "DW4000_inbound_split"} {
		n := g.Intersections[id]
		if n.Region == nil || len(n.Region.Triangles) == 0 {
			t.Fatalf("missing physical region %s", id)
		}
	}
	under := g.Intersections["G-5000_0"]
	if under.Kind != "continuation" {
		t.Fatalf("underpass classified %s", under.Kind)
	}
	for _, w := range append(g.Incoming[under.ID], g.Outgoing[under.ID]...) {
		if (w.To == under.ID && w.EndTrim != 0) || (w.From == under.ID && w.StartTrim != 0) {
			t.Fatal("continuous road cut at underpass")
		}
	}
	for _, id := range []string{"DW6000", "DE6000", "DN6000", "DS6000"} {
		found := false
		for _, group := range g.Interchanges {
			if group.ID == id {
				found = true
				if group.Type != "trumpet" || len(group.Routes) != 6 {
					t.Fatalf("invalid three-arm facility %s", id)
				}
			}
		}
		if !found {
			t.Fatal(id)
		}
	}
	if filename := os.Getenv("TRAFFIC_REGION_CAPTURE"); filename != "" {
		data, e := json.Marshal(map[string]any{"ways": g.SortedWays(), "intersections": g.SortedIntersections(), "driving_side": g.DrivingSide, "simulation": g.Simulation})
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filename, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	bad := 0
	for _, n := range g.Intersections {
		if n.Region == nil || len(n.Region.Triangles) == 0 {
			continue
		}
		for _, v := range n.Region.Vertices {
			q := n.Region.Surface.Coordinates(v)
			if v.Sub(n.Region.Surface.Point(q.X, q.Y)).Length() > 1e-7 {
				t.Fatalf("mesh source mismatch: %s", n.ID)
			}
		}
		for _, c := range n.SpatialConnections {
			for i := 1; i < len(c.Path.Curves); i++ {
				p, d, dd := c.Path.Curves[i-1].Eval(1)
				q, e, ee := c.Path.Curves[i].Eval(0)
				if p.Sub(q).Length() > 1e-7 || d.Sub(e).Length() > 1e-7 || dd.Sub(ee).Length() > 1e-6 {
					t.Fatalf("non-C2 connector %s: %s -> %s", n.ID, c.FromWay, c.ToWay)
				}
			}
			for _, p := range c.Path.Samples {
				if z, ok := n.Region.HeightAt(p.Position); !ok || math.Abs(z-p.Position.Z) > 1e-7 {
					bad++
					t.Errorf("outside %s %s/%s lane %d/%d", n.ID, c.FromWay, c.ToWay, c.FromLane, c.ToLane)
					break
				}
			}
		}
	}
	if bad > 0 {
		t.Fatalf("%d uncovered lane paths", bad)
	}
}
