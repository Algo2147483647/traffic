// Package road adapts external city settings to the domain compiler.
package road

import (
	"fmt"
	"traffic/api/protocol/config"
	domain "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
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
	if c.ConnectorLimits.Spacing == 0 {
		c.ConnectorLimits.Spacing = .5
	}
	for _, v := range []float64{c.ConnectorLimits.Spacing, c.ConnectorLimits.MinRadius, c.ConnectorLimits.MaxGrade} {
		if !maths.Finite(v) || v < 0 {
			return nil, fmt.Errorf("invalid connector constraints")
		}
	}
	if c.ConnectorLimits.Spacing < .25 {
		return nil, fmt.Errorf("connector spacing must be at least 0.25m")
	}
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

	if err := validateRoadInput(c); err != nil {
		return nil, err
	}
	original := c.Intersections
	c.Intersections = make(junction.IntersectionConfigs, len(original))
	for id, source := range original {
		n := *source
		c.Intersections[id] = &n
		n.Traffic.Phases = append([]signals.TrafficPhaseConfig(nil), n.Traffic.Phases...)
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
	c.RegionGenerator = GuardRegions(c.RegionGenerator)
	parser := roadcompile.Parser{
		PrepareTraffic: func(g *domain.Graph, c *domain.CityConfig) error {
			if err := acceptCrossSectionCoverage(g); err != nil {
				return err
			}
			return prepareTraffic(g, c)
		},
		ValidateTraffic: acceptTraffic,
	}
	return parser.Parse(c, c.Intersections.NewIntersections())
}

func validateRoadInput(c domain.CityConfig) error {
	nodes := map[string]bool{}
	ways := map[string]bool{}
	if len(c.Intersections) < 2 || len(c.Ways) == 0 {
		return fmt.Errorf("road network requires nodes and directed ways")
	}
	for id, n := range c.Intersections {
		if id == "" || n == nil || !n.Position.Finite() {
			return fmt.Errorf("invalid or duplicate node %q", id)
		}
		nodes[id] = true
	}
	for _, w := range c.Ways {
		if ways[w.ID] || !nodes[w.From] || !nodes[w.To] || w.From == w.To || w.Lanes < 1 {
			return fmt.Errorf("way %s: duplicate ID, invalid endpoints or lanes", w.ID)
		}
		ways[w.ID] = true
	}
	return validateGeometryInput(c)
}
