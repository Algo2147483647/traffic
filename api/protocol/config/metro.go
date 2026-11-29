package config

import (
	"fmt"
	"math"
	domain "traffic/core/config"
)

type MetroConfig = domain.MetroConfig

func DefaultMetroConfig() MetroConfig {
	return MetroConfig{Cars: 6, MaxSpeed: 300 / 3.6, Enabled: true, Headway: 180, Demand: 12, Capacity: 120, Dwell: 20, Seed: 4181}
}

func NormalizeMetroConfig(c MetroConfig) (MetroConfig, error) {
	if c.MaxSpeed == 0 {
		c.MaxSpeed = 300 / 3.6
	}
	if c.Cars == 0 {
		c.Cars = 6
	}
	return c, ValidateMetroConfig(c)
}

func ValidateMetroConfig(c MetroConfig) error {
	for _, position := range c.LinePositions {
		if !position.Finite() {
			return fmt.Errorf("metro position must be finite XYZ")
		}
	}
	for _, floor := range c.LineLayers {
		if floor >= 0 {
			return fmt.Errorf("metro levels must be -1 to -16")
		}
	}
	if c.Cars < 1 {
		return fmt.Errorf("cars must be positive")
	}
	if math.IsNaN(c.MaxSpeed) || math.IsInf(c.MaxSpeed, 0) || c.MaxSpeed <= 0 {
		return fmt.Errorf("metro maximum speed must be positive")
	}

	if math.IsNaN(c.Headway) || math.IsNaN(c.Demand) || math.IsNaN(c.Dwell) || math.IsInf(c.Headway, 0) || math.IsInf(c.Demand, 0) || math.IsInf(c.Dwell, 0) || c.Headway <= 0 || c.Demand < 0 || c.Capacity < 1 || c.Dwell < 0 {
		return fmt.Errorf("invalid metro settings")
	}
	return nil
}
