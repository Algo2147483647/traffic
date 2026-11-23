package metroscheduling

import (
	"testing"
	track "traffic/internal/infrastructure/metro"
)

func TestMap3LatticeTransfersAndRiding(t *testing.T) {
	l, e := track.LoadLayout("../../example/Map3/metro.json")
	if e != nil {
		t.Fatal(e)
	}
	c := l.Defaults
	c.Demand = 0
	c.Headway = 60
	c.Dwell = 5
	r := NewNetwork(l, c)
	r.UseSharedDemand()
	// Every declared pair is routable, including boundary stations.
	for _, x := range l.Transfers {
		if len(r.PlanJourney(r.globalStation(x.A), r.globalStation(x.B))) == 0 {
			t.Fatal("missing transfer", x.ID)
		}
	}
	start := r.globalStation([2]int{0, 0})
	end := r.globalStation([2]int{32, len(l.Lines[32].Stations) - 1})
	path := r.PlanJourney(start, end)
	if len(path) < 3 {
		t.Fatal("missing ride/transfer itinerary", path)
	}
	if !r.AddJourney(start, end, 1) {
		t.Fatal("admission")
	}
	walked := false
	rode := false
	done := false
	for i := 0; i < 160000 && !done; i++ {
		r.Advance(.05)
		if len(r.DrainCompletedJourneys()) > 0 {
			done = true
		}
		if i%200 == 0 {
			v := r.Snapshot()
			walked = walked || v.Transferring > 0
			rode = rode || v.Onboard > 0
			if v.Generated != v.Waiting+v.Onboard+v.Completed {
				t.Fatal("passenger accounting")
			}
			for _, tr := range v.Trains {
				if tr.Passengers > tr.Capacity {
					t.Fatal("capacity")
				}
			}
		}
	}
	if !done || !walked || !rode {
		t.Fatal("journey not completed with real transfer", done, walked, rode)
	}
}
