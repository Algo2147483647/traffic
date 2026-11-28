package compile

import (
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
)

// AssessFacility builds only static geometry. It deliberately omits signals,
// demand, routing and simulation while testing a candidate layout's pavement.
func AssessFacility(nodes []junction.IntersectionConfig, ways []road.WayConfig, constraints road.SpatialConstraints, region junction.RegionGenerator, radius float64) error {
	cfg := road.CityConfig{Intersections: nodes, Ways: ways, SpatialConstraints: constraints, RegionGenerator: region}
	cfg.Simulation.Intersection = radius
	p := Parser{cfg: cfg, g: newGraph(cfg, cfg.Intersections.NewIntersections())}
	p.compileGraphWays().compileRegions()
	if p.err != nil {
		return p.err
	}
	return auditGraphGeometry(p.g, constraints)
}
