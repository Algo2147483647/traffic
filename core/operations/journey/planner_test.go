package journey

import (
	"context"
	"math"
	"testing"
	"time"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	"traffic/core/utils/maths"
	native "traffic/experiments/road"
)

func TestMap3MixedItinerary(t *testing.T) {
	c, err := roadapi.LoadConfig("../../../public/example/Map3/road.json")
	if err != nil {
		t.Fatal(err)
	}
	c.RegionGenerator = native.NewRegion()
	g, err := roadcompile.BuildGraph(c)
	if err != nil {
		t.Fatal(err)
	}
	for index, r := range []Request{{Point{-6000, -6000, 0}, Point{10240, 0, 0}}, {Point{-5000, 0, 0}, Point{5000, 0, 0}}} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		result, err := Plan(ctx, g, r)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		modes := map[string]int{}
		sum := 0.
		for i, l := range result.Legs {
			modes[l.Mode]++
			sum += l.Seconds
			if len(l.Points) < 2 {
				t.Fatal("missing geometry")
			}
			if i > 0 && maths.Distance3(result.Legs[i-1].Points[len(result.Legs[i-1].Points)-1], l.Points[0]) > 100 {
				t.Fatal("disconnected itinerary")
			}
		}
		if math.Abs(sum-result.Seconds) > 1e-6 {
			t.Fatal("cost does not sum")
		}
		t.Logf("%.1f minutes: %v", result.Seconds/60, modes)
		if index == 0 && (modes["road"] == 0 || modes["metro"] == 0 || modes["wait"] < 1) {
			t.Fatal("expected road and rail")
		}
		if index == 1 && modes["metro"] != 0 {
			t.Fatal("forced a slower metro trip")
		}
	}
	if _, err := Plan(context.Background(), g, Request{Origin: Point{X: math.NaN()}}); err == nil {
		t.Fatal("accepted NaN")
	}
}
func TestShortestUsesWholeJourneyCosts(t *testing.T) {
	n := network{}
	for i := 0; i < 4; i++ {
		n.node(Point{X: float64(i)})
	}
	n.link(0, 3, "road", "direct", 20, nil)
	n.link(0, 1, "walk", "access", 3, nil)
	n.link(1, 2, "wait", "board", 4, nil)
	n.link(2, 3, "metro", "ride", 5, nil)
	r, e := n.shortest(context.Background(), 0, 3)
	if e != nil || r.Seconds != 12 || len(r.Legs) != 3 {
		t.Fatalf("%+v %v", r, e)
	}
	n.adj[1][0].leg.Seconds = 40
	r, e = n.shortest(context.Background(), 0, 3)
	if e != nil || r.Seconds != 20 {
		t.Fatal("ignored waiting")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = n.shortest(ctx, 0, 3); e == nil {
		t.Fatal("ignored cancellation")
	}
}
