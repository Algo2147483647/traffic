package app

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"testing"
	roadapi "traffic/api/road"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/network"
	native "traffic/experiments/road"
)

func TestNativeProfilesRuntime(t *testing.T) {
	city, err := roadapi.LoadConfig("../testdata/legacy_maps/Map2/road.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../testdata/legacy_maps/Map2/interchange-design.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Cloverleaf map[string]float64 `json:"cloverleaf"`
		Trumpet    map[string]float64 `json:"trumpet"`
	}
	if err = json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	profiles := map[string]map[string]float64{"cloverleaf": source.Cloverleaf, "trumpet": source.Trumpet}
	profiles["trumpet"]["lane_width"] = profiles["cloverleaf"]["lane_width"]
	profiles["trumpet"]["deck_height"] = profiles["cloverleaf"]["deck_height"]

	plan := network.Plan{Schema: network.Schema}
	for groupID, g := range city.Interchanges {
		params := map[string]float64{}
		for k, v := range profiles[g.Type] {
			params[k] = v
		}
		params["rotation_radians"] = map[string]float64{"N": 0, "S": math.Pi, "W": -math.Pi / 2, "E": math.Pi / 2}[groupID]
		spec := network.Facility{Design: contract.Input{ID: groupID, Type: g.Type, Center: g.Center, Conditions: legacyFixtureConditions(params)}}
		members := map[string]bool{}
		for nodeID, n := range city.Intersections {
			if n.Interchange == groupID {
				members[nodeID] = true
				spec.ReplaceNodes = append(spec.ReplaceNodes, nodeID)
			}
		}
		for _, w := range city.Ways {
			if members[w.From] && members[w.To] {
				spec.ReplaceWays = append(spec.ReplaceWays, w.ID)
			} else if members[w.From] || members[w.To] {
				spec.BoundaryWays = append(spec.BoundaryWays, w.ID)
			}
		}
		raw, _ := json.Marshal(spec)
		plan.Steps = append(plan.Steps, network.Step{ID: groupID, Capability: "interchange", Input: raw})
	}
	data, _ = json.Marshal(plan)
	actual, err := generateRoadDesign(context.Background(), data, city, native.NewDesign())
	if err != nil {
		t.Fatal(err)
	}
	graph, err := roadapi.BuildGraph(actual)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, w := range graph.Ways {
		if graph.Intersections[w.From].Interchange != "" && graph.Intersections[w.From].Interchange == graph.Intersections[w.To].Interchange && len(w.Spatial.Samples) >= 2 {
			count++
		}
	}
	if count != 112 {
		t.Fatalf("native roads %d, want 112", count)
	}
	var spec network.Facility
	rawSpec, _ := json.Marshal(plan.Steps[1].Input)
	json.Unmarshal(rawSpec, &spec)
	spec.Design.Constraints.MaxGrade = .001
	plan.Steps[1].Input = spec
	data, _ = json.Marshal(plan)
	if _, err = generateRoadDesign(context.Background(), data, city, native.NewDesign()); err == nil {
		t.Fatal("ignored facility constraint")
	}
}
