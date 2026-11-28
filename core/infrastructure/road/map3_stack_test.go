package model

import (
	"math"

	"testing"
)

func TestMap3DirectionalStackAndAccess(t *testing.T) {
	c, e := LoadConfig("../../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	g, e := BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	if len(g.Interchanges) != 13 || g.Interchanges[0].Type != "stack" || len(g.Interchanges[0].Routes) != 12 {
		t.Fatal("stack movements")
	}
	for _, r := range g.Interchanges[0].Routes {
		for i, id := range r.WayIDs {
			w := g.Ways[id]
			if w == nil || w.Role == "loop_ramp" || w.StartPosition.Z < 5 || w.EndPosition.Z < 5 {
				t.Fatal("stack geometry", id)
			}
			if i > 0 {
				a := g.Ways[r.WayIDs[i-1]]
				if a.To != w.From {
					t.Fatal("disconnected route")
				}
				found := false
				for _, p := range g.Intersections[a.To].TrafficControl.Phases {
					for _, m := range p.AllowedMovements {
						if m.FromWayID == a.ID && m.ToWayID == id && len(m.LaneConnections) > 0 {
							found = true
						}
					}
				}
				if !found {
					t.Fatal("missing lane movement", id)
				}
			}
		}
	}

	for _, group := range g.Interchanges[1:] {
		if group.Type != "diamond" || len(group.Routes) != 12 {
			t.Fatal("diamond catalogue", group.ID)
		}
		dist := math.Max(math.Abs(group.Center.X), math.Abs(group.Center.Y))
		if math.Mod(dist, 2000) != 0 {
			t.Fatal("unauthorized access", group.ID)
		}
		for _, route := range group.Routes {
			for i := 1; i < len(route.WayIDs); i++ {
				a, b := g.Ways[route.WayIDs[i-1]], g.Ways[route.WayIDs[i]]
				found := false
				for _, phase := range g.Intersections[a.To].TrafficControl.Phases {
					for _, m := range phase.AllowedMovements {
						if m.FromWayID == a.ID && m.ToWayID == b.ID && len(m.LaneConnections) > 0 {
							found = true
						}
					}
				}
				if !found {
					t.Fatal("missing diamond turn", group.ID, route.Origin, route.Destination, a.ID, b.ID)
				}
			}
		}
		terminals := 0
		ramps := 0
		for _, n := range g.Intersections {
			if n.Interchange == group.ID {
				if n.Position.Z == 0 && n.TrafficControl.Mode != "flow" {
					terminals++
					if n.TrafficControl.Mode == "flow" {
						t.Fatal("uncontrolled diamond terminal")
					}
				} else if n.TrafficControl.Mode != "flow" {
					t.Fatal("mainline signal", n.ID)
				}
			}
		}
		for _, w := range g.Ways {
			if g.Intersections[w.From].Interchange == group.ID && (w.Role == "exit_ramp" || w.Role == "entry_ramp") {
				ramps++
			}
		}
		if terminals != 2 || ramps != 4 {
			t.Fatal("incomplete diamond", group.ID, terminals, ramps)
		}
	}
	for _, w := range g.Ways {
		a, b := g.Intersections[w.From], g.Intersections[w.To]
		if (a.Position.Z == 0) != (b.Position.Z == 0) {
			if w.Role != "exit_ramp" && w.Role != "entry_ramp" {
				t.Fatal("unplanned access", w.ID)
			}
		}
	}
	if len(c.Metro.Lines) != 33 || len(c.Metro.Transfers) != 273 {
		t.Fatal("metro transfer lattice")
	}
	if c.Communications.Deployment.Pattern != "circle-close-packed" {
		t.Fatal("radio lattice")
	}
	t.Logf("Map3 %d ways, %d nodes", len(g.Ways), len(g.Intersections))
}
