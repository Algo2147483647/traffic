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
