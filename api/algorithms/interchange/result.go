package interchange

import (
	"context"
	"fmt"
	"math"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	. "traffic/core/infrastructure/road/interchange"
)

func Guard(generate Generator) Generator {
	return func(ctx context.Context, in Input) (Result, error) {
		out, err := generate(ctx, in)
		if err != nil {
			return out, err
		}
		if out.GeometryVersion == "" {
			return Result{}, fmt.Errorf("missing spatial geometry version")
		}
		if out.Interchange.ID != in.ID || out.Interchange.Type != in.Type {
			return Result{}, fmt.Errorf("interchange identity mismatch")
		}
		finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
		nodes := map[string]bool{}
		ways := map[string]road.WayConfig{}
		for _, n := range out.Nodes {
			if n.ID == "" || nodes[n.ID] || n.Interchange != in.ID || !finite(n.Position.X) || !finite(n.Position.Y) || !finite(n.Position.Z) {
				return Result{}, fmt.Errorf("invalid interchange node %s", n.ID)
			}
			nodes[n.ID] = true
		}
		for _, w := range out.Ways {
			if e := roadapi.ValidateAlignment(w.Alignment); e != nil {
				return Result{}, e
			}
			if w.ID == "" || ways[w.ID].ID != "" || !nodes[w.From] || !nodes[w.To] || w.Lanes < 1 {
				return Result{}, fmt.Errorf("invalid interchange way %s", w.ID)
			}
			for _, p := range w.Points {
				if !finite(p.X) || !finite(p.Y) {
					return Result{}, fmt.Errorf("invalid way geometry %s", w.ID)
				}
			}
			if len(w.Alignment) == 0 {
				return Result{}, fmt.Errorf("way %s must provide native alignment_3d", w.ID)
			}
			if len(w.Alignment) > 0 {
				path, e := road.CompilePath3D(w.Alignment, 2)
				if e != nil {
					return Result{}, fmt.Errorf("%s: %w", w.ID, e)
				}
				for _, p := range path.Samples {
					if in.Constraints.MaxGrade > 0 && math.Abs(p.Grade) > in.Constraints.MaxGrade {
						return Result{}, fmt.Errorf("%s exceeds grade constraint", w.ID)
					}
					if in.Constraints.MinRadius > 0 && p.Curvature > 1/in.Constraints.MinRadius {
						return Result{}, fmt.Errorf("%s exceeds curvature constraint", w.ID)
					}
				}
			}
			ways[w.ID] = w
		}
		if len(nodes) == 0 || len(ways) == 0 {
			return Result{}, fmt.Errorf("empty interchange")
		}
		for _, r := range out.Interchange.Routes {
			if len(r.WayIDs) == 0 {
				return Result{}, fmt.Errorf("empty route")
			}
			last := ""
			for _, id := range r.WayIDs {
				w, ok := ways[id]
				if !ok || last != "" && last != w.From {
					return Result{}, fmt.Errorf("disconnected route %s", id)
				}
				last = w.To
			}
		}
		return out, nil
	}
}
