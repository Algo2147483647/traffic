package model

import (
	"math"
	"testing"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
)

func TestSpatialArcAndLaneDistance(t *testing.T) {
	c := QuinticHermite(maths.Vec3{}, maths.Vec3{X: 120, Z: 50}, maths.Vec3{X: 120, Z: 50}, maths.Vec3{X: 120, Z: 50}, 26)
	p, e := CompilePath3D([]geometry.Curve{c}, 1)
	if e != nil {
		t.Fatal(e)
	}
	if math.Abs(p.Length-130) > 1e-8 {
		t.Fatalf("arc %v", p.Length)
	}
	for _, s := range []float64{0, 30, 65, 130} {
		q := p.Sample(s)
		if math.Abs(q.Position.Length()-s) > 1e-7 {
			t.Fatal("nonuniform arc sampling")
		}
		if math.Abs(q.Tangent.Dot(q.Lateral)) > 1e-9 || math.Abs(q.Normal.Length()-1) > 1e-9 {
			t.Fatal("invalid frame")
		}
	}
	w := Way{Lanes: 3, LaneWidth: 3.5}
	curve := QuinticHermite(maths.Vec3{}, maths.Vec3{X: 100, Y: 100, Z: 10}, maths.Vec3{X: 1}, maths.Vec3{Y: 1}, 30)
	if e := compileWaySpatial(&w, []geometry.Curve{curve}); e != nil {
		t.Fatal(e)
	}
	for lane := 0; lane < 3; lane++ {
		s := w.LaneAdvance(20, float64(lane), 50)
		if math.Abs(w.LaneDistance(20, s, float64(lane))-50) > .001 {
			t.Fatal("lane arc differs from movement")
		}
	}
	if math.Abs(w.LaneDistance(0, w.Length, 0)-w.LaneDistance(0, w.Length, 2)) < 5 {
		t.Fatal("lane lengths collapsed to centreline")
	}
}
func TestSpatialRejectsBrokenAndNonfiniteCurves(t *testing.T) {
	a := QuinticHermite(maths.Vec3{}, maths.Vec3{X: 10}, maths.Vec3{X: 1}, maths.Vec3{X: 1}, 2)
	b := QuinticHermite(maths.Vec3{X: 11}, maths.Vec3{X: 20}, maths.Vec3{X: 1}, maths.Vec3{X: 1}, 2)
	if _, e := CompilePath3D([]geometry.Curve{a, b}, 1); e == nil {
		t.Fatal("accepted position gap")
	}
	a.Controls[2].Z = math.NaN()
	if _, e := CompilePath3D([]geometry.Curve{a}, 1); e == nil {
		t.Fatal("accepted nonfinite XYZ")
	}
}
func TestSpatialConflictRespectsVerticalSeparation(t *testing.T) {
	a := []maths.Vec3{{X: -10}, {X: 10}}
	b := []maths.Vec3{{Y: -10, Z: 5}, {Y: 10, Z: 5}}
	if signals.SpatialPathsConflict(a, b, 2, 2.5) {
		t.Fatal("overpass treated as a crossing")
	}
	b[0].Z = 1
	b[1].Z = 1
	if !signals.SpatialPathsConflict(a, b, 2, 2.5) {
		t.Fatal("missed same-height conflict")
	}
}

func TestSpatialBankDoesNotAccumulateTorsion(t *testing.T) {
	curve := geometry.Curve{Controls: []maths.Vec3{{}, {X: 70}, {X: 100, Y: 100, Z: 25}, {X: 100, Y: 180, Z: 25}}, BankStart: 0, BankEnd: 0}
	p, e := CompilePath3D([]geometry.Curve{curve}, 1)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range p.Samples {
		if math.Abs(s.Lateral.Z) > 1e-9 {
			t.Fatal("uncommanded crossfall")
		}
	}
	curve.BankStart = .1
	curve.BankEnd = .2
	p, e = CompilePath3D([]geometry.Curve{curve}, 1)
	if e != nil {
		t.Fatal(e)
	}
	end := p.Samples[len(p.Samples)-1]
	if math.Abs(end.Lateral.Z-math.Sin(.2)) > 1e-9 {
		t.Fatal("explicit endpoint bank lost")
	}
}
