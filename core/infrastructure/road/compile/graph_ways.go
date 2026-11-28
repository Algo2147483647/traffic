package compile

import (
	"fmt"
	"math"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils"
	"traffic/core/utils/maths"
)

func (parser *Parser) compileGraphWays() *Parser {
	if parser.err != nil {
		return parser
	}
	directedPairs := make(map[utils.DirectedPair]bool, len(parser.cfg.Ways))
	for _, way := range parser.cfg.Ways {
		directedPairs[utils.DirectedPair{From: way.From, To: way.To}] = true
	}
	for _, input := range parser.cfg.Ways {
		way, err := compileGraphWay(parser.g, parser.cfg, input, directedPairs)
		if err != nil {
			parser.err = err
			return parser
		}

		parser.g.Ways[way.ID] = way
		parser.g.Outgoing[way.From] = append(parser.g.Outgoing[way.From], way)
		parser.g.Incoming[way.To] = append(parser.g.Incoming[way.To], way)
		parser.g.Edges = append(parser.g.Edges, road.Edge{WayID: way.ID, From: way.From, To: way.To, Weight: way.Lanes})
	}

	for id, node := range parser.g.Intersections {
		ways := parser.g.Outgoing[id]
		atStart := len(ways) > 0
		if !atStart {
			ways = parser.g.Incoming[id]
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
	return parser
}

func compileGraphWay(graph *road.Graph, cfg road.CityConfig, input road.WayConfig, directedPairs map[utils.DirectedPair]bool) (*road.Way, error) {
	from, to := graph.Intersections[input.From], graph.Intersections[input.To]
	carriagewayOffset := 0.0
	if directedPairs[utils.DirectedPair{From: input.To, To: input.From}] {
		carriagewayOffset = float64(input.Lanes)*input.LaneWidth/2 + 1.5
		if cfg.DrivingSide == road.DrivingSideLeft {
			carriagewayOffset = -carriagewayOffset
		}
	}

	tripAccess := input.TripAccess == nil || *input.TripAccess
	way := &road.Way{CrossSections: input.CrossSections, TripAccess: tripAccess, Role: input.Role,
		Geometry: input.Geometry, Structure: input.Structure,
		StartPosition: from.Position, EndPosition: to.Position, ID: input.ID, Name: input.Name, From: input.From, To: input.To, Lanes: input.Lanes,
		LaneWidth: input.LaneWidth, CarriagewayOffset: carriagewayOffset,
		SpeedLimit: input.SpeedLimit, RoadClass: input.RoadClass, Demand: input.Demand,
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
func makeSegment(way *road.Way, index int, start, end maths.Vec3) road.Segment {
	tangent := end.Sub(start).Normalize()
	segment := road.Segment{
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
