package control

import (
	"fmt"
	"math"
	"traffic/api/protocol/config"
	"traffic/core/algorithms"
	roadscheduling "traffic/core/road_scheduling"
	sim "traffic/core/simulation"
)

func validateCommand(c sim.Command) error {
	if math.IsNaN(c.Value) || math.IsInf(c.Value, 0) {
		return fmt.Errorf("command value must be finite")
	}
	switch c.Kind {
	case "set_algorithms":
		for cap, choice := range map[string]roadscheduling.AlgorithmChoice{"route": c.Algorithms.Route, "signal": c.Algorithms.Signal, "demand": c.Algorithms.Demand, "supply": c.Algorithms.Supply, "motion": c.Algorithms.Motion, "metro": c.Algorithms.Metro} {
			if choice.ID != "" && choice.ID != "native" {
				m, ok := algorithms.Lookup(choice.ID)
				if !ok || m.Capability != cap {
					return fmt.Errorf("unknown %s algorithm", cap)
				}
			}
			for _, v := range choice.Parameters {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return fmt.Errorf("nonfinite parameter")
				}
			}
		}

	case "pause", "resume", "reset", "set_mode", "step", "set_taxi_config", "set_metro":
	case "set_demand":
		d := c.Demand
		if math.IsNaN(d.Rate+d.TaxiShare+d.MetroShare) || math.IsInf(d.Rate+d.TaxiShare+d.MetroShare, 0) || d.Rate < 0 || d.TaxiShare < 0 || d.MetroShare < 0 || d.TaxiShare+d.MetroShare > 1 {
			return fmt.Errorf("invalid demand rate or mode shares")
		}
	case "set_taxi_load":
		if c.Taxi.Fleet < 1 || c.Taxi.Demand < 0 || math.IsNaN(c.Taxi.Demand) || math.IsInf(c.Taxi.Demand, 0) {
			return fmt.Errorf("invalid taxi load")
		}
	case "set_walk_speed":
		if c.Value <= 0 {
			return fmt.Errorf("walking speed must be positive")
		}
	case "set_time_scale":
		if c.Value <= 0 {
			return fmt.Errorf("invalid playback rate")
		}
	case "set_load":
		if c.Population < 1 || c.MaxPeople < c.Population || c.Value < 0 {
			return fmt.Errorf("invalid population load")
		}
	case "set_spacing":
		if c.Value <= 0 {
			return fmt.Errorf("invalid clearance")
		}
	case "set_graph":
		if c.Graph == nil {
			return fmt.Errorf("missing graph")
		}
	default:
		return fmt.Errorf("unknown command %q", c.Kind)
	}
	if c.Kind == "reset" && (c.Population < 0) {
		return fmt.Errorf("invalid population")
	}
	return nil
}
func NormalizeCommand(c sim.Command) (sim.Command, error) {
	var err error
	if c.Kind == "set_taxi_config" || (c.Kind == "set_mode" && c.Mode != "traffic") {
		c.Taxi, err = config.NormalizeTaxiConfig(c.Taxi)
	}
	if c.Kind == "set_metro" {
		c.Metro, err = config.NormalizeMetroConfig(c.Metro)
	}
	if err != nil {
		return c, err
	}
	return c, validateCommand(c)
}

// ResolveStateDefaults is an API adaptation, performed before queueing a command.
func ResolveStateDefaults(c sim.Command, city sim.CityView, current sim.Snapshot) sim.Command {
	if c.Kind == "reset" && c.Population == 0 {
		c.Population = city.Simulation.People
	}
	if c.Kind == "set_demand" && c.Demand.Seed == 0 {
		c.Demand.Seed = city.Simulation.Seed
		if current.Demand != nil {
			c.Demand.Seed = current.Demand.Config.Seed
		}
	}
	return c
}
