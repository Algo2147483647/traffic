package roadscheduling

import (
	"testing"
	model "traffic/internal/infrastructure/road"
)

func TestMap3EveryStackMovementDrivesThrough(t *testing.T) { driveMap3Group(t, "STACK") }
func TestMap3DiamondMovementsDriveThrough(t *testing.T)    { driveMap3Group(t, "DE2000") }
func driveMap3Group(t *testing.T, target string) {
	c, e := model.LoadConfig("../../example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	c.Simulation.People = 0
	c.Metro = nil
	ids := map[string]bool{}
	central := map[string]bool{}
	for _, n := range c.Intersections {
		if n.Interchange == target {
			central[n.ID] = true
		}
	}
	for _, w := range c.Ways {
		if central[w.From] || central[w.To] {
			ids[w.From] = true
			ids[w.To] = true
		}
	}
	for _, group := range c.Interchanges {
		if group.ID == target {
			c.Interchanges = []model.Interchange{group}
			break
		}
	}
	keptNodes := c.Intersections[:0]
	for _, n := range c.Intersections {
		if ids[n.ID] || n.ID == "G1000_1000" || n.ID == "G2000_1000" {
			if n.Interchange != target {
				n.Interchange = ""
				n.Traffic = model.TrafficControlConfig{}
			}
			keptNodes = append(keptNodes, n)
			ids[n.ID] = true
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
	g, e := model.BuildGraph(c)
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
