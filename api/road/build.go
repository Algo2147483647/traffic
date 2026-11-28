// Package road adapts external city settings to the domain compiler.
package road

import (
	"fmt"
	"traffic/api/protocol/config"
	domain "traffic/core/infrastructure/road"
)

func BuildGraph(c domain.CityConfig) (*domain.Graph, error) {
	c, err := ApplyConfiguredPlanners(c)
	if err != nil {
		return nil, err
	}
	s, e := config.NormalizeCity(config.CitySettings{Name: c.Name, Bounds: c.Bounds, WorldUnitsPerKM: c.WorldUnitsPerKM, DrivingSide: c.DrivingSide, Simulation: c.Simulation, MovementRules: c.MovementRules})
	if e != nil {
		return nil, e
	}
	c.WorldUnitsPerKM, c.DrivingSide = s.WorldUnitsPerKM, s.DrivingSide
	c.Simulation, c.MovementRules = s.Simulation, s.MovementRules
	c.Ways = append([]domain.WayConfig(nil), c.Ways...)
	for i := range c.Ways {
		w := &c.Ways[i]
		if w.ID == "" || w.From == "" || w.To == "" {
			return nil, fmt.Errorf("each way requires id, from, and to")
		}
		v := config.WaySettings{ID: w.ID, RoadClass: w.RoadClass, Structure: w.Structure, LaneWidth: w.LaneWidth, Demand: w.Demand, SpeedLimit: w.SpeedLimit}
		if e := config.NormalizeWay(&v); e != nil {
			return nil, e
		}
		w.RoadClass, w.Structure = v.RoadClass, v.Structure
		w.LaneWidth, w.Demand, w.SpeedLimit = v.LaneWidth, v.Demand, v.SpeedLimit
	}
	if c.SpatialConstraints.MinClearance <= 0 {
		c.SpatialConstraints.MinClearance = 3.8
	}
	if c.SpatialConstraints.DeckThickness <= 0 {
		c.SpatialConstraints.DeckThickness = .8
	}

	for _, n := range c.Intersections {
		if n.ID == "" || !n.Position.Finite() {
			return nil, fmt.Errorf("invalid node id or XYZ position: %q", n.ID)
		}
	}
	c.Intersections = append([]domain.IntersectionConfig(nil), c.Intersections...)
	for i := range c.Intersections {
		n := &c.Intersections[i]
		n.Traffic.Phases = append([]domain.TrafficPhaseConfig(nil), n.Traffic.Phases...)
		for j := range n.Traffic.Phases {
			p := &n.Traffic.Phases[j]
			if p.ID == "" {
				p.ID = fmt.Sprintf("phase-%d", j+1)
			}
			if p.Name == "" {
				p.Name = p.ID
			}
			if p.MinGreenSeconds <= 0 {
				p.MinGreenSeconds = p.DurationSeconds
			}
			if p.MaxGreenSeconds <= 0 {
				p.MaxGreenSeconds = p.DurationSeconds
			}
		}
	}
	c.TaxiDefaults = config.DefaultTaxiConfig()
	c.MetroDefaults = config.DefaultMetroConfig()
	return domain.BuildGraph(c)
}
