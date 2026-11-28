package road

import (
	"context"
	"fmt"
	"sync"
	"traffic/core/algorithms"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/clone"
)

type PlanAlgorithm func(CityConfig) (CityConfig, error)

var planMu sync.RWMutex
var planners = map[string]PlanAlgorithm{}

// RegisterPlanner allows code-based geometry/topology or signal-plan generation.
// The returned configuration always goes through ordinary graph/phase validation.
func RegisterPlanner(id string, planner PlanAlgorithm) error {
	planMu.Lock()
	defer planMu.Unlock()
	if id == "" || planner == nil {
		return fmt.Errorf("invalid planner")
	}
	if _, ok := planners[id]; ok {
		return fmt.Errorf("duplicate planner %s", id)
	}
	planners[id] = planner
	return nil
}
func applyPlanner(id string, c CityConfig) (CityConfig, error) {
	planMu.RLock()
	p, ok := planners[id]
	planMu.RUnlock()
	if !ok {
		m, found := algorithms.Lookup(id)
		if !found || (m.Capability != "geometry" && m.Capability != "phases") {
			return c, fmt.Errorf("unknown planner %s", id)
		}
		if (id == c.GeometryAlgorithm && m.Capability != "geometry") || (id == c.PhaseAlgorithm && m.Capability != "phases") {
			return c, fmt.Errorf("planner capability mismatch")
		}
		result, e := algorithms.Invoke(context.Background(), algorithms.Request{Version: 1, Algorithm: id, AlgorithmVersion: m.AlgorithmVersion, Capability: m.Capability, Request: 1, Seed: c.Simulation.Seed, Payload: CityDocument(c)})
		if e != nil {
			return c, e
		}
		var candidate CityDocument
		if e = algorithms.Read(result.Payload, &candidate); e != nil {
			return c, e
		}
		if m.Capability == "phases" {
			// A phase worker cannot modify topology, dimensions or metro data.
			baseline := CityDocument(c)
			baseline.Intersections = append([]junction.IntersectionConfig(nil), c.Intersections...)
			baseline.GeometryAlgorithm = ""
			baseline.PhaseAlgorithm = ""
			if len(candidate.Intersections) != len(baseline.Intersections) {
				return c, fmt.Errorf("phase worker changed junction count")
			}
			byID := make(map[string]junction.IntersectionConfig, len(candidate.Intersections))
			for _, node := range candidate.Intersections {
				byID[node.ID] = node
			}
			for i, node := range baseline.Intersections {
				updated, ok := byID[node.ID]
				if !ok {
					return c, fmt.Errorf("phase worker changed junction %q", node.ID)
				}
				baseline.Intersections[i].Traffic = updated.Traffic
			}
			candidate = baseline
		}
		candidate.GeometryAlgorithm = ""
		candidate.PhaseAlgorithm = ""
		// The owning BuildGraph call validates/compiles this candidate once.
		return CityConfig(candidate), nil
	}
	detached := clone.Value(c)
	return p(detached)
}

// ApplyConfiguredPlanners produces a candidate before the API normalizes its settings.
func ApplyConfiguredPlanners(cfg CityConfig) (CityConfig, error) {
	for _, id := range []string{cfg.GeometryAlgorithm, cfg.PhaseAlgorithm} {
		if id != "" {
			var err error
			cfg, err = applyPlanner(id, cfg)
			if err != nil {
				return CityConfig{}, err
			}
		}
	}

	cfg.GeometryAlgorithm = ""
	cfg.PhaseAlgorithm = ""
	return cfg, nil
}
