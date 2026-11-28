package roadscheduling

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"testing"
	roadapi "traffic/api/road"
	model "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	native "traffic/experiments/interchange"
)

func TestInterchangeRampTravel(t *testing.T) {
	c, e := roadapi.LoadConfig("../testdata/legacy_maps/Map2/road.json")
	if e != nil {
		t.Fatal(e)
	}
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	s := New(g)
	ramp, deck, slope, loop := false, false, false, false
	for i := 0; i < 8000; i++ {
		s.Step(.05)
		if i%20 == 0 {
			for _, p := range s.Snapshot().People {
				if p.Position.Z < 0 || p.Position.Z > 5 {
					t.Fatal("invalid height")
				}
				if w := g.Ways[p.WayID]; w != nil && w.Role == "loop_ramp" {
					loop = true
				}
				ramp = ramp || p.Structure == "ramp"
				deck = deck || p.Structure == "bridge"
				slope = slope || (p.Structure == "ramp" && p.Position.Z > 0 && p.Position.Z < 5)
			}
		}
	}
	if !ramp || !deck || !slope || !loop {
		t.Fatalf("ramp=%v deck=%v slope=%v loop=%v", ramp, deck, slope, loop)
	}
}

// Exercise each advertised movement independently so demand cannot hide an unused ramp.
func TestEveryInterchangeMovementDrivesThrough(t *testing.T) { driveProfileMovements(t, false) }
func TestSpatialCloverleafTrumpetMovements(t *testing.T)     { driveProfileMovements(t, true) }
func driveProfileMovements(t *testing.T, spatial bool) {
	c, e := roadapi.LoadConfig("../testdata/legacy_maps/Map2/road.json")
	if e != nil {
		t.Fatal(e)
	}
	if spatial {
		data, e := os.ReadFile("../testdata/legacy_maps/Map2/interchange-design.json")
		if e != nil {
			t.Fatal(e)
		}
		var profiles struct {
			Cloverleaf map[string]float64
			Trumpet    map[string]float64
		}
		if e = json.Unmarshal(data, &profiles); e != nil {
			t.Fatal(e)
		}
		for groupID, g := range c.Interchanges {
			params := map[string]float64{}
			source := profiles.Cloverleaf
			if g.Type == "trumpet" {
				source = profiles.Trumpet
			}
			for k, v := range source {
				params[k] = v
			}
			params["lane_width"] = profiles.Cloverleaf["lane_width"]
			params["deck_height"] = profiles.Cloverleaf["deck_height"]
			params["rotation_radians"] = map[string]float64{"N": 0, "S": math.Pi, "W": -math.Pi / 2, "E": math.Pi / 2}[groupID]
			members := map[string]bool{}
			for nodeID, n := range c.Intersections {
				if n.Interchange == groupID {
					members[nodeID] = true
				}
			}
			boundary := []model.WayConfig{}
			for _, w := range c.Ways {
				if members[w.From] != members[w.To] {
					boundary = append(boundary, w)
				}
			}
			result, e := contract.Generate(context.Background(), native.New(), contract.Input{ID: groupID, Type: g.Type, Center: g.Center, Conditions: legacyFixtureConditions(params), BoundaryWays: boundary})
			if e != nil {
				t.Fatal(e)
			}
			nodes := junction.IntersectionConfigs{}
			for nodeID, n := range c.Intersections {
				if !members[nodeID] {
					nodes[nodeID] = n
				}
			}
			for id, node := range result.Nodes {
				nodes[id] = node
			}
			c.Intersections = nodes
			ways := []model.WayConfig{}
			for _, w := range c.Ways {
				if !(members[w.From] && members[w.To]) {
					ways = append(ways, w)
				}
			}
			c.Ways = append(ways, result.Ways...)
		}
	}
	c.Simulation.People = 1
	c.Simulation.SpawnRate = 0
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	for _, group := range g.Interchanges {
		for _, route := range group.Routes {
			t.Run(group.ID+"/"+route.Origin+"_"+route.Destination, func(t *testing.T) {
				s := New(g)
				s.spawnRate = 0
				first, last := g.Ways[route.WayIDs[0]], g.Ways[route.WayIDs[len(route.WayIDs)-1]]
				lane := s.laneForMovement(first.ID, route.WayIDs[1], 1)
				p := &personState{id: 1, state: "driving", wayID: first.ID, route: route.WayIDs, lane: lane, lanePosition: float64(lane), along: 25, destinationAlong: last.Length - 30}
				p.position, p.heading = first.Sample(p.along, lane)
				p.exitPoint, _ = last.Sample(p.destinationAlong, 0)
				p.destination = p.exitPoint
				s.people = []*personState{p}
				seen := map[string]bool{}
				for step := 0; step < 12000; step++ {
					seen[p.wayID] = true
					if p.state == "walking_to_destination" || p.state == "arrived" {
						break
					}
					s.Step(.05)
				}
				for _, id := range route.WayIDs {
					if !seen[id] {
						t.Fatalf("did not traverse %s; stopped at %s: %s", id, p.wayID, p.waitingReason)
					}
				}
				if p.state != "walking_to_destination" && p.state != "arrived" {
					t.Fatalf("did not finish: %s %.1f %s", p.wayID, p.along, p.waitingReason)
				}
			})
		}
	}
}
