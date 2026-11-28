package road

import (
	"context"
	"fmt"
	"traffic/core/algorithms"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/network"
	interchangeAlgorithm "traffic/experiments/interchange"
)

const DesignVersion = "road-design-4-shared-surface/" + interchangeAlgorithm.GeometryVersion

// NewDesign composes reusable capabilities. No map name, radial centre,
// facility naming convention or concrete interchange type affects composition.
func NewDesign() network.Generator { return NewDesignWith(interchangeAlgorithm.New()) }
func NewDesignWith(interchange contract.Generator) network.Generator {
	pipeline := NewPipeline(map[string]network.Capability{
		"rectangular-grid": NewGrid(),
		"road-links":       NewLinks(),
		"lane-connectivity": func(ctx context.Context, c road.CityConfig, raw any) (road.CityConfig, error) {
			var empty struct{}
			if err := algorithms.Read(raw, &empty); err != nil {
				return c, err
			}
			nodes, err := interchangeAlgorithm.NewConnections()(ctx, c)
			if err != nil {
				return c, err
			}
			c.Intersections = nodes
			return c, nil
		},
		"spatial-roads": func(ctx context.Context, c road.CityConfig, raw any) (road.CityConfig, error) {
			var empty struct{}
			if err := algorithms.Read(raw, &empty); err != nil {
				return c, err
			}
			return New()(ctx, c)
		},
	})
	return func(ctx context.Context, r network.Request) (road.CityConfig, error) {
		city, err := pipeline(ctx, r)
		if err != nil {
			return r.City, err
		}
		return expandScene(ctx, city, interchange)
	}

}
func NewPipeline(capabilities map[string]network.Capability) network.Generator {
	registry := map[string]network.Capability{}
	for k, v := range capabilities {
		registry[k] = v
	}
	return func(ctx context.Context, r network.Request) (road.CityConfig, error) {
		candidate := r.City
		seen := map[string]bool{}
		for _, step := range r.Plan.Steps {
			if err := ctx.Err(); err != nil {
				return r.City, err
			}
			if step.ID == "" || seen[step.ID] {
				return r.City, fmt.Errorf("empty or duplicate step %q", step.ID)
			}
			seen[step.ID] = true
			capability := registry[step.Capability]
			if capability == nil {
				return r.City, fmt.Errorf("unknown capability %q", step.Capability)
			}
			next, err := capability(ctx, candidate, step.Input)
			if err != nil {
				return r.City, fmt.Errorf("design step %s: %w", step.ID, err)
			}
			candidate = next
		}
		candidate.RegionGenerator = NewRegion()
		return candidate, nil
	}
}
