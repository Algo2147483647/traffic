package algorithms

import (
	"testing"
	core "traffic/core/algorithms"
)

func TestBusinessManifestDiscovery(t *testing.T) {
	if err := LoadDirectory("../../experiments"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"python.route", "python.signal", "python.phases", "python.geometry", "python.demand", "python.supply", "python.motion", "python.metro"} {
		if _, ok := core.Lookup(id); !ok {
			t.Fatalf("missing %s", id)
		}
	}
	if _, ok := core.Lookup("experimental.wait_balanced"); ok {
		t.Fatal("loaded dispatch with wrong protocol")
	}
}
