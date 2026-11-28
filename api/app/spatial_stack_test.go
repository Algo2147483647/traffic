package app

import (
	"testing"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
)

func TestSpatialStackClearance(t *testing.T) {
	g, e := NewFacilityLoader().Load("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	report, e := road.AuditSpatial(g, 3.8, .8)
	t.Logf("%+v", report)
	if e != nil {
		t.Fatal(e)
	}
}
func TestSpatialStackRejectsInsufficientClearance(t *testing.T) {
	c, e := LoadCityConfig("../../public/example/Map3/road.json")
	if e != nil {
		t.Fatal(e)
	}
	c.SpatialConstraints.MinClearance = 4.5
	if _, e = roadapi.BuildGraph(c); e == nil {
		t.Fatal("unsafe clearance accepted")
	}
}
