package roadscheduling

import (
	"testing"
	"traffic/core/config"
	model "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
)

func TestTaperMergeAndClosedLaneEntry(t *testing.T) {
	g := multiLaneGraph(t)
	w := g.Ways["AB"]
	w.CrossSections = []model.CrossSection{{S: 0, Widths: []float64{7, 7, 7}}, {S: 100, Widths: []float64{7, 7, 7}}, {S: w.Length, Widths: []float64{0, 7, 7}}}
	s := New(g)
	p := &personState{id: 1, state: "driving", wayID: w.ID, lane: 0, lanePosition: 0, along: 250, speed: 10, route: []string{w.ID}, destinationAlong: 550, destinationLane: 1}
	s.people = []*personState{p}
	if s.laneEntryAvailable(w.ID, 0, w.Length, p) {
		t.Fatal("entered vanished lane")
	}
	s.planLaneChangesLocked()
	if !p.laneChanging || p.laneChangeTo != 1 {
		t.Fatal("no advance taper merge")
	}
	// A blocked receiving lane prevents the maneuver and keeps the taper stop bound.
	p.laneChanging = false
	other := &personState{id: 2, state: "waiting", wayID: w.ID, lane: 1, lanePosition: 1, along: p.along}
	s.people = append(s.people, other)
	s.planLaneChangesLocked()
	if p.laneChanging {
		t.Fatal("unsafe forced merge")
	}
}

func TestTaperVehicleCompletesMerge(t *testing.T) {
	c := model.CityConfig{Name: "Taper", Bounds: config.Bounds{MinY: -20, MaxX: 500, MaxY: 20}, Simulation: config.SimulationConfig{People: 1, Intersection: 15, VehicleSize: 4, SafeGap: 2.5}, Intersections: []junction.IntersectionConfig{
		{ID: "A", Position: maths.Vec3{}},
		{ID: "B", Position: maths.Vec3{X: 300}, Traffic: signals.TrafficControlConfig{Mode: "flow", Connections: []signals.TrafficMovementConfig{{FromWayID: "AB", ToWayID: "BC", FromLanes: []int{1}, ToLanes: []int{0}, LaneConnections: []signals.LaneConnectionConfig{{FromLane: 1, ToLane: 0}}, Turn: "through"}}}},
		{ID: "C", Position: maths.Vec3{X: 500}},
	}, Ways: []model.WayConfig{
		{ID: "AB", From: "A", To: "B", Lanes: 2, LaneWidth: 3.5, SpeedLimit: 15, Alignment: []geometry.Curve{{Controls: []maths.Vec3{{}, {X: 300}}}}, CrossSections: []model.CrossSection{{S: 0, Widths: []float64{3.5, 3.5}}, {S: 150, Widths: []float64{3.5, 3.5}}, {S: 250, Offset: 1.75, Widths: []float64{0, 3.5}}, {S: 300, Offset: 1.75, Widths: []float64{0, 3.5}}}},
		{ID: "BC", From: "B", To: "C", Lanes: 1, LaneWidth: 3.5, SpeedLimit: 15, Alignment: []geometry.Curve{{Controls: []maths.Vec3{{X: 300, Y: 1.75}, {X: 500, Y: 1.75}}}}},
	}}
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	s := New(g)
	s.spawnRate = 0
	p := &personState{id: 1, state: "driving", wayID: "AB", route: []string{"AB", "BC"}, lane: 0, lanePosition: 0, along: 20, speed: 8, destinationAlong: 150}
	p.position, p.heading = g.Ways["AB"].Sample(p.along, 0)
	p.exitPoint, _ = g.Ways["BC"].Sample(150, 0)
	p.destination = p.exitPoint
	s.people = []*personState{p}
	merged := false
	for step := 0; step < 4000; step++ {
		s.Step(.05)
		if p.wayID == "AB" && p.lane == 1 {
			merged = true
		}
		if p.wayID == "AB" && !g.Ways["AB"].LaneOpen(p.along, p.lane) {
			t.Fatal("vehicle entered closed lane")
		}
		if p.state == "walking_to_destination" || p.state == "arrived" {
			if !merged {
				t.Fatal("did not merge")
			}
			return
		}
	}
	t.Fatalf("taper blocked: %s %.2f %s", p.wayID, p.along, p.waitingReason)
}
