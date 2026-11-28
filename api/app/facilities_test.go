package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
)

func TestFacilityCacheRevisionAndLoadDedup(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "renamed-city")
	os.Mkdir(dir, 0700)
	source := "../../public/example/Map3"
	for _, name := range []string{"road.json", "metro.json", "communications.json", "generation.json", "preset.json"} {
		b, e := os.ReadFile(filepath.Join(source, name))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	loader := NewFacilityLoader()
	reads := map[string]int{}
	loader.readFile = func(p string) ([]byte, error) { reads[p]++; return os.ReadFile(p) }
	path := filepath.Join(dir, "road.json")
	first, e := loader.Load(path)
	if e != nil {
		t.Fatal(e)
	}
	again, e := loader.Load(path)
	if e != nil || again != first {
		t.Fatal("missed cached graph", e)
	}
	if _, e = roadapi.LoadPresetDirectoryUsing(filepath.Dir(dir), func(p string) (road.CityConfig, error) {
		if p != path {
			return road.CityConfig{}, nil
		}
		return loader.Config(p)
	}); e != nil {
		t.Fatal(e)
	}
	for p, count := range reads {
		if count != 1 {
			t.Fatalf("duplicate load %s: %d", p, count)
		}
	}
	same, e := loader.Reload(path)
	if e != nil || same != first {
		t.Fatal("unchanged refresh rebuilt graph", e)
	}
	data, e := os.ReadFile(filepath.Join(dir, "generation.json"))
	if e != nil {
		t.Fatal(e)
	}
	var params map[string]any
	if e = json.Unmarshal(data, &params); e != nil {
		t.Fatal(e)
	}
	params["steps"].([]any)[0].(map[string]any)["input"].(map[string]any)["design"].(map[string]any)["parameters"].(map[string]any)["turn_station_m"] = 360.
	data, _ = json.Marshal(params)
	os.WriteFile(filepath.Join(dir, "generation.json"), data, 0600)
	changed, e := loader.Reload(path)
	if e != nil {
		t.Fatal(e)
	}
	if changed == first || changed.TopologyVersion() == first.TopologyVersion() {
		t.Fatal("parameter change did not invalidate")
	}
	if changed.Intersections["S0_through_in"].Position.X != -360 {
		t.Fatal("generator used stale parameters")
	}
	if first.Intersections["S0_through_in"].Position.X != -350 {
		t.Fatal("old graph mutated")
	}
	// Formatting-only edits retain the compiled revision.
	var formatted any
	json.Unmarshal(data, &formatted)
	data, _ = json.MarshalIndent(formatted, "", "  ")
	os.WriteFile(filepath.Join(dir, "generation.json"), data, 0600)
	same, e = loader.Reload(path)
	if e != nil || same != changed {
		t.Fatal("formatting invalidated graph", e)
	}
	// Metro service assumptions are dependencies of the static journey graph too.
	metroPath := filepath.Join(dir, "metro.json")
	metroData, _ := os.ReadFile(metroPath)
	var metroConfig map[string]any
	json.Unmarshal(metroData, &metroConfig)
	metroConfig["defaults"].(map[string]any)["headway_s"] = 240.
	metroData, _ = json.Marshal(metroConfig)
	os.WriteFile(metroPath, metroData, 0600)
	metroChanged, e := loader.Reload(path)
	if e != nil {
		t.Fatal(e)
	}
	if metroChanged == changed || metroChanged.Metro.Defaults.Headway != 240 || changed.Metro.Defaults.Headway == 240 {
		t.Fatal("dependency refresh or isolation failed")
	}
	changed = metroChanged
	os.WriteFile(filepath.Join(dir, "generation.json"), []byte("invalid"), 0600)
	if _, e = loader.Reload(path); e == nil {
		t.Fatal("invalid update accepted")
	}
	same, e = loader.Load(path)
	if e != nil || same != changed {
		t.Fatal("failed refresh discarded good revision", e)
	}
}
