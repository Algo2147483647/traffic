package interchange

import (
	"math"
	"testing"
	road "traffic/core/infrastructure/road"
	"traffic/core/utils/maths"
)

func TestCircularArcGeometry(t *testing.T) {
	for _, sweep := range []float64{math.Pi / 2, -math.Pi / 2, 1.5 * math.Pi} {
		center := v(20, 30)
		curves := circularArc(center, 80, .3, sweep, 0, 8, func(p maths.Vec3) maths.Vec3 { return p })
		for _, curve := range curves {
			for i := 0; i <= 100; i++ {
				p, d, dd := curve.Eval(float64(i) / 100)
				if math.Abs(p.XY().Sub(center).Length()-80) > 1e-10 {
					t.Fatal("arc radius changed")
				}
				if !p.Finite() || !d.Finite() || !dd.Finite() {
					t.Fatal("nonfinite derivative")
				}
			}
		}
		_, start, _ := curves[0].Eval(0)
		_, end, _ := curves[len(curves)-1].Eval(1)
		if math.Abs(start.Z) > 1e-10 || math.Abs(end.Z) > 1e-10 {
			t.Fatal("elevation endpoint not level")
		}
		if _, err := road.CompilePath3D(curves, 2); err != nil {
			t.Fatal(err)
		}
	}
}
