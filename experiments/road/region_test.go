package road

import (
	"context"
	"math"
	"reflect"
	"testing"
	m "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/network"
)

func TestRegionSurfaceIndependentOfTrafficPhases(t *testing.T) {
	p := network.Grid{Prefix: "arbitrary", Origin: m.Vec3{X: 135, Y: 240, Z: 7}, AxisX: m.Vec3{X: .6, Y: .8}, AxisY: m.Vec3{X: -.8, Y: .6}, Columns: 3, Rows: 3, SpacingX: 200, SpacingY: 200, Lanes: 2, LaneWidth: 3.5, SpeedLimit: 15}
	c, e := NewGrid()(context.Background(), m.CityConfig{Name: "junction test", Bounds: m.Bounds{MinX: -1000, MaxX: 1000, MinY: -1000, MaxY: 1000}}, raw(t, p))
	if e != nil {
		t.Fatal(e)
	}
	c.RegionGenerator = NewRegion()
	first, e := m.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	for i := range c.Intersections {
		n := &c.Intersections[i]
		phases := append([]m.TrafficPhaseConfig(nil), first.Intersections[n.ID].TrafficControl.Phases...)
		for a, b := 0, len(phases)-1; a < b; a, b = a+1, b-1 {
			phases[a], phases[b] = phases[b], phases[a]
		}
		for j := range phases {
			phases[j].DurationSeconds *= 1.05
			phases[j].MaxGreenSeconds *= 1.05
		}
		n.Traffic.Phases = phases
	}
	second, e := m.BuildGraph(c)
	if e != nil {
		t.Fatal(e)
	}
	for id, n := range first.Intersections {
		if !reflect.DeepEqual(n.Region, second.Intersections[id].Region) {
			t.Fatalf("signal phases changed surface %s", id)
		}
		for _, v := range n.Region.Vertices {
			if math.Abs(v.Z-7) > 1e-8 {
				t.Fatal("lost XYZ origin")
			}
		}
	}
}
