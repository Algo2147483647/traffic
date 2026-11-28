package model

import (
	"fmt"
	"math"
	"traffic/core/utils/maths"
)

func newGraph(cfg CityConfig) *Graph {
	return &Graph{
		TaxiDefaults: cfg.TaxiDefaults, MetroDefaults: cfg.MetroDefaults,
		Communications:  cfg.Communications,
		WorldUnitsPerKM: cfg.WorldUnitsPerKM,
		Interchanges:    cfg.Interchanges,
		Name:            cfg.Name,
		Description:     cfg.Description,
		DrivingSide:     cfg.DrivingSide,
		MovementRules:   cfg.MovementRules,
		Bounds:          cfg.Bounds,
		Simulation:      cfg.Simulation,
		Metro:           cfg.Metro,
		Intersections:   make(map[string]*Intersection, len(cfg.Intersections)),
		Ways:            make(map[string]*Way, len(cfg.Ways)),
		Outgoing:        make(map[string][]*Way),
		Incoming:        make(map[string][]*Way),
	}

}
func compileGraphNodes(graph *Graph, cfg CityConfig) (map[string]TrafficControlConfig, error) {
	trafficInputs := make(map[string]TrafficControlConfig, len(cfg.Intersections))
	for _, intersection := range cfg.Intersections {
		if _, exists := graph.Intersections[intersection.ID]; exists {
			return nil, fmt.Errorf("duplicate intersection %q", intersection.ID)
		}
		angle := intersection.Rotation * math.Pi / 180
		tangent := Vec3{X: math.Cos(angle), Y: math.Sin(angle)}
		graph.Intersections[intersection.ID] = &Intersection{
			ID: intersection.ID, Name: intersection.Name, Position: intersection.Position,
			Layer: intersection.Layer, Interchange: intersection.Interchange,
			Transform: maths.Transform(intersection.Position, tangent),
		}
		trafficInputs[intersection.ID] = intersection.Traffic
	}
	if len(graph.Intersections) < 2 {
		return nil, fmt.Errorf("at least two intersections are required")
	}

	return trafficInputs, nil
}
