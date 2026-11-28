package interchange

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
)

func legacyInputs(t *testing.T) []contract.Input {
	t.Helper()
	data, e := os.ReadFile("../../internal/testdata/legacy_maps/Map2/interchange-design.json")
	if e != nil {
		t.Fatal(e)
	}
	var profiles struct {
		Cloverleaf map[string]float64 `json:"cloverleaf"`
		Trumpet    map[string]float64 `json:"trumpet"`
	}
	if e = json.Unmarshal(data, &profiles); e != nil {
		t.Fatal(e)
	}
	out := []contract.Input{{ID: "C", Type: "cloverleaf", Center: maths.Vec3{X: 3000, Y: 3000}, Conditions: legacyFixtureConditions(profiles.Cloverleaf)}}
	for _, item := range []struct {
		id          string
		x, y, angle float64
	}{{"N", 3000, 600, 0}, {"S", 3000, 5400, math.Pi}, {"W", 600, 3000, -math.Pi / 2}, {"E", 5400, 3000, math.Pi / 2}} {
		p := map[string]float64{}
		for k, v := range profiles.Trumpet {
			p[k] = v
		}
		p["rotation_radians"] = item.angle
		p["lane_width"] = profiles.Cloverleaf["lane_width"]
		p["deck_height"] = profiles.Cloverleaf["deck_height"]
		out = append(out, contract.Input{ID: item.id, Type: "trumpet", Center: maths.Vec3{X: item.x, Y: item.y}, Conditions: legacyFixtureConditions(p)})
	}
	return out
}
func TestNativeTopologyParity(t *testing.T) {
	city, e := roadapi.LoadConfig("../../internal/testdata/legacy_maps/Map2/road.json")
	if e != nil {
		t.Fatal(e)
	}
	nodes := map[string]junction.IntersectionConfig{}
	ways := map[string]road.WayConfig{}
	groups := map[string]road.Interchange{}
	for _, n := range city.Intersections {
		nodes[n.ID] = n
	}
	for _, w := range city.Ways {
		ways[w.ID] = w
	}
	for _, g := range city.Interchanges {
		groups[g.ID] = g
	}
	for _, in := range legacyInputs(t) {
		t.Run(in.ID, func(t *testing.T) {
			for _, w := range city.Ways {
				a, b := nodes[w.From].Interchange == in.ID, nodes[w.To].Interchange == in.ID
				if a != b {
					in.BoundaryWays = append(in.BoundaryWays, w)
				}
			}
			out, err := contract.Generate(context.Background(), New(), in)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(out.Interchange.Routes, groups[in.ID].Routes) {
				t.Fatal("routes differ from Python fixture")
			}
			wantNodes, wantWays := 0, 0
			for _, n := range nodes {
				if n.Interchange == in.ID {
					wantNodes++
				}
			}
			for _, w := range ways {
				if nodes[w.From].Interchange == in.ID && nodes[w.To].Interchange == in.ID {
					wantWays++
				}
			}
			if len(out.Nodes) != wantNodes || len(out.Ways) != wantWays {
				t.Fatal("facility count mismatch")
			}
			for _, n := range out.Nodes {
				o := nodes[n.ID]
				if n.Position.Sub(o.Position).Length() > 1e-5 || n.Position.Z != o.Position.Z {
					t.Fatalf("node mismatch %s", n.ID)
				}
				movements := func(cs []signals.TrafficMovementConfig) map[string][]signals.LaneConnectionConfig {
					m := map[string][]signals.LaneConnectionConfig{}
					for _, c := range cs {
						m[c.FromWayID+"/"+c.ToWayID] = c.LaneConnections
					}
					return m
				}
				if !reflect.DeepEqual(movements(n.Traffic.Connections), movements(o.Traffic.Connections)) {
					t.Fatalf("lane connection mismatch %s", n.ID)
				}
			}
			for _, w := range out.Ways {
				o := ways[w.ID]
				if w.From != o.From || w.To != o.To || w.Lanes != o.Lanes || w.LaneWidth != o.LaneWidth || w.Structure != o.Structure || w.Role != o.Role || math.Abs(math.Min(w.SpeedLimit, 60/3.6)-o.SpeedLimit) > 1e-6 {
					t.Fatalf("way mismatch %s", w.ID)
				}
				if len(w.Alignment) == 0 {
					t.Fatalf("not native spatial geometry: %s", w.ID)
				}
				if _, e := road.CompilePath3D(w.Alignment, 2); e != nil {
					t.Fatalf("%s: %v", w.ID, e)
				}
			}
		})
	}
}
func TestLegacyConstraints(t *testing.T) {
	inputs := legacyInputs(t)
	inputs[0].Conditions.ApproachReach = 1
	if _, e := contract.Generate(context.Background(), New(), inputs[0]); e == nil {
		t.Fatal("accepted overlapping ramps")
	}
	inputs = legacyInputs(t)
	inputs[1].Conditions.BranchReach = 1
	if _, e := contract.Generate(context.Background(), New(), inputs[1]); e == nil {
		t.Fatal("accepted invalid branch stations")
	}
	inputs = legacyInputs(t)
	inputs[0].Conditions.LaneWidth = 0
	if _, e := contract.Generate(context.Background(), New(), inputs[0]); e == nil {
		t.Fatal("accepted unbounded sampling")
	}
}
func TestSpatialArcJets(t *testing.T) {
	curves := spatialArc(v(77, 77), 55, -math.Pi/2, 1.5*math.Pi, 5, 0, func(p maths.Vec3) maths.Vec3 { return p })
	path, e := road.CompilePath3D(curves, 1)
	if e != nil {
		t.Fatal(e)
	}
	if path.Length <= 55*1.5*math.Pi {
		t.Fatal("lost spatial arc length")
	}
	for i := 1; i < len(curves); i++ {
		a, da, aa := curves[i-1].Eval(1)
		b, db, ab := curves[i].Eval(0)
		if a.Sub(b).Length() > 1e-7 || da.Sub(db).Length() > 1e-7 || aa.Sub(ab).Length() > 1e-6 {
			t.Fatal("arc not C2 continuous")
		}
	}
}

func TestSpatialCenterElevation(t *testing.T) {
	in := legacyInputs(t)[0]
	a, err := contract.Generate(context.Background(), New(), in)
	if err != nil {
		t.Fatal(err)
	}
	in.Center.Z = 17
	b, err := contract.Generate(context.Background(), New(), in)
	if err != nil {
		t.Fatal(err)
	}
	for i, n := range a.Nodes {
		if math.Abs(b.Nodes[i].Position.Z-n.Position.Z-17) > 1e-9 {
			t.Fatal("center Z ignored")
		}
	}
	for i, w := range a.Ways {
		for j, c := range w.Alignment {
			for k, p := range c.Controls {
				if math.Abs(b.Ways[i].Alignment[j].Controls[k].Z-p.Z-17) > 1e-9 {
					t.Fatal("curve height not translated")
				}
			}
		}
	}
}
