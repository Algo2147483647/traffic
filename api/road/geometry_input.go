package road

import (
	"fmt"
	"math"
	domain "traffic/core/infrastructure/road"
	"traffic/core/utils/maths"
)

func ValidateAlignment(curves []domain.Curve3D) error {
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
	nodes := map[string]domain.Vec3{}
	ways := map[string]domain.WayConfig{}
	for _, n := range c.Intersections {
		nodes[n.ID] = n.Position
	}
	for _, w := range c.Ways {
		ways[w.ID] = w
		if e := ValidateAlignment(w.Alignment); e != nil {
			return fmt.Errorf("way %s: %w", w.ID, e)
		}
		if len(w.Points) > 0 {
			if len(w.Points) < 2 || w.Points[0].Sub(nodes[w.From]).Length() > .001 || w.Points[len(w.Points)-1].Sub(nodes[w.To]).Length() > .001 {
				return fmt.Errorf("way %s points do not match endpoints", w.ID)
			}
			for _, p := range w.Points {
				if !p.Finite() {
					return fmt.Errorf("nonfinite road point")
				}
			}
		}
		if len(w.CrossSections) == 1 {
			return fmt.Errorf("cross sections require at least two stations")
		}
		for i, s := range w.CrossSections {
			if !maths.Finite(s.S) || !maths.Finite(s.Offset) || s.S < 0 || len(s.Widths) != w.Lanes || (i > 0 && s.S <= w.CrossSections[i-1].S) {
				return fmt.Errorf("invalid cross section %s/%d", w.ID, i)
			}
			for _, width := range s.Widths {
				if !maths.Finite(width) || width < 0 || width > 20 {
					return fmt.Errorf("invalid lane width")
				}
			}
			if s.Width() < 1 {
				return fmt.Errorf("empty road surface")
			}
		}
	}
	for _, facility := range c.Interchanges {
		for _, route := range facility.Routes {
			if len(route.WayIDs) == 0 {
				return fmt.Errorf("interchange %s has empty route", facility.ID)
			}
			var previous domain.WayConfig
			for i, id := range route.WayIDs {
				w, ok := ways[id]
				if !ok {
					return fmt.Errorf("interchange references missing road %s", id)
				}
				if i > 0 && previous.To != w.From {
					return fmt.Errorf("disconnected interchange route %s", id)
				}
				previous = w
			}
		}
	}
	return nil
}
func acceptCrossSectionCoverage(g *domain.Graph) error {
	ground := false
	for _, w := range g.Ways {
		ground = ground || (w.Structure == "ground" && w.TripAccess)
		if len(w.CrossSections) > 0 && (math.Abs(w.CrossSections[0].S) > 1e-6 || math.Abs(w.CrossSections[len(w.CrossSections)-1].S-w.Length) > 1e-4) {
			return fmt.Errorf("cross sections of %s do not cover its compiled length", w.ID)
		}
	}
	if !ground {
		return fmt.Errorf("at least one ground road is required for trip access")
	}
	return nil
}
