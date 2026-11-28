package signals

import "testing"

func TestPhaseStages(t *testing.T) {
	c := TrafficControl{CycleSeconds: 15, Phases: []TrafficPhaseConfig{{ID: "a", DurationSeconds: 10, AmberSeconds: 3, AllRedSeconds: 2}}}
	for _, v := range []struct {
		time  float64
		stage string
	}{{0, "green"}, {10, "amber"}, {13, "all_red"}, {15, "green"}} {
		if c.Active(v.time).Stage != v.stage {
			t.Fatal(v)
		}
	}
}
