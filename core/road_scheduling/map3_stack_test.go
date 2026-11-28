package roadscheduling

import (
	"context"
	"testing"
	roadapi "traffic/api/road"
	model "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
	native "traffic/experiments/interchange"
)

func TestMap3EveryStackMovementDrivesThrough(t *testing.T)      { driveMap3Group(t, "STACK") }
func TestMap3DiamondMovementsDriveThrough(t *testing.T)         { driveMap3Group(t, "DE2000") }
func TestSpatialStackEveryMovementDrivesThrough(t *testing.T)   { driveMap3Group(t, "STACK", true) }
func TestSpatialDiamondEveryMovementDrivesThrough(t *testing.T) { driveMap3Group(t, "DE2000", true) }
func driveMap3Group(t *testing.T, target string, spatial ...bool) {
	c, e := roadapi.LoadConfig("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(spatial) > 0 && spatial[0] {
		members := map[string]bool{}
		for nodeID, n := range c.Intersections {
			if n.Interchange == target {
				members[nodeID] = true
			}
		}
		boundary := []model.WayConfig{}
		for _, w := range c.Ways {
			if members[w.From] != members[w.To] {
				boundary = append(boundary, w)
			}
		}
		in := contract.Input{ID: target, Type: "stack", Conditions: legacyFixtureConditions(map[string]float64{"portal_m": 850, "turn_station_m": 350, "right_station_m": 550, "carriageway_offset_m": 9, "deck_spacing_m": 5, "sample_spacing_m": 10, "lane_width_m": 3.5, "speed_limit_kmh": 60}), BoundaryWays: boundary}
		if target != "STACK" {
			in.Type = "diamond"
			in.Center = maths.Vec3{X: 2000}
			in.Direction = maths.Vec3{X: 1}
			in.Conditions = legacyFixtureConditions(map[string]float64{"portal_m": 400, "split_m": 280, "carriageway_offset_m": 9, "terminal_offset_m": 100, "deck_height_m": 5, "lane_width_m": 3.5, "speed_limit_kmh": 60})
		}
		result, err := contract.Generate(context.Background(), native.New(), in)
		if err != nil {
			t.Fatal(err)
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
			if !(members[w.From] && members[w.To]) || (target != "STACK" && w.Role == "") {
				ways = append(ways, w)
			}
		}
		c.Ways = append(ways, result.Ways...)
	}
	c.Simulation.People = 0
	ids := map[string]bool{}
	central := map[string]bool{}
	for nodeID, n := range c.Intersections {
		if n.Interchange == target {
			central[nodeID] = true
		}
	}
	for _, w := range c.Ways {
		if central[w.From] || central[w.To] {
			ids[w.From] = true
			ids[w.To] = true
		}
	}
	for groupID, group := range c.Interchanges {
		if groupID == target {
			c.Interchanges = map[string]model.InterchangeConfig{groupID: group}
			break
		}
	}
	keptNodes := junction.IntersectionConfigs{}
	for nodeID, n := range c.Intersections {
		if ids[nodeID] || nodeID == "G1000_1000" || nodeID == "G2000_1000" {
			if n.Interchange != target {
				n.Interchange = ""
				n.Traffic = signals.TrafficControlConfig{}
			}
			keptNodes[nodeID] = n
			ids[nodeID] = true
		}
	}
	c.Intersections = keptNodes
	keptWays := c.Ways[:0]
	for _, w := range c.Ways {
		if ids[w.From] && ids[w.To] {
			keptWays = append(keptWays, w)
		}
	}
	c.Ways = keptWays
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
