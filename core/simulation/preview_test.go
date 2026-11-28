package simulation

import (
	"encoding/json"
	"reflect"
	"testing"
	roadapi "traffic/api/road"
	roadcompile "traffic/core/infrastructure/road/compile"
)

func TestInfrastructurePreviewFreezesAndResumesWorld(t *testing.T) {
	c, err := roadapi.LoadConfig("../testdata/legacy_maps/Map1/road.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Simulation.People = 8
	g, err := roadcompile.BuildGraph(c)
	if err != nil {
		t.Fatal(err)
	}
	w := New(g)
	defer w.Close()
	w.Step(.3)
	if err := w.SetMapView("preview"); err != nil {
		t.Fatal(err)
	}
	before := w.Snapshot()
	for i := 0; i < 10; i++ {
		w.Step(1)
	}
	after := w.Snapshot()
	if !after.InfrastructurePreview || after.CommunicationsEnabled || after.Communications != nil {
		t.Fatal("preview ran radio")
	}
	if before.Time != after.Time || !reflect.DeepEqual(before.People, after.People) || !reflect.DeepEqual(before.Metro, after.Metro) || !reflect.DeepEqual(before.Signals, after.Signals) || !reflect.DeepEqual(before.Taxi, after.Taxi) {
		t.Fatal("preview advanced transport")
	}
	first, _ := json.Marshal(w.TrafficInfrastructure())
	if err := w.SetMapView("invalid"); err == nil || !w.Snapshot().InfrastructurePreview {
		t.Fatal("invalid view changed execution")
	}
	if err := w.SetMapView("traffic"); err != nil {
		t.Fatal(err)
	}
	w.Step(.1)
	resumed := w.Snapshot()
	if resumed.Time <= after.Time || resumed.Time > after.Time+.101 || resumed.InfrastructurePreview || resumed.CommunicationsEnabled {
		t.Fatal("resume caught up or failed")
	}
	second, _ := json.Marshal(w.TrafficInfrastructure())
	if string(first) != string(second) {
		t.Fatal("infrastructure query depends on moving entities")
	}
}
