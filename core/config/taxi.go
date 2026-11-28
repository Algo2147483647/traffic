package config

type TaxiConfig struct {
	Fleet      int                `json:"fleet"`
	Demand     float64            `json:"orders_per_minute"`
	Algorithm  string             `json:"algorithm"`
	Seed       int64              `json:"seed"`
	MaxWait    float64            `json:"max_wait_s"`
	Dwell      float64            `json:"dwell_s"`
	Interval   float64            `json:"dispatch_interval_s"`
	Parameters map[string]float64 `json:"parameters,omitempty"`
}

func DefaultTaxiConfig() TaxiConfig {
	return TaxiConfig{Fleet: 32, Demand: 2, Algorithm: "nearest", Seed: 71429, MaxWait: 600, Dwell: 20, Interval: 2}
}
