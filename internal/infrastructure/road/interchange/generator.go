package interchange

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	road "traffic/internal/infrastructure/road"
)

// Generator is language-independent capability injection. Implementations own
// topology and geometry; callers own city assembly and runtime state.
type Generator func(context.Context, Input) (Result, error)
type Input struct {
	ID           string             `json:"id"`
	Type         string             `json:"type"`
	Center       road.Vec2          `json:"center"`
	Direction    road.Vec2          `json:"direction"`
	BoundaryWays []road.WayConfig   `json:"boundary_ways,omitempty"`
	Parameters   map[string]float64 `json:"parameters"`
}
type Result struct {
	Nodes       []road.IntersectionConfig `json:"nodes"`
	Ways        []road.WayConfig          `json:"ways"`
	Interchange road.Interchange          `json:"interchange"`
}

// Generate detaches input and rejects malformed local graphs before assembly.
func Generate(ctx context.Context, capability Generator, in Input) (Result, error) {
	if capability == nil {
		return Result{}, fmt.Errorf("missing interchange capability")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	data, err := json.Marshal(in)
	if err != nil {
		return Result{}, err
	}
	var detached Input
	if err = json.Unmarshal(data, &detached); err != nil {
		return Result{}, err
	}
	out, err := capability(ctx, detached)
	if err != nil {
		return Result{}, err
	}
	if err = ctx.Err(); err != nil {
		return Result{}, err
	}
	if out.Interchange.ID != in.ID || out.Interchange.Type != in.Type {
		return Result{}, fmt.Errorf("interchange identity mismatch")
	}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	nodes := map[string]bool{}
	ways := map[string]road.WayConfig{}
	for _, n := range out.Nodes {
		if n.ID == "" || nodes[n.ID] || n.Interchange != in.ID || !finite(n.Position.X) || !finite(n.Position.Y) || !finite(n.Elevation) {
			return Result{}, fmt.Errorf("invalid interchange node %s", n.ID)
		}
		nodes[n.ID] = true
	}
	for _, w := range out.Ways {
		if w.ID == "" || ways[w.ID].ID != "" || !nodes[w.From] || !nodes[w.To] || w.Lanes < 1 {
			return Result{}, fmt.Errorf("invalid interchange way %s", w.ID)
		}
		for _, p := range w.Points {
			if !finite(p.X) || !finite(p.Y) {
				return Result{}, fmt.Errorf("invalid way geometry %s", w.ID)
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
