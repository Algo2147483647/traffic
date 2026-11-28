package metroscheduling

import (
	"math"
	"testing"
	metroapi "traffic/api/metro"
	protocol "traffic/api/protocol/config"
	track "traffic/core/infrastructure/metro"
	"traffic/core/utils/clone"
)

func TestVec3MetroPlacement(t *testing.T) {
	l, err := metroapi.LoadLayout("../../public/example/Map3/metro.json")
	if err != nil {
		t.Fatal(err)
	}
	before := clone.Value(l.Lines[0])
	r := NewNetwork(l, l.Defaults)
	c := l.Defaults
	c.LineLayers = map[string]int{"0": -9}
	if err := r.Configure(c); err != nil {
		t.Fatal(err)
	}
	for i, p := range before.Route {
		if r.lines[0].spec.Route[i] != p {
			t.Fatal("Layer changed geometry")
		}
	}
	delta := Point{X: 2, Y: 3, Z: -7}
	c.LinePositions = map[string]Point{"0": before.Route[0].Add(delta)}
	if err := r.Configure(c); err != nil {
		t.Fatal(err)
	}
	for i, p := range before.Route {
		if r.lines[0].spec.Route[i] != p.Add(delta) {
			t.Fatal("XYZ translation lost")
		}
	}
	for i, p := range before.Route {
		if l.Lines[0].Route[i] != p {
			t.Fatal("runtime mutated shared layout")
		}
	}
	c.LinePositions["0"] = Point{Z: math.NaN()}
	if protocol.ValidateMetroConfig(c) == nil {
		t.Fatal("boundary accepted nonfinite XYZ")
	}
}
func TestVec3MetroSampling(t *testing.T) {
	points := []Point{{}, {X: 3, Z: 4}}
	p := track.SamplePose(points, track.Chain(points), 2.5)
	if p.Position != (Point{X: 1.5, Z: 2}) {
		t.Fatalf("XYZ interpolation: %+v", p)
	}
}
