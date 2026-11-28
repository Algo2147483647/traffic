package model

import (
	"math"
	"testing"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

func TestVariableCrossSectionSurfaceAndArc(t *testing.T) {
	w := Way{Lanes: 2, LaneWidth: 3.5, CrossSections: []CrossSection{{S: 0, Widths: []float64{3.5, 3.5}}, {S: 50, Widths: []float64{3.5, 3.5}}, {S: 100, Widths: []float64{0, 3.5}}}}
	c := geometry.Curve{Controls: []maths.Vec3{{}, {X: 100}}, BankStart: .1, BankEnd: .1}
	if e := compileWaySpatial(&w, []geometry.Curve{c}); e != nil {
		t.Fatal(e)
	}
	if len(w.Surface) < 50 {
		t.Fatal("taper not sampled")
	}
	for _, section := range w.Surface {
		for lane := 0; lane < 2; lane++ {
			center := section.Edges[lane].Add(section.Edges[lane+1]).Mul(.5)
			if center.Sub(w.Sample3D(section.S, float64(lane)).Position).Length() > 1e-8 {
				t.Fatal("surface/lane mismatch")
			}
		}
	}
	if w.LaneOpen(100, 0) || !w.LaneOpen(100, 1) {
		t.Fatal("closed lane exposed")
	}
	if end := w.LaneEnd(0, 0); end <= 50 || end >= 100 {
		t.Fatal("invalid taper stopping boundary", end)
	}
	end := w.LaneAdvance(10, 1, 60)
	if math.Abs(w.LaneDistance(10, end, 1)-60) > .001 {
		t.Fatal("taper arc drift")
	}
	if math.Abs(w.Sample3D(75, 1).Tangent.Y) < 1e-5 {
		t.Fatal("taper tangent still uses reference line")
	}
	// Widening is the reverse geometry; the new lane cannot be entered before opening.
	w.CrossSections = []CrossSection{{S: 0, Widths: []float64{0, 3.5}}, {S: 100, Widths: []float64{3.5, 3.5}}}
	if e := compileWaySpatial(&w, []geometry.Curve{c}); e != nil {
		t.Fatal(e)
	}
	if w.LaneOpen(0, 0) || !w.LaneOpen(100, 0) {
		t.Fatal("lane birth invalid")
	}
	w.CrossSections[1].S = 99
	if e := compileWaySpatial(&w, []geometry.Curve{c}); e == nil {
		t.Fatal("incomplete profile accepted")
	}
}
