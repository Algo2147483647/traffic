package road

import (
	"context"
	"encoding/json"
	"math"
	"os/exec"
	"testing"
	"time"
	processapi "traffic/api/algorithms/road"
	networkapi "traffic/api/network"
	"traffic/core/config"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	"traffic/core/infrastructure/road/geometry"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/network"
	"traffic/core/utils/maths"
)

func raw(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestDesignArbitrarySpatialGrid(t *testing.T) {
	for _, p := range []network.Grid{
		{Prefix: "town-a", Origin: maths.Vec3{X: 120, Y: -300, Z: 11}, AxisX: maths.Vec3{X: 1}, AxisY: maths.Vec3{Y: 1}, Columns: 3, Rows: 2, SpacingX: 100, SpacingY: 150, Lanes: 2, LaneWidth: 3.5, SpeedLimit: 15},
		{Prefix: "town-b", Origin: maths.Vec3{X: -700, Y: 400, Z: 19}, AxisX: maths.Vec3{Y: 1}, AxisY: maths.Vec3{X: -1}, Columns: 2, Rows: 4, SpacingX: 120, SpacingY: 100, Lanes: 1, LaneWidth: 4, SpeedLimit: 12},
	} {
		req := network.Request{City: road.CityConfig{Name: p.Prefix, Bounds: config.Bounds{MinX: -2000, MaxX: 2000, MinY: -2000, MaxY: 2000}}, Plan: network.Plan{Schema: network.Schema, Steps: []network.Step{{ID: "layout", Capability: "rectangular-grid", Input: raw(t, p)}, {ID: "compile", Capability: "spatial-roads", Input: raw(t, struct{}{})}}}}
		c, e := network.Generate(context.Background(), NewDesign(), req)
		if e != nil {
			t.Fatal(e)
		}
		if len(c.Intersections) != p.Columns*p.Rows || len(req.City.Intersections) != 0 {
			t.Fatal("grid dimensions or input isolation")
		}
		g, e := roadcompile.BuildGraph(c)
		if e != nil {
			t.Fatal(e)
		}
		if g.SpatialAudit.Ways != len(g.Ways) {
			t.Fatal("non-spatial grid")
		}
		for _, n := range c.Intersections {
			if math.Abs(n.Position.Z-p.Origin.Z) > 1e-8 {
				t.Fatal("lost spatial origin")
			}
		}
	}
}
func TestDesignUnknownAndCancelled(t *testing.T) {
	r := network.Request{City: road.CityConfig{Name: "unchanged"}, Plan: network.Plan{Schema: network.Schema, Steps: []network.Step{{ID: "a", Capability: "missing", Input: raw(t, struct{}{})}}}}
	if _, e := network.Generate(context.Background(), NewDesign(), r); e == nil {
		t.Fatal("unknown algorithm silently accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := network.Generate(ctx, NewDesign(), r); e == nil {
		t.Fatal("ignored cancellation")
	}
	if _, e := networkapi.DecodePlan([]byte(`{"runtime_interchanges":true}`)); e == nil {
		t.Fatal("legacy implicit recipe accepted")
	}
}
func TestFacilitySelectionAndTypeIndependence(t *testing.T) {
	called := false
	injected := func(ctx context.Context, in contract.Input) (contract.Result, error) {
		called = true
		if in.Type != "custom-three-arm" {
			t.Fatal("selection wrong", in.Type)
		}
		return contract.Result{GeometryVersion: "test-1", Interchange: road.Interchange{ID: in.ID, InterchangeConfig: road.InterchangeConfig{Type: in.Type, Center: in.Center}}, Nodes: junction.IntersectionConfigs{"a": {Interchange: in.ID}, "b": {Position: maths.Vec3{X: 20}, Interchange: in.ID}}, Ways: []road.WayConfig{{ID: "ab", From: "a", To: "b", Lanes: 1, LaneWidth: 3.5, Alignment: []geometry.Curve{{Controls: []maths.Vec3{{}, {X: 20}}}}}}}, nil
	}
	spec := network.Facility{Design: contract.Input{ID: "facility"}, Selection: &network.Selection{Approaches: []maths.Vec3{{X: 1}, {X: -1}, {Y: 1}}, Choices: []network.Choice{{Type: "custom-three-arm", ApproachCount: 3}, {Type: "custom-four-arm", ApproachCount: 4}}}}
	r := network.Request{Plan: network.Plan{Schema: network.Schema, Steps: []network.Step{{ID: "facility", Capability: "interchange", Input: raw(t, spec)}}}}
	c, e := network.Generate(context.Background(), NewDesignWith(injected), r)
	if e != nil {
		t.Fatal(e)
	}
	if !called || len(c.Ways) != 1 {
		t.Fatal("injected type not composed")
	}
	// Calling the same ownership-free insertion on an occupied city must fail atomically.
	r.City = c
	if _, e = network.Generate(context.Background(), NewDesignWith(injected), r); e == nil {
		t.Fatal("ownership collision accepted")
	}
	if len(c.Ways) != 1 {
		t.Fatal("input mutated")
	}
	spec.Selection.Choices = append(spec.Selection.Choices, network.Choice{Type: "ambiguous", ApproachCount: 3})
	r.City = road.CityConfig{}
	r.Plan.Steps[0].Input = raw(t, spec)
	if _, e = network.Generate(context.Background(), NewDesignWith(injected), r); e == nil {
		t.Fatal("ambiguous choice accepted")
	}
}
func TestNetworkPythonContract(t *testing.T) {
	python, e := exec.LookPath("python")
	if e != nil {
		t.Skip("Python not installed")
	}
	g, e := processapi.NewProcess([]string{python, "-c", "import json,sys; r=json.load(sys.stdin); print(json.dumps(r['city']))"}, "", 5*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	c, e := network.Generate(context.Background(), g, network.Request{City: road.CityConfig{Name: "custom"}, Plan: network.Plan{Schema: network.Schema}})
	if e != nil || c.Name != "custom" {
		t.Fatal("process contract", e)
	}
}
