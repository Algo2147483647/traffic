package interchange

import (
	"context"
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
)

func nativeLegacyCity(t *testing.T) road.CityConfig {
	t.Helper()
	c, e := roadapi.LoadConfig("../../internal/testdata/legacy_maps/Map2/road.json")
	if e != nil {
		t.Fatal(e)
	}
	for _, in := range legacyInputs(t) {
		members := map[string]bool{}
		for nodeID, n := range c.Intersections {
			if n.Interchange == in.ID {
				members[nodeID] = true
			}
		}
		for _, w := range c.Ways {
			if members[w.From] != members[w.To] {
				in.BoundaryWays = append(in.BoundaryWays, w)
			}
		}
		out, e := contract.Generate(context.Background(), New(), in)
		if e != nil {
			t.Fatal(e)
		}
		nodes := junction.IntersectionConfigs{}
		for nodeID, n := range c.Intersections {
			if !members[nodeID] {
				nodes[nodeID] = n
			}
		}
		for id, node := range out.Nodes {
			nodes[id] = node
		}
		c.Intersections = nodes
		ways := []road.WayConfig{}
		for _, w := range c.Ways {
			if !(members[w.From] && members[w.To]) {
				ways = append(ways, w)
			}
		}
		c.Ways = append(ways, out.Ways...)
	}
	return c
}
func TestNativeCloverleafTrumpetNetwork(t *testing.T) {
	g, e := roadcompile.BuildGraph(nativeLegacyCity(t))
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("audit: %+v", g.SpatialAudit)
	for _, w := range g.Ways {
		if g.Intersections[w.From].Interchange != "" && g.Intersections[w.From].Interchange == g.Intersections[w.To].Interchange && len(w.Spatial.Samples) < 2 {
			t.Fatal("legacy fallback", w.ID)
		}
	}
}
