package road

import (
	"context"
	"fmt"
	"traffic/core/algorithms"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/network"
	"traffic/core/utils/maths"
	interchangeAlgorithm "traffic/experiments/interchange"
)

const DesignVersion = "road-design-4-shared-surface/" + interchangeAlgorithm.GeometryVersion

// NewDesign composes reusable capabilities. No map name, radial centre,
// facility naming convention or concrete interchange type affects composition.
func NewDesign() network.Generator { return NewDesignWith(interchangeAlgorithm.New()) }
func NewDesignWith(interchange contract.Generator) network.Generator {
	return NewPipeline(map[string]network.Capability{
		"interchange":      NewFacility(interchange),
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
		candidate.SpatialConstraints = r.Plan.Constraints
		found := map[string]bool{}
		for i := range candidate.Ways {
			w := &candidate.Ways[i]
			if p, ok := r.Plan.CrossSections[w.ID]; ok {
				w.CrossSections = p
				found[w.ID] = true
			}
		}
		for id := range r.Plan.CrossSections {
			if !found[id] {
				return r.City, fmt.Errorf("unknown cross section road %s", id)
			}
		}
		candidate.RegionGenerator = NewRegion()
		return candidate, nil
	}
}
func NewFacility(generate contract.Generator) network.Capability {
	return func(ctx context.Context, c road.CityConfig, raw any) (road.CityConfig, error) {
		var spec network.Facility
		if err := algorithms.Read(raw, &spec); err != nil {
			return c, err
		}
		if err := selectFacility(&spec); err != nil {
			return c, err
		}
		ways := map[string]road.WayConfig{}
		for _, w := range c.Ways {
			ways[w.ID] = w
		}
		removeNodes, removeWays := map[string]bool{}, map[string]bool{}
		for _, id := range spec.ReplaceNodes {
			if c.Intersections[id] == nil || removeNodes[id] {
				return c, fmt.Errorf("invalid owned node %s", id)
			}
			removeNodes[id] = true
		}
		for _, id := range spec.ReplaceWays {
			if _, ok := ways[id]; !ok || removeWays[id] {
				return c, fmt.Errorf("invalid owned road %s", id)
			}
			removeWays[id] = true
		}
		for _, id := range spec.BoundaryWays {
			w, ok := ways[id]
			if !ok || removeWays[id] {
				return c, fmt.Errorf("invalid external road %s", id)
			}
			spec.Design.BoundaryWays = append(spec.Design.BoundaryWays, w)
		}
		// Retained roads define immutable boundary ports, including local streets
		// meeting diamond terminals. Layout solving cannot move those interfaces.
		explicit := map[string]bool{}
		for _, p := range spec.Design.Ports {
			explicit[p.ID] = true
		}
		nodeByID := c.Intersections
		for _, w := range c.Ways {
			if removeWays[w.ID] {
				continue
			}
			for _, id := range []string{w.From, w.To} {
				if !removeNodes[id] || explicit[id] {
					continue
				}
				t := 0.
				if id == w.To {
					t = 1
				}
				direction := nodeByID[w.To].Position.Sub(nodeByID[w.From].Position).Unit()
				if len(w.Alignment) > 0 {
					curve := w.Alignment[0]
					if t == 1 {
						curve = w.Alignment[len(w.Alignment)-1]
					}
					_, d, _ := curve.Eval(t)
					direction = d.Unit()
				}
				spec.Design.Ports = append(spec.Design.Ports, contract.SpatialPort{PositionOnly: true, ID: id, Position: nodeByID[id].Position, Forward: direction, Up: maths.Vec3{Z: 1}, Lanes: w.Lanes, LaneWidth: w.LaneWidth})
				explicit[id] = true
			}
		}
		spec.Design.Assess = func(result contract.Result) error {
			return roadcompile.AssessFacility(result.Nodes, result.Ways, spec.Design.Constraints, NewRegion(), c.Simulation.Intersection)
		}
		out, err := contract.Generate(ctx, generate, spec.Design)
		if err != nil {
			return c, err
		}
		next := c
		next.Intersections = make(junction.IntersectionConfigs)
		next.Ways = nil
		next.Interchanges = make(map[string]road.InterchangeConfig)
		for id, n := range c.Intersections {
			if !removeNodes[id] {
				next.Intersections[id] = n
			}
		}
		for id, n := range out.Nodes {
			if c.Intersections[id] != nil && !removeNodes[id] {
				return c, fmt.Errorf("node ownership collision %s", id)
			}
			next.Intersections[id] = n
		}
		for _, w := range c.Ways {
			if !removeWays[w.ID] {
				next.Ways = append(next.Ways, w)
			}
		}
		for _, w := range out.Ways {
			if _, ok := ways[w.ID]; ok && !removeWays[w.ID] {
				return c, fmt.Errorf("road ownership collision %s", w.ID)
			}
			next.Ways = append(next.Ways, w)
		}
		for id, group := range c.Interchanges {
			if id != out.Interchange.ID {
				next.Interchanges[id] = group
			}
		}
		if spec.Name != "" {
			out.Interchange.Name = spec.Name
		}
		if spec.Routes != nil {
			out.Interchange.Routes = spec.Routes
		}
		next.Interchanges[out.Interchange.ID] = out.Interchange.InterchangeConfig
		for _, w := range c.Ways {
			if removeWays[w.ID] {
				continue
			}
			for _, id := range []string{w.From, w.To} {
				if !removeNodes[id] {
					continue
				}
				a, b := c.Intersections[id], next.Intersections[id]
				if a.Position.Sub(b.Position).Length() > 1e-5 || a.Position.Z != b.Position.Z {
					return c, fmt.Errorf("external port %s moved; reconnect the retained road explicitly", id)
				}
			}
		}
		for _, w := range next.Ways {
			if next.Intersections[w.From] == nil || next.Intersections[w.To] == nil {
				return c, fmt.Errorf("lost external endpoint on %s", w.ID)
			}
		}
		return next, nil
	}
}
func selectFacility(spec *network.Facility) error {
	if spec.Selection == nil {
		return nil
	}
	if spec.Design.Type != "" {
		return fmt.Errorf("specify either explicit type or selection requirements")
	}
	for i, a := range spec.Selection.Approaches {
		if !a.Finite() || a.Length() < .999 || a.Length() > 1.001 {
			return fmt.Errorf("approach must be a unit XYZ vector")
		}
		for _, b := range spec.Selection.Approaches[:i] {
			if a.Dot(b) > .999 {
				return fmt.Errorf("duplicate approach direction")
			}
		}
	}
	matches := 0
	for _, choice := range spec.Selection.Choices {
		if choice.ApproachCount == len(spec.Selection.Approaches) {
			matches++
			spec.Design.Type = choice.Type
			spec.Design.Conditions = choice.Conditions
		}
	}
	if matches != 1 {
		return fmt.Errorf("facility requirements need one unambiguous matching choice, found %d", matches)
	}
	return nil
}
