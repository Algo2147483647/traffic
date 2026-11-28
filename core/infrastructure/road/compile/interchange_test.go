package compile

import (
	"math"
	"testing"
	. "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils"
	"traffic/core/utils/maths"
)

func TestFourCellInterchanges(t *testing.T) {
	c, err := LoadConfig("../../../testdata/legacy_maps/Map2/road.json")
	if err != nil {
		t.Fatal(err)
	}
	g, err := BuildGraph(c)
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string]bool{}
	bridges, ramps := 0, 0
	for _, n := range g.Intersections {
		if n.Interchange != "" {
			groups[n.Interchange] = true
		}
		if n.TrafficControl.Mode == "flow" {
			for _, at := range []float64{0, 3599, 3600, 7201} {
				if n.TrafficControl.Active(at).Stage != "green" {
					t.Fatal("flow node receives red", n.ID)
				}
			}
		}
	}
	for _, w := range g.Ways {
		if w.Structure == "bridge" {
			bridges++
			if w.StartPosition.Z != 5 || w.EndPosition.Z != 5 {
				t.Fatal("invalid deck")
			}
		}
		if w.Structure == "ramp" {
			ramps++
			if d := math.Abs(w.StartPosition.Z - w.EndPosition.Z); d != 5 && !(d == 0 && w.Role == "right_ramp") {
				t.Fatal("invalid ramp")
			}
		}
	}
	if len(groups) != 5 || bridges < 10 || ramps < 16 {
		t.Fatalf("groups=%d bridges=%d ramps=%d", len(groups), bridges, ramps)
	}
	// Full lane-valid reachability: every directed road can reach every other.
	for _, a := range g.SortedWays() {
		for _, b := range g.SortedWays() {
			if _, ok := g.RouteBetweenWays(a.ID, b.ID, true); !ok {
				t.Fatalf("no route %s -> %s", a.ID, b.ID)
			}
		}
	}
	// Pedestrian access cannot originate on the bridge above the ground road.
	if p := g.NearestLane(maths.Vec3{X: 3000, Y: 3020}); p.Way == nil || p.Way.Structure != "ground" {
		t.Fatal("pedestrian access uses elevated road")
	}
}
func TestVec3DefinesRoadGeometry(t *testing.T) {
	a, b := maths.Vec3{Z: 7}, maths.Vec3{X: 100, Z: 12}
	cfg := CityConfig{DrivingSide: DrivingSideRight}
	graph := &Graph{Ways: map[string]*Way{}, Intersections: map[string]*junction.Intersection{
		"a": {IntersectionConfig: junction.IntersectionConfig{ID: "a", Position: a}}, "b": {IntersectionConfig: junction.IntersectionConfig{ID: "b", Position: b}},
	}}
	way, err := compileGraphWay(graph, cfg, WayConfig{ID: "ab", From: "a", To: "b", Alignment: []geometry.Curve{{Controls: []maths.Vec3{a, b}}}, Lanes: 1, LaneWidth: 3.5, Structure: "ground"}, map[utils.DirectedPair]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if way.Spatial.Samples[0].Position != a || way.Spatial.Samples[len(way.Spatial.Samples)-1].Position != b {
		t.Fatal("XYZ changed by metadata")
	}
	q := way.Project(maths.Vec3{X: 50, Z: 9.5})
	if q.Distance > 1e-8 {
		t.Fatal("projection lost Z")
	}
}

func TestTrumpetTopology(t *testing.T) {
	c, e := LoadConfig("../../../testdata/legacy_maps/Map2/road.json")
	if e != nil {
		t.Fatal(e)
	}
	g, e := BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, group := range g.Interchanges {
		if group.Type != "trumpet" {
			continue
		}
		count++
		if len(group.Routes) != 6 {
			t.Fatal("trumpet needs six movements", group.ID)
		}
		roles := map[string]int{}
		for _, w := range g.Ways {
			if g.Intersections[w.From].Interchange == group.ID && g.Intersections[w.To].Interchange == group.ID {
				roles[w.Role]++
			}
		}
		if roles["loop_ramp"] != 1 || roles["semi_direct_ramp"] != 1 || roles["right_ramp"] != 2 {
			t.Fatal("invalid trumpet", group.ID, roles)
		}
		for _, r := range group.Routes {
			for i, id := range r.WayIDs {
				w := g.Ways[id]
				if i > 0 {
					a := g.Ways[r.WayIDs[i-1]]
					if a.To != w.From {
						t.Fatal("broken route", group.ID)
					}
					if g.Intersections[w.From].TrafficControl.Mode != "flow" {
						t.Fatal("signal in trumpet", group.ID)
					}
				}
			}
		}
	}
	if count != 4 {
		t.Fatal("expected four trumpets", count)
	}
	if g.WorldUnitsPerKM != 1000 {
		t.Fatal("missing map scale")
	}
	c.WorldUnitsPerKM = -1
	if _, e = BuildGraph(c); e == nil {
		t.Fatal("invalid map scale accepted")
	}
}
