package app

import (
	"context"
	"os"
	"path/filepath"
	networkapi "traffic/api/network"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/network"
	native "traffic/experiments/road"
)

// LoadCityConfig loads a data instance through the same capability contract used
// by offline generation. Only the composition root chooses the implementation.
func LoadCityConfig(path string) (road.CityConfig, error) {
	city, err := roadapi.LoadConfig(path)
	if err != nil {
		return city, err
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "generation.json"))
	if os.IsNotExist(err) {
		return generateRoadDesign(context.Background(), nil, city, native.NewDesignWith(cachedInterchanges()))
	}
	if err != nil {
		return city, err
	}
	return generateRoadDesign(context.Background(), data, city, native.NewDesignWith(cachedInterchanges()))
}
func generateRoadDesign(ctx context.Context, data []byte, city road.CityConfig, g network.Generator) (road.CityConfig, error) {
	if len(data) == 0 {
		return network.Generate(ctx, g, network.Request{City: city, Plan: network.Plan{Schema: network.Schema}})
	}
	plan, err := networkapi.DecodePlan(data)
	if err != nil {
		return city, err
	}
	return network.Generate(ctx, g, network.Request{City: city, Plan: plan})
}
