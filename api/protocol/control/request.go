package control

import (
	"fmt"
	"traffic/api/protocol/config"
	"traffic/core/operations/demand"
	"traffic/core/operations/metro"
	sim "traffic/core/simulation"
)

type Request struct {
	View                  string              `json:"view,omitempty"`
	CommunicationsEnabled *bool               `json:"communications_enabled,omitempty"`
	Metro                 metro.Config        `json:"metro,omitempty"`
	Demand                demand.Config       `json:"demand,omitempty"`
	Algorithms            sim.AlgorithmConfig `json:"algorithms,omitempty"`
	WalkSpeed             float64             `json:"walk_speed_mps,omitempty"`
	Mode                  string              `json:"mode,omitempty"`
	Taxi                  sim.TaxiConfig      `json:"taxi,omitempty"`
	Action                string              `json:"action"`
	TimeScale             float64             `json:"time_scale,omitempty"`
	Population            int                 `json:"population,omitempty"`
	SpawnRate             float64             `json:"spawn_rate_per_second,omitempty"`
	MaxPeople             int                 `json:"max_population,omitempty"`
	Delta                 float64             `json:"delta,omitempty"`
	SafeGap               float64             `json:"safe_gap,omitempty"`
	PresetID              string              `json:"preset_id,omitempty"`
}

// Validate checks the wire contract. Runtime availability is checked by the application.
func (r *Request) Validate() error {
	var err error
	if r.Action == "set_taxi_config" || (r.Action == "set_mode" && r.Mode != "traffic") {
		r.Taxi, err = config.NormalizeTaxiConfig(r.Taxi)
		if err != nil {
			return err
		}
	}
	if r.Action == "set_metro" {
		r.Metro, err = config.NormalizeMetroConfig(r.Metro)
		if err != nil {
			return err
		}
	}
	c := sim.Command{Kind: r.Action, Population: r.Population, MaxPeople: r.MaxPeople, Taxi: r.Taxi, Metro: r.Metro, Mode: r.Mode, Demand: r.Demand}
	switch r.Action {
	case "set_walk_speed":
		c.Value = r.WalkSpeed
	case "set_time_scale":
		c.Value = r.TimeScale
	case "set_load":
		c.Value = r.SpawnRate
	case "set_spacing":
		c.Value = r.SafeGap
	case "step":
		c.Value = r.Delta
	}
	switch r.Action {
	case "set_map_view", "set_preset", "set_communications":
	default:
		if err := validateCommand(c); err != nil {
			return err
		}
	}
	switch r.Action {
	case "set_communications":
		if r.CommunicationsEnabled == nil {
			return fmt.Errorf("communications_enabled is required")
		}
	case "set_preset":
		if r.PresetID == "" {
			return fmt.Errorf("preset_id is required")
		}
	case "set_map_view", "set_metro", "set_taxi_config", "set_demand", "set_algorithms", "set_walk_speed", "set_taxi_load", "set_mode", "pause", "resume", "step", "reset", "set_time_scale", "set_load", "set_spacing":
	default:
		return fmt.Errorf("unknown action %q", r.Action)
	}
	return nil
}
