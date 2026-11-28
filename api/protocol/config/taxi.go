package config

import (
	"fmt"
	"math"
	domain "traffic/core/config"
)

type TaxiConfig = domain.TaxiConfig

func DefaultTaxiConfig() TaxiConfig {
	return TaxiConfig{Fleet: 32, Demand: 2, Algorithm: "nearest", Seed: 71429, MaxWait: 600, Dwell: 20, Interval: 2}
}
func NormalizeTaxiConfig(c TaxiConfig) (TaxiConfig, error) {
	if c.Algorithm == "" {
		c.Algorithm = "nearest"
	}
	if c.MaxWait == 0 {
		c.MaxWait = 600
	}
	if c.Dwell == 0 {
		c.Dwell = 20
	}
	if c.Interval == 0 {
		c.Interval = 2
	}
	if c.Seed == 0 {
		c.Seed = 71429
	}

	if err := ValidateTaxiConfig(c); err != nil {
		return c, err
	}
	return c, nil
}

func ValidateTaxiConfig(c TaxiConfig) error {
	for _, v := range []float64{c.Demand, c.MaxWait, c.Dwell, c.Interval} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("taxi values must be finite")
		}
	}
	if c.Fleet < 1 || c.Demand < 0 || c.MaxWait <= 0 || c.Dwell < 0 || c.Interval <= 0 {
		return fmt.Errorf("invalid taxi configuration")
	}
	for _, v := range c.Parameters {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
			return fmt.Errorf("invalid algorithm parameter")
		}
	}
	return nil
}
