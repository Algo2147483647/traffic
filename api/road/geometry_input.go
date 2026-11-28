package road

import (
	"fmt"
	domain "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

func ValidateAlignment(curves []geometry.Curve) error {
	if len(curves) == 0 {
		return fmt.Errorf("reference_line is required")
	}
	for _, c := range curves {
		if len(c.Controls) < 2 || len(c.Controls) > 6 || !maths.Finite(c.BankStart) || !maths.Finite(c.BankEnd) {
			return fmt.Errorf("invalid spatial curve contract")
		}
		for _, p := range c.Controls {
			if !p.Finite() {
				return fmt.Errorf("nonfinite spatial control")
			}
		}
	}
	return nil
}
func validateGeometryInput(c domain.CityConfig) error {
	for _, w := range c.Ways {
		if e := ValidateAlignment(w.Alignment); e != nil {
			return fmt.Errorf("way %s: %w", w.ID, e)
		}

		for i, section := range w.CrossSections {
			if !maths.Finite(section.S) || !maths.Finite(section.Offset) || section.S < 0 || (i > 0 && section.S <= w.CrossSections[i-1].S) {
				return fmt.Errorf("invalid offset station %s/%d", w.ID, i)
			}
		}
	}
	return nil
}
func acceptTripAccess(g *domain.Graph) error {
	for _, w := range g.Ways {
		if w.TripAccess {
			return nil
		}
	}
	return fmt.Errorf("at least one road is required for trip access")
}
