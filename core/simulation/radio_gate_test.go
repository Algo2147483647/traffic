package simulation

import (
	"math"
	"testing"
	roadapi "traffic/api/road"
	roadcompile "traffic/core/infrastructure/road/compile"
)

func TestTrafficViewSuspendsAllRadioWork(t *testing.T) {
	c, e := roadapi.LoadConfig("../testdata/legacy_maps/Map1/road.json")
	if e != nil {
		t.Fatal(e)
	}
	c.Simulation.People = 8
	g, e := roadcompile.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	w := New(g)
	defer w.Close()
	w.Step(.3)
	before := w.Snapshot()
	if before.Communications == nil || before.Communications.Offered == 0 {
		t.Fatal("radio not running")
	}
	w.SetCommunicationsEnabled(false)
	for i := 0; i < 80; i++ {
		w.Step(.05)
		v := w.Snapshot()
		if v.CommunicationsEnabled || v.Communications != nil {
			t.Fatal("disabled snapshot evaluated radio")
		}
	}
	// The cached immutable sample must remain untouched while the world moves.
	frozen := w.radio.Snapshot(before.Kernel, before.Time, nil)
	if frozen != before.Communications {
		t.Fatal("disabled radio produced a new sample")
	}
	after := w.Snapshot()
	if after.Time <= before.Time || after.Metro.Time <= before.Metro.Time {
		t.Fatal("transport stopped")
	}
	w.SetCommunicationsEnabled(true)
	w.Step(.1)
	resumed := w.Snapshot().Communications
	if resumed == nil || !resumed.Conserved || math.Abs(resumed.Interval-.1) > 1e-7 {
		t.Fatal("resume interval", resumed)
	}
	maxArrivals := float64(len(resumed.Terminals)) * w.active.Communications.Traffic.OfferedRate * .1
	if resumed.Offered-before.Communications.Offered > maxArrivals+1e-5 {
		t.Fatal("backfilled paused data")
	}
	w.SetCommunicationsEnabled(false)
	w.Reset(5)
	w.Step(.2)
	if w.Snapshot().Communications != nil || w.Snapshot().CommunicationsEnabled {
		t.Fatal("reset enabled radio")
	}
	w.SetCommunicationsEnabled(true)
	w.Step(.1)
	if !w.Snapshot().CommunicationsEnabled {
		t.Fatal("cannot resume after reset")
	}
}
