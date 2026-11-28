package model

import (
	"fmt"
	"math"
	"traffic/core/utils/maths"
)

func compileGraphWays(graph *Graph, cfg CityConfig) error {
	directedPairs := make(map[string]bool, len(cfg.Ways))
	for _, way := range cfg.Ways {
		directedPairs[way.From+"\x00"+way.To] = true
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

	if len(graph.Ways) == 0 {
		return fmt.Errorf("at least one directed way is required")
	}
	hasGround := false
	for _, way := range graph.Ways {
		if way.Structure == "ground" && way.TripAccess {
			hasGround = true
			break
		}
	}
	if !hasGround {
		return fmt.Errorf("at least one ground road is required for trip access")
	}

	return nil
}

func compileGraphWay(graph *Graph, cfg CityConfig, input WayConfig, directedPairs map[string]bool) (*Way, error) {
	if _, exists := graph.Ways[input.ID]; exists {
		return nil, fmt.Errorf("duplicate way %q", input.ID)
	}
	from, fromOK := graph.Intersections[input.From]
	to, toOK := graph.Intersections[input.To]
	if !fromOK || !toOK {
		return nil, fmt.Errorf("way %q references an unknown intersection", input.ID)
	}
	if input.From == input.To {
		return nil, fmt.Errorf("way %q cannot loop to the same intersection", input.ID)
	}
	if input.Lanes < 1 {
		return nil, fmt.Errorf("way %q must have at least one lane", input.ID)
	}
	points := append([]Vec3(nil), input.Points...)
	if len(points) == 0 {
		points = []Vec3{from.Position, to.Position}
	} else {
		if maths.Distance3(points[0], from.Position) > 0.001 || maths.Distance3(points[len(points)-1], to.Position) > 0.001 {
			return nil, fmt.Errorf("way %q points must begin at %s and end at %s", input.ID, input.From, input.To)
		}
	}
	if len(points) < 2 {
		return nil, fmt.Errorf("way %q needs at least two points", input.ID)
	}

	carriagewayOffset := 0.0
	if directedPairs[input.To+"\x00"+input.From] {
		// In screen-oriented coordinates the tangent normal (-ty, tx) points
		// visually to the driver's right. Reversed tangents put the paired
		// carriageways on opposite world-space sides using the same sign.
		carriagewayOffset = float64(input.Lanes)*input.LaneWidth/2 + 1.5
		if cfg.DrivingSide == DrivingSideLeft {
			carriagewayOffset = -carriagewayOffset
		}
	}
	tripAccess := input.TripAccess == nil || *input.TripAccess
	way := &Way{CrossSections: input.CrossSections, TripAccess: tripAccess, Role: input.Role, Geometry: input.Geometry, Structure: input.Structure, StartLayer: from.Layer, EndLayer: to.Layer, StartPosition: from.Position, EndPosition: to.Position, ID: input.ID, Name: input.Name, From: input.From, To: input.To, Lanes: input.Lanes,
		LaneWidth: input.LaneWidth, CarriagewayOffset: carriagewayOffset,
		SpeedLimit: input.SpeedLimit, RoadClass: input.RoadClass, Demand: input.Demand,
		Weight: input.Lanes, Points: points}
	if err := compileWaySpatial(way, input.Alignment); err != nil {
		return nil, fmt.Errorf("way %s: %w", way.ID, err)
	}
	for i := 0; i < len(way.Points)-1; i++ {
		way.Segments = append(way.Segments, makeSegment(way, i, way.Points[i], way.Points[i+1]))
	}

	way.StartTrim = math.Min(cfg.Simulation.Intersection, way.Length/2)
	way.EndTrim = way.StartTrim

	return way, nil
}
