package model

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

func (g *Graph) BuildWays(cfg CityConfig) error {
	for _, input := range cfg.Ways {
		way, err := compileGraphWay(g, cfg, input)
		if err != nil {
			return err
		}

		g.Ways[way.ID] = way
		g.Outgoing[way.From] = append(g.Outgoing[way.From], way)
		g.Incoming[way.To] = append(g.Incoming[way.To], way)
		g.Edges = append(g.Edges, Edge{WayID: way.ID, From: way.From, To: way.To, Weight: way.Lanes})
	}

	for id, node := range g.Intersections {
		ways := g.Outgoing[id]
		atStart := len(ways) > 0
		if !atStart {
			ways = g.Incoming[id]
		}
		tangent := maths.Vec3{X: 1}
		if len(ways) > 0 {
			ref := ways[0]
			for _, way := range ways[1:] {
				if way.ID < ref.ID {
					ref = way
				}
			}
			samples := ref.Spatial.Samples
			if atStart {
				tangent = samples[0].Tangent
			} else {
				tangent = samples[len(samples)-1].Tangent
			}
		}
		node.Transform = maths.Transform(node.Position, tangent)
	}
	return nil
}

func compileGraphWay(graph *Graph, cfg CityConfig, input WayConfig) (*Way, error) {
	from, to := graph.Intersections[input.From], graph.Intersections[input.To]
	tripAccess := input.TripAccess == nil || *input.TripAccess
	way := &Way{CrossSections: input.CrossSections, TripAccess: tripAccess, Role: input.Role,
		Geometry:      input.Geometry,
		StartPosition: from.Position, EndPosition: to.Position, ID: input.ID, WayAttributes: input.WayAttributes,

		SpeedTransition: input.SpeedTransition, Demand: input.Demand,
		Weight: input.Lanes,
	}

	if err := way.SetAlignment(input.Alignment, cfg.ConnectorLimits); err != nil {
		return nil, fmt.Errorf("way %s: %w", way.ID, err)
	}

	for i := 0; i < len(way.Spatial.Samples)-1; i++ {
		way.Segments = append(way.Segments, makeSegment(way, i, way.Spatial.Samples[i].Position, way.Spatial.Samples[i+1].Position))
	}

	way.StartTrim = math.Min(cfg.Simulation.Intersection, way.Length/2)
	way.EndTrim = way.StartTrim

	return way, nil
}
func makeSegment(way *Way, index int, start, end maths.Vec3) Segment {
	tangent := end.Sub(start).Normalize()
	segment := Segment{
		ID: fmt.Sprintf("%s:%d", way.ID, index), WayID: way.ID, Index: index,
		Start: start, End: end, Length: maths.Distance3(start, end), Transform: maths.Transform(start, tangent),
	}
	for lane := 0; lane < way.Lanes; lane++ {
		laneStart, tangent := way.Sample(way.Spatial.Samples[index].S, lane)
		laneEnd, _ := way.Sample(way.Spatial.Samples[index+1].S, lane)
		segment.SubSegments = append(segment.SubSegments, junction.SubSegment{
			ID: fmt.Sprintf("%s:%d:lane-%d", way.ID, index, lane), Lane: lane,
			Start: laneStart, End: laneEnd, Length: way.LaneDistance(way.Spatial.Samples[index].S, way.Spatial.Samples[index+1].S, float64(lane)), Transform: maths.Transform(laneStart, tangent),
		})
	}
	return segment
}
