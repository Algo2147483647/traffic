package road

import (
	"context"
	"fmt"
	"sync"
	"traffic/core/algorithms"
	domain "traffic/core/infrastructure/road"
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
		candidate.Metro = c.Metro
		if m.Capability == "phases" {
			// A phase worker cannot modify topology, dimensions or metro data.
			baseline := CityDocument(c)
			baseline.Intersections = append([]domain.IntersectionConfig(nil), c.Intersections...)
			baseline.GeometryAlgorithm = ""
			baseline.PhaseAlgorithm = ""
			for i := range candidate.Intersections {
				if i >= len(baseline.Intersections) || candidate.Intersections[i].ID != baseline.Intersections[i].ID {
					return c, fmt.Errorf("phase worker changed junction identities")
				}
			}
			if len(candidate.Intersections) != len(baseline.Intersections) {
				return c, fmt.Errorf("phase worker changed junction count")
			}
			for i := range baseline.Intersections {
				baseline.Intersections[i].Traffic = candidate.Intersections[i].Traffic
			}
			candidate = baseline
		}
		candidate.GeometryAlgorithm = ""
		candidate.PhaseAlgorithm = ""
		// The owning BuildGraph call validates/compiles this candidate once.
		return CityConfig(candidate), nil
	}
	detached := clone.Value(c)
	detached.Metro = c.Metro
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
