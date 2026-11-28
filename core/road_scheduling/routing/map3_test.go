package routing

import (
	"testing"
	roadapi "traffic/api/road"
	model "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
)

func TestMap3StackHierarchyExpansion(t *testing.T) {
	c, e := roadapi.LoadConfig("../../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	p := NewPlanner(g)
	for _, r := range g.Interchanges[0].Routes {
		first, last := g.Ways[r.WayIDs[0]], g.Ways[r.WayIDs[len(r.WayIDs)-1]]
		a, b := g.Incoming[first.From][0], g.Outgoing[last.To][0]
		req := Request{Start: a.ID, Finish: b.ID, StartLane: -1, CanChange: func(*model.Way, int, int, bool) bool { return true }}
		result, ok := p.Route(req)
		if !ok || len(result.Legs) == 0 {
			t.Fatal("missing expanded stack path", r.Origin, r.Destination)
		}
		checkRoute(t, p, req, result)
	}
}
