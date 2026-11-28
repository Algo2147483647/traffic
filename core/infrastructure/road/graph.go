package model

import (
	"context"
	"fmt"
	"sort"
	"traffic/core/utils/maths"
)

// BuildGraph compiles a private candidate. A topology version is assigned only
// after all geometry and traffic validations succeed.
func BuildGraph(cfg CityConfig) (*Graph, error) {
	graph := newGraph(cfg)
	trafficInputs, err := compileGraphNodes(graph, cfg)
	if err != nil {
		return nil, err
	}
	if err = compileGraphWays(graph, cfg); err != nil {
		return nil, err
	}
	// Physical mouths and trims must exist before planning traffic movements.
	if err = compileRegions(graph, cfg.RegionGenerator); err != nil {
		return nil, err
	}
	if err = compileGraphTraffic(graph, trafficInputs); err != nil {
		return nil, err
	}
	if err = validateInterchangeRoutes(graph); err != nil {
		return nil, err
	}
	sort.Slice(graph.Edges, func(i, j int) bool { return graph.Edges[i].WayID < graph.Edges[j].WayID })
	if err = validateMovementLaneAccess(graph); err != nil {
		return nil, err
	}
	if err = compileSpatialConnections(graph); err != nil {
		return nil, err
	}
	for _, w := range graph.Ways {
		w.geometrySealed = true
	}
	if err = auditGraphGeometry(graph, cfg.SpatialConstraints); err != nil {
		return nil, err
	}
	graph.version = nextTopology.Add(1)
	return graph, nil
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
