package journey

import (
	"context"
	"sync"
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	native "traffic/experiments/road"
)

func TestStaticCacheConcurrentRequestIsolation(t *testing.T) {
	c, e := roadapi.LoadConfig("../../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	c.RegionGenerator = native.NewRegion()
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	first, e := road.Derived(ctx, g, "static-journey-v1", func(ctx context.Context) (*prepared, error) { return prepare(ctx, g, nil) })
	if e != nil {
		t.Fatal(e)
	}
	r := Request{Origin: Point{-5000, 0, 0}, Destination: Point{5000, 0, 0}}
	baseline, e := Plan(ctx, g, r)
	if e != nil {
		t.Fatal(e)
	}
	cost := baseline.Seconds
	if len(baseline.Legs) > 0 {
		baseline.Legs[0].Points[0].X = 1e9
	}
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, e := Plan(ctx, g, r)
			if e != nil || result.Seconds != cost {
				t.Error("query drift", e)
			}
			for _, leg := range result.Legs {
				for _, p := range leg.Points {
					if p.X == 1e9 {
						t.Error("result mutated static cache")
					}
				}
			}
		}()
	}
	wg.Wait()
	second, _ := road.Derived(ctx, g, "static-journey-v1", func(context.Context) (*prepared, error) { t.Fatal("rebuilt static network"); return nil, nil })
	if first != second {
		t.Fatal("cache identity changed")
	}
	if first.n.nodes[0] != (Point{}) || first.n.nodes[1] != (Point{}) {
		t.Fatal("endpoint leaked into cache")
	}
	g2, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	if g2 == g {
		t.Fatal("new graph reused version")
	}
	fresh, e := road.Derived(ctx, g2, "static-journey-v1", func(ctx context.Context) (*prepared, error) { return prepare(ctx, g2, nil) })
	if e != nil || fresh == first {
		t.Fatal("new revision reused stale network", e)
	}
}
