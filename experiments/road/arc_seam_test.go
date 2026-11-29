package road

import (
	"context"
	"math"
	"testing"
	model "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

func TestTangentArcStraightSeamPreservesGeometry(t *testing.T) {
	arc := geometry.Curve{Controls: []maths.Vec3{{X: 100}, {X: 100, Y: 100}, {Y: 100}}, Weights: []float64{1, math.Sqrt(.5), 1}}
	line := geometry.Curve{Controls: []maths.Vec3{{Y: 100}, {X: -100, Y: 100}}}
	a, e := model.CompilePath3D([]geometry.Curve{arc}, 1)
	if e != nil {
		t.Fatal(e)
	}
	b, e := model.CompilePath3D([]geometry.Curve{line}, 1)
	if e != nil {
		t.Fatal(e)
	}
	surface := func(path geometry.Path3D) []geometry.SurfaceSection {
		out := []geometry.SurfaceSection{}
		for _, p := range path.Samples {
			out = append(out, geometry.SurfaceSection{S: p.S, Edges: []maths.Vec3{p.Position.Sub(p.Lateral.Mul(2)), p.Position.Add(p.Lateral.Mul(2))}})
		}
		return out
	}
	r := junction.RegionRequest{ID: "seam", Radius: 58, Ports: []junction.RegionPort{
		{WayID: "arc", Incoming: true, Length: a.Length, Path: a, Surface: surface(a)},
		{WayID: "line", Length: b.Length, Path: b, Surface: surface(b)},
	}}
	out, e := NewRegion()(context.Background(), r)
	if e != nil {
		t.Fatal(e)
	}
	if out.Kind != "continuation" || out.Trims["arc"] != 0 || out.Trims["line"] != 0 {
		t.Fatalf("arc seam was cut: %+v", out)
	}
}
