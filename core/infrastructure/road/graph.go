package model

import (
	"context"
	"fmt"
	"math"
	"sort"
	"traffic/core/utils/maths"
)

func newGraph(cfg CityConfig) *Graph {
	return &Graph{
		TaxiDefaults:    cfg.TaxiDefaults,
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

// BuildGraph compiles a private candidate. A topology version is assigned only
// after all geometry and traffic validations succeed.
func BuildGraph(cfg CityConfig) (*Graph, error) {
	g, e := CompileGeometry(cfg)
	if e != nil {
		return nil, e
	}
	if e = CompileTraffic(g, cfg); e != nil {
		return nil, e
	}
	if e = FinishGraph(g, cfg.SpatialConstraints); e != nil {
		return nil, e
	}
	return g, nil
}

// CompileGeometry prepares immutable cross sections and junction mouths before
// any lane connectivity is derived. The API accepts explicit traffic next.
func CompileGeometry(cfg CityConfig) (*Graph, error) {
	g := newGraph(cfg)
	if _, e := compileGraphNodes(g, cfg); e != nil {
		return nil, e
	}
	if e := compileGraphWays(g, cfg); e != nil {
		return nil, e
	}
	if e := compileRegions(g, cfg.RegionGenerator); e != nil {
		return nil, e
	}
	return g, nil
}

func compileGraphNodes(graph *Graph, cfg CityConfig) (map[string]TrafficControlConfig, error) {
	trafficInputs := make(map[string]TrafficControlConfig, len(cfg.Intersections))
	for _, intersection := range cfg.Intersections {
		angle := intersection.Rotation * math.Pi / 180
		tangent := Vec3{X: math.Cos(angle), Y: math.Sin(angle)}
		graph.Intersections[intersection.ID] = &Intersection{
			ID: intersection.ID, Name: intersection.Name, Position: intersection.Position,
			Layer: intersection.Layer, Interchange: intersection.Interchange,
			Transform: maths.Transform(intersection.Position, tangent),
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
	g.version = nextTopology.Add(1)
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

func laneOffset(lane, lanes int, width float64) float64 {
	return lanePositionOffset(float64(lane), lanes, width)
}

func lanePositionOffset(lane float64, lanes int, width float64) float64 {
	return (lane - float64(lanes-1)/2) * width
}

func (g *Graph) SortedWays() []*Way {
	if g.version == 0 {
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
	if g.version == 0 {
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
