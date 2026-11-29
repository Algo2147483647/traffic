package config

import "testing"

func TestCityDefaultsIndependent(t *testing.T) {
	c, e := NormalizeCity(CitySettings{Name: "city", Bounds: Bounds{MaxX: 10, MaxY: 10}})
	if e != nil {
		t.Fatal(e)
	}
	s := c.Simulation
	if s.People != 180 || s.MaxPeople != 540 || s.TickInterval != .05 || s.WalkSpeed != 1.4 || s.DriveSpeed != 25 || s.SafeGap != 2.5 || s.SnapshotFPS != 12 || s.VehicleSize != 6 || s.Intersection != 22 || s.ArrivalDwell != 2.5 {
		t.Fatal(s)
	}
	again, e := NormalizeCity(c)
	if e != nil || again != c {
		t.Fatal("not idempotent", e)
	}
}
func TestCityRejectsInvalidContract(t *testing.T) {
	for _, c := range []CitySettings{{}, {Name: "x"}, {Name: "x", Bounds: Bounds{MaxX: 1, MaxY: 1}, WorldUnitsPerKM: 2}} {
		if _, e := NormalizeCity(c); e == nil {
			t.Fatal(c)
		}
	}
}
