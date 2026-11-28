package interchange

import (
	"testing"
	roadapi "traffic/api/road"
	roadcompile "traffic/core/infrastructure/road/compile"
)

func TestMacroPorts(t *testing.T) {
	c, e := roadapi.LoadConfig("../../../testdata/legacy_maps/Map2/road.json")
	if e != nil {
		t.Fatal(e)
	}
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	nodes := Build(g)
	if len(nodes) != 5 {
		t.Fatal("macro graph missing interchanges")
	}
	for _, n := range nodes {
		expected := 6
		if n.ID == "C" {
			expected = 8
		}
		if len(n.Ports) != expected || len(n.InternalWays) == 0 {
			t.Fatal("missing directional ports", n.ID, len(n.Ports))
		}
	}
}
