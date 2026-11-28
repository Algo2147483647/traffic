package roadscheduling

import (
	"context"
	"maps"
	"slices"
	model "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/road_scheduling/routing"
)

type InterchangeView struct {
	model.Interchange
	Routes []MovementView `json:"routes"`
}

type MovementView struct {
	Origin      string   `json:"origin"`
	Destination string   `json:"destination"`
	Turn        string   `json:"turn"`
	WayIDs      []string `json:"way_ids"`
}

// Preview paths use ordinary lane connections and stop at the facility boundary.
func interchangeViews(g *model.Graph) []InterchangeView {
	views, _ := model.Derived(context.Background(), g, "interchange-views", func(context.Context) ([]InterchangeView, error) {
		var result []InterchangeView
		for _, id := range slices.Sorted(maps.Keys(g.Interchanges)) {
			group := model.Interchange{ID: id, InterchangeConfig: g.Interchanges[id]}
			view := InterchangeView{Interchange: group, Routes: []MovementView{}}
			sub := &model.Graph{Intersections: g.Intersections, Ways: map[string]*model.Way{}, Outgoing: map[string][]*model.Way{}}
			var entries, exits []*model.Way
			for _, w := range g.SortedWays() {
				from := g.Intersections[w.From].Interchange == group.ID
				to := g.Intersections[w.To].Interchange == group.ID
				if !from && !to {
					continue
				}
				sub.Ways[w.ID] = w
				if from {
					sub.Outgoing[w.From] = append(sub.Outgoing[w.From], w)
				}
				if !from {
					entries = append(entries, w)
				}
				if !to {
					exits = append(exits, w)
				}
			}
			planner := routing.NewPlanner(sub)
			for _, in := range entries {
				for _, out := range exits {
					path, ok := planner.Route(routing.Request{Start: in.ID, Finish: out.ID, StartLane: -1})
					if !ok {
						continue
					}
					a, b := model.SignalViews([]*model.Way{in}, []*model.Way{out})
					movement := MovementView{Origin: in.ID, Destination: out.ID, Turn: signals.ClassifyMovement(a[0], b[0], g.MovementRules)}
					for _, step := range path.Steps[1 : len(path.Steps)-1] {
						movement.WayIDs = append(movement.WayIDs, step.WayID)
					}
					view.Routes = append(view.Routes, movement)
				}
			}
			result = append(result, view)
		}
		return result, nil
	})
	return views
}
