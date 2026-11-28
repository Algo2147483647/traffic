package model

import (
	"fmt"
	"math"
	"traffic/core/utils"
)

func compileGraphWays(graph *Graph, cfg CityConfig) error {
	directedPairs := make(map[utils.DirectedPair]bool, len(cfg.Ways))
	for _, way := range cfg.Ways {
		directedPairs[utils.DirectedPair{From: way.From, To: way.To}] = true
	}
	for _, input := range cfg.Ways {
		way, err := compileGraphWay(graph, cfg, input, directedPairs)
		if err != nil {
			return err
		}

		graph.Ways[way.ID] = way
		graph.Outgoing[way.From] = append(graph.Outgoing[way.From], way)
		graph.Incoming[way.To] = append(graph.Incoming[way.To], way)
		graph.Edges = append(graph.Edges, Edge{WayID: way.ID, From: way.From, To: way.To, Weight: way.Lanes})
	}

	return nil
}

func compileGraphWay(graph *Graph, cfg CityConfig, input WayConfig, directedPairs map[utils.DirectedPair]bool) (*Way, error) {
	from, to := graph.Intersections[input.From], graph.Intersections[input.To]
	carriagewayOffset := 0.0
	if directedPairs[utils.DirectedPair{From: input.To, To: input.From}] {
		carriagewayOffset = float64(input.Lanes)*input.LaneWidth/2 + 1.5
		if cfg.DrivingSide == DrivingSideLeft {
			carriagewayOffset = -carriagewayOffset
		}
	}

	tripAccess := input.TripAccess == nil || *input.TripAccess
	way := &Way{connectorLimits: cfg.ConnectorLimits, CrossSections: input.CrossSections, TripAccess: tripAccess, Role: input.Role,
		Geometry: input.Geometry, Structure: input.Structure, StartLayer: from.Layer, EndLayer: to.Layer,
		StartPosition: from.Position, EndPosition: to.Position, ID: input.ID, Name: input.Name, From: input.From, To: input.To, Lanes: input.Lanes,
		LaneWidth: input.LaneWidth, CarriagewayOffset: carriagewayOffset,
		SpeedLimit: input.SpeedLimit, RoadClass: input.RoadClass, Demand: input.Demand,
		Weight: input.Lanes,
	}

	if err := compileWaySpatial(way, input.Alignment); err != nil {
		return nil, fmt.Errorf("way %s: %w", way.ID, err)
	}

	for i := 0; i < len(way.Spatial.Samples)-1; i++ {
		way.Segments = append(way.Segments, makeSegment(way, i, way.Spatial.Samples[i].Position, way.Spatial.Samples[i+1].Position))
	}

	way.StartTrim = math.Min(cfg.Simulation.Intersection, way.Length/2)
	way.EndTrim = way.StartTrim

	return way, nil
}
