package control

import (
	"testing"
	sim "traffic/core/simulation"
)

func TestCommandDefaultsAtBoundary(t *testing.T) {
	c, e := NormalizeCommand(sim.Command{Kind: "set_taxi_config", Taxi: sim.TaxiConfig{Fleet: 3}})
	if e != nil {
		t.Fatal(e)
	}
	if c.Taxi.Algorithm != "nearest" || c.Taxi.MaxWait != 600 || c.Taxi.Interval != 2 {
		t.Fatal(c.Taxi)
	}
	if _, e = NormalizeCommand(sim.Command{Kind: "set_time_scale", Value: -1}); e == nil {
		t.Fatal("accepted negative rate")
	}
}
