package model

import "traffic/core/utils"

// AssessFacility builds only static geometry. It deliberately omits signals,
// demand, routing and simulation while testing a candidate layout's pavement.
func AssessFacility(nodes []IntersectionConfig, ways []WayConfig, constraints SpatialConstraints, region RegionGenerator, radius float64) error {
	cfg := CityConfig{Intersections: nodes, Ways: ways, SpatialConstraints: constraints, RegionGenerator: region}
	cfg.Simulation.Intersection = radius
	g := newGraph(cfg)
	if _, err := compileGraphNodes(g, cfg); err != nil {
		return err
	}
	pairs := map[utils.DirectedPair]bool{}
	for _, w := range ways {
		pairs[utils.DirectedPair{From: w.From, To: w.To}] = true
	}
	for _, input := range ways {
		w, err := compileGraphWay(g, cfg, input, pairs)
		if err != nil {
			return err
		}
		g.Ways[w.ID] = w
		g.Incoming[w.To] = append(g.Incoming[w.To], w)
		g.Outgoing[w.From] = append(g.Outgoing[w.From], w)
	}
	if err := compileRegions(g, region); err != nil {
		return err
	}
	return auditGraphGeometry(g, constraints)
}
