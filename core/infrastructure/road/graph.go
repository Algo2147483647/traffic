package model

import (
	"context"
	"fmt"
	"sort"
	"traffic/core/utils/maths"
)

func newGraph(cfg CityConfig) *Graph {
	return &Graph{
		WorldUnitsPerKM: cfg.WorldUnitsPerKM,
		Interchanges:    cfg.Interchanges,
		Name:            cfg.Name,
		Description:     cfg.Description,
		DrivingSide:     cfg.DrivingSide,
		MovementRules:   cfg.MovementRules,
		Bounds:          cfg.Bounds,
		Simulation:      cfg.Simulation,
		Intersections:   make(map[string]*Intersection, len(cfg.Intersections)),
		Ways:            make(map[string]*Way, len(cfg.Ways)),
		Outgoing:        make(map[string][]*Way),
		Incoming:        make(map[string][]*Way),
	}

}

// BuildGraph publishes the graph after geometry and traffic validation.
func BuildGraph(cfg CityConfig) (*Graph, error) {
	g, err := CompileGeometry(cfg)
	if err != nil {
		return nil, err
	}
	if err = CompileTraffic(g, cfg); err != nil {
		return nil, err
	}
	if err = FinishGraph(g, cfg.SpatialConstraints); err != nil {
		return nil, err
	}
	return g, nil
}

// CompileGeometry builds spatial roads and regions before traffic acceptance.
func CompileGeometry(cfg CityConfig) (*Graph, error) {
	g := newGraph(cfg)
	if _, err := compileGraphNodes(g, cfg); err != nil {
		return nil, err
	}
	if err := compileGraphWays(g, cfg); err != nil {
		return nil, err
	}
	if err := compileRegions(g, cfg.RegionGenerator); err != nil {
		return nil, err
	}
	return g, nil
}
func compileGraphNodes(graph *Graph, cfg CityConfig) (map[string]TrafficControlConfig, error) {
	trafficInputs := make(map[string]TrafficControlConfig, len(cfg.Intersections))
	for _, intersection := range cfg.Intersections {
		// Prefer an outgoing road, choosing by ID so document order has no effect.
		tangent := Vec3{X: 1}
		selected := ""
		outgoing := false
		for _, w := range cfg.Ways {
			starts, ends := w.From == intersection.ID, w.To == intersection.ID
			if (!starts && !ends) || len(w.Alignment) == 0 {
				continue
			}
			if selected != "" && ((!starts && outgoing) || (starts == outgoing && w.ID >= selected)) {
				continue
			}
			curve, t := w.Alignment[0], 0.
			if !starts {
				curve = w.Alignment[len(w.Alignment)-1]
				t = 1
			}
			_, direction, _ := curve.Eval(t)
			if direction.Length() < 1e-9 {
				continue
			}
			tangent = direction.Unit()
			selected = w.ID
			outgoing = starts
		}
		graph.Intersections[intersection.ID] = &Intersection{
			ID: intersection.ID, Name: intersection.Name, Position: intersection.Position,
			Interchange: intersection.Interchange,
			Transform:   maths.Transform(intersection.Position, tangent),
		}
		trafficInputs[intersection.ID] = intersection.Traffic
	}

	return trafficInputs, nil
}

func CompileTraffic(g *Graph, cfg CityConfig) error {
	inputs := map[string]TrafficControlConfig{}
	for _, n := range cfg.Intersections {
		inputs[n.ID] = n.Traffic
	}
	return compileGraphTraffic(g, inputs)
}
func FinishGraph(g *Graph, constraints SpatialConstraints) error {
	sort.Slice(g.Edges, func(i, j int) bool { return g.Edges[i].WayID < g.Edges[j].WayID })
	if e := compileSpatialConnections(g); e != nil {
		return e
	}
	for _, w := range g.Ways {
		w.geometrySealed = true
	}
	if e := auditGraphGeometry(g, constraints); e != nil {
		return e
	}
	g.finalized = true
	return nil
}

func buildTrafficControl(intersection *Intersection, input TrafficControlConfig, incoming, outgoing []*Way, rules MovementRulesConfig, drivingSide string, intersectionRadius float64) (TrafficControl, error) {
	return planTrafficControl(intersection, input, incoming, outgoing, rules, drivingSide, intersectionRadius)
}

func makeSegment(way *Way, index int, start, end Vec3) Segment {
	tangent := end.Sub(start).Normalize()
	segment := Segment{
		ID: fmt.Sprintf("%s:%d", way.ID, index), WayID: way.ID, Index: index,
		Start: start, End: end, Length: maths.Distance3(start, end), Transform: maths.Transform(start, tangent),
	}
	for lane := 0; lane < way.Lanes; lane++ {
		laneStart, tangent := way.Sample(way.cumulative[index], lane)
		laneEnd, _ := way.Sample(way.cumulative[index+1], lane)
		segment.SubSegments = append(segment.SubSegments, SubSegment{
			ID: fmt.Sprintf("%s:%d:lane-%d", way.ID, index, lane), Lane: lane,
			Start: laneStart, End: laneEnd, Length: way.LaneDistance(way.cumulative[index], way.cumulative[index+1], float64(lane)), Transform: maths.Transform(laneStart, tangent),
		})
	}
	return segment
}

func (g *Graph) SortedWays() []*Way {
	if !g.finalized {
		return g.sortedWays()
	}
	ways, _ := Derived(context.Background(), g, "sorted-ways", func(context.Context) ([]*Way, error) { return g.sortedWays(), nil })
	return append([]*Way(nil), ways...)
}
func (g *Graph) sortedWays() []*Way {
	ways := make([]*Way, 0, len(g.Ways))
	for _, way := range g.Ways {
		ways = append(ways, way)
	}
	sort.Slice(ways, func(i, j int) bool { return ways[i].ID < ways[j].ID })
	return ways
}

func (g *Graph) SortedIntersections() []*Intersection {
	if !g.finalized {
		return g.sortedIntersections()
	}
	items, _ := Derived(context.Background(), g, "sorted-intersections", func(context.Context) ([]*Intersection, error) { return g.sortedIntersections(), nil })
	return append([]*Intersection(nil), items...)
}
func (g *Graph) sortedIntersections() []*Intersection {
	items := make([]*Intersection, 0, len(g.Intersections))
	for _, intersection := range g.Intersections {
		items = append(items, intersection)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}
