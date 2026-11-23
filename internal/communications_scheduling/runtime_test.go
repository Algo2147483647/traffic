package communicationscheduling

import (
	"math"
	"reflect"
	"testing"
	"traffic/internal/foundation"
	infra "traffic/internal/infrastructure/communications"
)

func runtimeFixture() *infra.Layout {
	l := fixture()
	l.Traffic = &infra.Traffic{Interval: .1, OfferedRate: 1e9, QueueLimit: 1e9, Efficiency: 1, MaxEfficiency: 100, Gap: 1}
	l.Sites[0].CoverageRadius = 150
	b := l.Sites[0]
	b.ID = "B"
	b.Position.X = 400
	b.Sectors = append([]infra.Sector(nil), b.Sectors...)
	b.Sectors[0].ID = "B1"
	b.Sectors[0].Azimuth = 180
	l.Sites = append(l.Sites, b)
	return l
}
func sampled(l *infra.Layout, poses []Pose) *Runtime {
	r := New(l)
	r.Advance(foundation.Stamp{Run: 1}, .1, poses)
	r.Advance(foundation.Stamp{Run: 1}, .2, poses)
	return r
}
func TestInterferenceSpectrumAndIdleCells(t *testing.T) {
	poses := []Pose{{ID: "a", Position: infra.Position{X: 100, Z: 1.5}}, {ID: "b", Position: infra.Position{X: 300, Z: 1.5}}}
	l := runtimeFixture()
	r := sampled(l, poses)
	u := r.view.Terminals[0]
	if u.Serving != "A1" || u.Interference <= 0 || u.SINR == nil {
		t.Fatal("missing outside-radius co-channel interferer", u)
	}
	a, _ := Propagation(l.Profile, l.Sites[0], l.Sites[0].Sectors[0], poses[0])
	b, _ := Propagation(l.Profile, l.Sites[1], l.Sites[1].Sectors[0], poses[0])
	expected := 10 * math.Log10(a.Received/(a.Noise+b.Received))
	if math.Abs(*u.SINR-expected) > 1e-9 {
		t.Fatal("linear power sum", *u.SINR, expected)
	}
	l.Sites[1].Sectors[0].Frequency += 2e6
	clean := sampled(l, poses).view.Terminals[0]
	if clean.Interference != 0 || math.Abs(*clean.SINR-a.SNR) > 1e-9 || clean.Throughput <= u.Throughput {
		t.Fatal("frequency isolation", clean)
	}
	idle := sampled(runtimeFixture(), poses[:1]).view.Terminals[0]
	if idle.Interference != 0 {
		t.Fatal("idle cell transmits")
	}
	l = runtimeFixture()
	l.Sites[1].Sectors[0].Frequency += .5e6
	half := sampled(l, poses).view.Terminals[0]
	expectedHalf, _ := Propagation(l.Profile, l.Sites[1], l.Sites[1].Sectors[0], poses[0])
	if math.Abs(half.Interference-expectedHalf.Received*.5) > expectedHalf.Received*1e-9 {
		t.Fatal("partial spectral overlap")
	}
}
func TestFairBandwidthQueueAccountingAndReadPurity(t *testing.T) {
	if got := fairBandwidth([]float64{1, 10, 10}, 9); !reflect.DeepEqual(got, []float64{1, 4, 4}) {
		t.Fatal(got)
	}
	l := runtimeFixture()
	l.Traffic.QueueLimit = 1000
	l.Traffic.OfferedRate = 1e5
	poses := []Pose{{ID: "a", Position: infra.Position{X: 100, Z: 1.5}}, {ID: "b", Position: infra.Position{X: 110, Z: 1.5}}}
	r := sampled(l, poses)
	v := r.view
	if !v.Conserved || v.Delivered <= 0 || v.Dropped <= 0 {
		t.Fatal("queue ledger", v)
	}
	a, b := v.Terminals[0], v.Terminals[1]
	if a.BandStart+a.Allocated > b.BandStart+1e-6 {
		t.Fatal("intra-cell overlap")
	}
	for _, c := range v.Cells {
		if c.Allocated > c.Bandwidth+1e-6 {
			t.Fatal("budget exceeded")
		}
	}
	for i := 0; i < 20; i++ {
		if r.Snapshot(foundation.Stamp{Run: 1}, .25, poses) != v {
			t.Fatal("read mutated sample")
		}
	}
	r.Advance(foundation.Stamp{Run: 1}, .3, nil)
	if !r.view.Conserved || v.TimeUS != 200000 {
		t.Fatal("retirement or published-view mutation")
	}
	if New(l).Snapshot(foundation.Stamp{Run: 2}, 0, poses).Delivered != 0 {
		t.Fatal("reset retained throughput")
	}
}
