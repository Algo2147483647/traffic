package compile

import (
	"fmt"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
)

// AssessFacility builds only static geometry. It deliberately omits signals,
// demand, routing and simulation while testing a candidate layout's pavement.
func AssessFacility(nodes junction.IntersectionConfigs, ways []road.WayConfig, constraints road.SpatialConstraints, region junction.RegionGenerator, radius float64) error {
	cfg := road.CityConfig{Intersections: nodes, Ways: ways, RoadSettings: road.RoadSettings{SpatialConstraints: constraints}, RegionGenerator: region}
	cfg.Simulation.Intersection = radius
	p := Parser{cfg: cfg, g: newGraph(cfg, cfg.Intersections.NewIntersections())}
	p.compileGraphWays().compileRegions()
	if p.err != nil {
		return p.err
	}
	audit, err := road.AuditSpatial(p.g, constraints.MinClearance, constraints.DeckThickness)
	if err != nil {
		return err
	}
	if constraints.MaxGrade > 0 && audit.MaxGrade > constraints.MaxGrade {
		return fmt.Errorf("grade %g exceeds %g", audit.MaxGrade, constraints.MaxGrade)
	}
	if constraints.MinRadius > 0 && audit.MinRadius > 0 && audit.MinRadius < constraints.MinRadius {
		return fmt.Errorf("radius %g below %g", audit.MinRadius, constraints.MinRadius)
	}
	return nil
}
