package app

import (
	"encoding/json"
	"os"
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
)

func TestSpatialCityJSON(t *testing.T) {
	data, e := os.ReadFile("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	var c road.CityConfig
	if e = json.Unmarshal(data, &c); e != nil {
		t.Fatal(e)
	}
	if c.SchemaVersion != road.SpatialSchema {
		t.Fatal("not a spatial document")
	}
	g, e := NewFacilityLoader().Load("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	if g.SpatialAudit.Ways != len(g.Ways) {
		t.Fatalf("native %d / %d", g.SpatialAudit.Ways, len(g.Ways))
	}
	round, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	var restored roadapi.CityDocument
	if e = json.Unmarshal(round, &restored); e != nil {
		t.Fatal(e)
	}
	for i, n := range c.Intersections {
		if n.Position != restored.Intersections[i].Position || n.Position.Z != restored.Intersections[i].Position.Z {
			t.Fatal("XYZ roundtrip drift")
		}
	}
	var doc map[string]any
	json.Unmarshal(data, &doc)
	nodes := doc["intersections"].(map[string]any)
	position := nodes[c.Intersections[0].ID].(map[string]any)["position"].(map[string]any)
	delete(position, "z")
	bad, _ := json.Marshal(doc)
	if json.Unmarshal(bad, &restored) == nil {
		t.Fatal("missing Z accepted")
	}
	json.Unmarshal(data, &doc)
	ways := doc["ways"].([]any)
	delete(ways[0].(map[string]any), "alignment_3d")
	bad, _ = json.Marshal(doc)
	if json.Unmarshal(bad, &restored) == nil {
		t.Fatal("2D fallback accepted")
	}
}
