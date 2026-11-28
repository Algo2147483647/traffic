package app

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
	native "traffic/experiments/interchange"
	design "traffic/experiments/road"
)

func TestMap3RuntimeGeneration(t *testing.T) {
	path := "../../public/example/Map3/road.json"
	old, err := roadapi.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	generate := native.New()
	wrapped := func(ctx context.Context, in contract.Input) (contract.Result, error) {
		calls++
		return generate(ctx, in)
	}
	city, err := composeFixture(context.Background(), path, old, wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 13 {
		t.Fatalf("expected 13 runtime calls, got %d", calls)
	}
	if _, err = roadapi.BuildGraph(city); err != nil {
		t.Fatal(err)
	}
	// Rebuilding the exported design must preserve facility topology and ports.
	if len(city.Ways) != len(old.Ways) || len(city.Intersections) != len(old.Intersections) {
		t.Fatal("facility count drift")
	}
	nodes := map[string]road.IntersectionConfig{}
	for _, n := range old.Intersections {
		nodes[n.ID] = n
	}
	for _, n := range city.Intersections {
		o, ok := nodes[n.ID]
		if !ok || n.Position.Sub(o.Position).Length() > 1e-4 || math.Abs(n.Position.Z-o.Position.Z) > 1e-8 {
			t.Fatalf("node drift %s", n.ID)
		}
	}
	ways := map[string]road.WayConfig{}
	for _, w := range old.Ways {
		ways[w.ID] = w
	}
	for _, w := range city.Ways {
		o, ok := ways[w.ID]
		if !ok || w.From != o.From || w.To != o.To || w.Lanes != o.Lanes || (len(w.Alignment) == 0 && len(w.Points) != len(o.Points)) {
			t.Fatalf("way drift %s", w.ID)
		}
		if len(w.Alignment) > 0 {
			continue
		} // Spatial stack geometry intentionally replaces the legacy XY oracle.
		for i, p := range w.Points {
			if p.Sub(o.Points[i]).Length() > 1e-4 {
				t.Fatalf("curve drift %s", w.ID)
			}
		}
	}
	// Runtime generation repairs deliberately corrupted legacy geometry.
	for i := range old.Intersections {
		if old.Intersections[i].ID == "S0_left_in" {
			old.Intersections[i].Position.X = 99999
		}
	}
	fresh, err := composeFixture(context.Background(), path, old, generate)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range fresh.Intersections {
		if n.ID == "S0_left_in" && n.Position.X == 99999 {
			t.Fatal("runtime reused stale geometry")
		}
	}
}
func TestMap3GenerationFailureIsAtomic(t *testing.T) {
	path := "../../public/example/Map3/road.json"
	city, err := roadapi.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	x := city.Intersections[0].Position
	bad := func(ctx context.Context, in contract.Input) (contract.Result, error) { return contract.Result{}, nil }
	if _, err = composeFixture(context.Background(), path, city, bad); err == nil {
		t.Fatal("accepted malformed result")
	}
	if city.Intersections[0].Position != x {
		t.Fatal("mutated input")
	}
}

func composeFixture(ctx context.Context, path string, city road.CityConfig, g contract.Generator) (road.CityConfig, error) {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "generation.json"))
	if err != nil {
		return city, err
	}
	return generateRoadDesign(ctx, data, city, design.NewDesignWith(g))
}
