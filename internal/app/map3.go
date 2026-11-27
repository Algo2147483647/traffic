package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	native "traffic/experiments/interchange"
	road "traffic/internal/infrastructure/road"
	contract "traffic/internal/infrastructure/road/interchange"
)

// LoadCityConfig composes file-backed city facilities with injected native
// interchange generation. BuildGraph remains the final whole-city validator.
func LoadCityConfig(path string) (road.CityConfig, error) {
	city, err := road.LoadConfig(path)
	if err != nil {
		return city, err
	}
	return generateInterchanges(context.Background(), path, city, native.New())
}
func generateInterchanges(ctx context.Context, path string, city road.CityConfig, generate contract.Generator) (road.CityConfig, error) {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "generation.json"))
	if os.IsNotExist(err) {
		return city, nil
	}
	if err != nil {
		return city, err
	}
	return generateInterchangesData(ctx, data, city, generate)
}
func generateInterchangesData(ctx context.Context, data []byte, city road.CityConfig, generate contract.Generator) (road.CityConfig, error) {
	if len(data) == 0 {
		return city, nil
	}
	var err error
	var cfg struct {
		Runtime bool               `json:"runtime_interchanges"`
		Stack   map[string]float64 `json:"stack"`
		Diamond map[string]float64 `json:"diamond"`
		Width   float64            `json:"lane_width_m"`
		Speed   float64            `json:"speed_limit_kmh"`
	}
	if err = json.Unmarshal(data, &cfg); err != nil {
		return city, err
	}
	if !cfg.Runtime {
		return city, nil
	}
	// Detach all mutable slices, preserving non-JSON facilities.
	raw, err := json.Marshal(city)
	if err != nil {
		return city, err
	}
	var candidate road.CityConfig
	if err = json.Unmarshal(raw, &candidate); err != nil {
		return city, err
	}
	candidate.Metro = city.Metro
	candidate.Communications = city.Communications
	for i, group := range candidate.Interchanges {
		params := cfg.Stack
		direction := road.Vec2{}
		if group.Type == "diamond" {
			params = cfg.Diamond
			length := group.Center.Length()
			if length == 0 {
				return city, fmt.Errorf("diamond has no radial direction")
			}
			direction = group.Center.Mul(1 / length)
		}
		inputParams := map[string]float64{}
		for k, v := range params {
			inputParams[k] = v
		}
		inputParams["lane_width_m"] = cfg.Width
		inputParams["speed_limit_kmh"] = cfg.Speed
		members := map[string]bool{}
		for _, n := range candidate.Intersections {
			if n.Interchange == group.ID {
				members[n.ID] = true
			}
		}
		boundary := []road.WayConfig{}
		for _, w := range candidate.Ways {
			a, b := members[w.From], members[w.To]
			if (a || b) && (!(a && b) || (group.Type == "diamond" && w.Role == "")) {
				boundary = append(boundary, w)
			}
		}
		result, e := contract.Generate(ctx, generate, contract.Input{ID: group.ID, Type: group.Type, Center: group.Center, Direction: direction, Parameters: inputParams, BoundaryWays: boundary})
		if e != nil {
			return city, fmt.Errorf("generate %s: %w", group.ID, e)
		}
		oldNodes := map[string]bool{}
		newNodes := map[string]bool{}
		replacementWays := map[string]bool{}
		for _, n := range candidate.Intersections {
			if n.Interchange == group.ID {
				oldNodes[n.ID] = true
			}
		}
		for _, n := range result.Nodes {
			newNodes[n.ID] = true
		}
		for _, w := range result.Ways {
			replacementWays[w.ID] = true
		}
		nodes := []road.IntersectionConfig{}
		for _, n := range candidate.Intersections {
			if !oldNodes[n.ID] {
				if newNodes[n.ID] {
					return city, fmt.Errorf("node collision %s", n.ID)
				}
				nodes = append(nodes, n)
			}
		}
		ways := []road.WayConfig{}
		for _, w := range candidate.Ways {
			if replacementWays[w.ID] {
				continue
			}
			if group.Type == "stack" && oldNodes[w.From] && oldNodes[w.To] {
				continue
			}
			if oldNodes[w.From] && !newNodes[w.From] || oldNodes[w.To] && !newNodes[w.To] {
				return city, fmt.Errorf("lost boundary on %s", w.ID)
			}
			ways = append(ways, w)
		}
		candidate.Intersections = append(nodes, result.Nodes...)
		candidate.Ways = append(ways, result.Ways...)
		if group.Type == "diamond" {
			// Crossroad access belongs to the surrounding city. Retain its itineraries,
			// whose ramp IDs are verified again by BuildGraph against regenerated ways.
			result.Interchange.Routes = group.Routes
			result.Interchange.Name = group.Name
		}
		candidate.Interchanges[i] = result.Interchange
	}
	return candidate, nil
}
