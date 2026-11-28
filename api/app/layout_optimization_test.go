package app

import (
	"context"
	"testing"
	roadapi "traffic/api/road"
	contract "traffic/core/infrastructure/road/interchange"
	native "traffic/experiments/interchange"
)

func TestCompactLayoutConditions(t *testing.T) {
	path := "../../public/example/Map3/road.json"
	old, err := roadapi.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	generate := native.New()
	calls := 0
	wrapped := func(ctx context.Context, in contract.Input) (contract.Result, error) {
		if in.Conditions == nil {
			t.Fatal("layout controls leaked into design input")
		}
		out, e := generate(ctx, in)
		if e != nil {
			return out, e
		}
		calls++
		baseline := contract.Result{}
		members := map[string]bool{}
		for _, n := range old.Intersections {
			if n.Interchange == in.ID {
				members[n.ID] = true
			}
		}
		for _, w := range old.Ways {
			if members[w.From] && members[w.To] {
				baseline.Ways = append(baseline.Ways, w)
			}
		}
		before := native.MeasureLayout(baseline)
		t.Logf("%s: area %.0f -> %.0f m2, ramps %.0f -> %.0f m, max grade %.4f min radius %.1f candidates %d", in.ID, before.EnvelopeArea, out.Layout.EnvelopeArea, before.RampLength, out.Layout.RampLength, out.Layout.MaxGrade, out.Layout.MinRadius, out.Layout.Candidates)
		if (in.Type == "stack" || in.Type == "trumpet") && out.Layout.EnvelopeArea >= before.EnvelopeArea {
			t.Errorf("%s footprint did not shrink", in.ID)
		}
		return out, nil
	}
	city, e := composeFixture(context.Background(), path, old, wrapped)
	if e != nil {
		t.Fatal(e)
	}
	if calls != 13 {
		t.Fatal(calls)
	}
	if _, e = roadapi.BuildGraph(city); e != nil {
		t.Fatal(e)
	}
}
