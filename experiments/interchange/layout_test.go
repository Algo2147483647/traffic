package interchange

import (
	"context"
	"fmt"
	"testing"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/utils/maths"
)

func TestLayoutSolverIsGenericAndReassessesReuse(t *testing.T) {
	generate := New()
	assessments := 0
	in := contract.Input{ID: "arbitrary", Type: "stack", Center: maths.Vec3{X: 1234, Y: -567, Z: 17}, Conditions: &contract.DesignConditions{ApproachReach: 1000, CarriagewayOffset: 9, LaneWidth: 3.5, SpeedLimit: 60 / 3.6, MainlineLanes: 4}, Constraints: road.SpatialConstraints{MaxGrade: .1, MinRadius: 60, MinClearance: 3.8, DeckThickness: .8}}
	in.Assess = func(out contract.Result) error { assessments++; return nil }
	a, e := generate(context.Background(), in)
	if e != nil {
		t.Fatal(e)
	}
	if a.Layout.MinRadius < 60 || a.Layout.MaxGrade > .1 || a.SolvedLayout["split_station"] >= 1000 {
		t.Fatal("invalid solution")
	}
	a.SolvedLayout["split_station"] = -1 // A caller cannot mutate the closure's memo.
	in.ID = "second"
	in.Center.X += 8000
	b, e := generate(context.Background(), in)
	if e != nil {
		t.Fatal(e)
	}
	if assessments != 2 || b.SolvedLayout["split_station"] <= 0 {
		t.Fatal("cached solution skipped reassessment or aliased output")
	}
	in.Assess = func(contract.Result) error { return fmt.Errorf("occupied envelope") }
	if _, e = generate(context.Background(), in); e == nil {
		t.Fatal("accepted an occupied envelope")
	}
}
