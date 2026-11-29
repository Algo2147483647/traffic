package interchange

import (
	"context"
	"fmt"
	"math"
	"testing"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/utils/maths"
)

func TestSkewStack(t *testing.T) {
	in := contract.Input{ID: "skew", Type: "stack", Conditions: &contract.DesignConditions{ApproachReach: 1000, MainlineLanes: 4, LaneWidth: 3.5, CarriagewayOffset: 9, SpeedLimit: 60 / 3.6}, Constraints: road.SpatialConstraints{MaxGrade: .1, MinRadius: 50, MinClearance: 3.8, DeckThickness: .8}, Assess: func(contract.Result) error { return nil }}
	for k, angle := range []float64{0, 65, 180, 245} {
		theta := angle * math.Pi / 180
		dir := v(math.Cos(theta), math.Sin(theta))
		normal := v(-dir.Y, dir.X)
		for _, side := range []struct {
			name     string
			distance float64
		}{{"in", -940}, {"out", 1000}} {
			pos := dir.Mul(side.distance).Add(normal.Mul(9))
			pos.Z = 5
			in.Ports = append(in.Ports, contract.SpatialPort{ID: fmt.Sprintf("S%d_%s", k, side.name), Position: pos, Forward: dir, Up: maths.Vec3{Z: 1}})
		}
	}
	out, err := New()(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Interchange.Routes) != 12 {
		t.Fatal("missing movements")
	}
	for _, w := range out.Ways {
		if w.ID == "S1_through_in__S1_through_out" {
			_, d, _ := w.Alignment[0].Eval(.5)
			if math.Abs(math.Atan2(d.Y, d.X)*180/math.Pi-65) > 1e-5 {
				t.Fatal("internal road ignored approach bearing")
			}
			return
		}
	}
	t.Fatal("missing through road")
}
func TestSkewFacilityRoads(t *testing.T) {
	for _, kind := range []string{"diamond", "cloverleaf", "trumpet"} {
		t.Run(kind, func(t *testing.T) {
			in := contract.Input{ID: "site", Type: kind, Direction: v(1, 0), Conditions: &contract.DesignConditions{ApproachReach: 1500, BranchReach: 700, MainlineLanes: 4, CollectorLanes: 2, LaneWidth: 3.5, CarriagewayOffset: 9, SpeedLimit: 60 / 3.6}, Constraints: road.SpatialConstraints{MaxGrade: .1, MinRadius: 50, MinClearance: 3.8, DeckThickness: .8}, Assess: func(contract.Result) error { return nil }}
			generate := New()
			base, err := generate(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			for id, n := range base.Nodes {
				boundary := false
				switch kind {
				case "cloverleaf":
					for k := 0; k < 4; k++ {
						for _, end := range []string{"in", "out"} {
							boundary = boundary || id == fmt.Sprintf("site_D%d_%s", k, end)
						}
					}
				case "diamond":
					for _, side := range []string{"outbound", "inbound"} {
						for _, end := range []string{"in", "out", "terminal"} {
							boundary = boundary || id == "site_"+side+"_"+end
						}
					}
				case "trumpet":
					for _, arm := range []string{"W", "E", "S"} {
						for _, end := range []string{"in", "out"} {
							boundary = boundary || id == "site_"+arm+"_"+end
						}
					}
				}
				if boundary {
					p := n.Position
					p.X += .12 * p.Y
					in.Ports = append(in.Ports, contract.SpatialPort{ID: id, PositionOnly: true, Position: p, Forward: v(1, 0), Up: maths.Vec3{Z: 1}})
				}
			}
			out, err := generate(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			if len(out.Interchange.Routes) != len(base.Interchange.Routes) {
				t.Fatal("missing routes")
			}
		})
	}
}
