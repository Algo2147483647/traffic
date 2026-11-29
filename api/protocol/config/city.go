package config

import (
	"fmt"
	"math"
	"strings"
	domain "traffic/core/config"
)

type Bounds = domain.Bounds
type SimulationConfig = domain.SimulationConfig
type MovementRulesConfig = domain.MovementRulesConfig
type CitySettings = domain.CitySettings

func NormalizeCity(cfg CitySettings) (CitySettings, error) {
	if cfg.Name == "" {
		return CitySettings{}, fmt.Errorf("city name is required")
	}
	if cfg.Bounds.MaxX <= cfg.Bounds.MinX || cfg.Bounds.MaxY <= cfg.Bounds.MinY {
		return CitySettings{}, fmt.Errorf("city bounds are invalid")
	}
	if cfg.WorldUnitsPerKM == 0 {
		cfg.WorldUnitsPerKM = 1000
	} else if cfg.WorldUnitsPerKM != 1000 || math.IsNaN(cfg.WorldUnitsPerKM) || math.IsInf(cfg.WorldUnitsPerKM, 0) {
		return CitySettings{}, fmt.Errorf("road coordinates must use meters: world_units_per_km must equal 1000")
	}
	cfg.DrivingSide = strings.ToLower(strings.TrimSpace(cfg.DrivingSide))
	if cfg.DrivingSide == "" {
		cfg.DrivingSide = "right"
	} else if cfg.DrivingSide != "right" && cfg.DrivingSide != "left" {
		return CitySettings{}, fmt.Errorf("unsupported driving_side %q", cfg.DrivingSide)
	}
	ApplyMovementRuleDefaults(&cfg.MovementRules)
	ApplySimulationDefaults(&cfg.Simulation)

	return cfg, nil
}
func ApplySimulationDefaults(cfg *SimulationConfig) {
	if cfg.People <= 0 {
		cfg.People = 180
	}
	if cfg.MaxPeople <= 0 {
		cfg.MaxPeople = cfg.People * 3
	}
	if cfg.MaxPeople < cfg.People {
		cfg.MaxPeople = cfg.People
	}
	if cfg.TickInterval <= 0 {
		cfg.TickInterval = 0.05
	}
	if cfg.WalkSpeed <= 0 {
		cfg.WalkSpeed = 1.4
	}
	if cfg.DriveSpeed <= 0 {
		cfg.DriveSpeed = 25
	}
	if cfg.SafeGap <= 0 {
		cfg.SafeGap = 2.5
	}
	if cfg.SnapshotFPS <= 0 {
		cfg.SnapshotFPS = 12
	}
	if cfg.VehicleSize <= 0 {
		cfg.VehicleSize = 6
	}
	if cfg.Intersection <= 0 {
		cfg.Intersection = 22
	}
	if cfg.ArrivalDwell <= 0 {
		cfg.ArrivalDwell = 2.5
	}
}

func ApplyMovementRuleDefaults(cfg *MovementRulesConfig) {
	if cfg.ThroughToleranceDegrees <= 0 {
		cfg.ThroughToleranceDegrees = 40
	}
	if cfg.UTurnToleranceDegrees <= 0 {
		cfg.UTurnToleranceDegrees = 35
	}
	// Values at or above 90 degrees make left/right classification ambiguous.
	cfg.ThroughToleranceDegrees = math.Min(89, cfg.ThroughToleranceDegrees)
	cfg.UTurnToleranceDegrees = math.Min(89, cfg.UTurnToleranceDegrees)
}
