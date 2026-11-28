package interchange

import (
	"context"
	"fmt"
	"maps"
	"math"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
)

func solveLayout(ctx context.Context, in contract.Input) (contract.Result, error) {
	c, g := in.Conditions, in.Constraints
	if c.ApproachReach <= 0 || c.LaneWidth <= 0 || g.MaxGrade <= 0 || g.MinRadius <= 0 {
		return contract.Result{}, fmt.Errorf("positive boundary and geometric limits required")
	}
	deck := math.Ceil(g.MinClearance + g.DeckThickness)
	if deck < 1 {
		deck = 5
	}
	width, o, r := c.LaneWidth, c.CarriagewayOffset, g.MinRadius+c.LaneWidth
	run := 1.875 * deck / g.MaxGrade
	p := map[string]float64{"mainline_lanes": float64(c.MainlineLanes), "lane_width_m": width, "lane_width": width, "speed_limit_kmh": c.SpeedKPH, "carriageway_offset_m": o, "sample_spacing_m": 2, "sample_spacing": 2, "portal_m": c.ApproachReach, "deck_spacing_m": deck, "deck_height_m": deck, "deck_height": deck}
	switch in.Type {
	case "stack":
		turn := math.Max(2*(r+80), 2*o+8*width)
		p["turn_station_m"], p["right_station_m"], p["split_station_m"] = turn, 1.15*turn, turn+3*run
		if p["split_station_m"] >= c.ApproachReach {
			return contract.Result{}, fmt.Errorf("stack split outside boundary")
		}
	case "diamond":
		p["terminal_offset_m"], p["split_m"] = math.Max(2*o+4*width, r), 2*math.Max(run, 2*r)
	case "trumpet":
		r = math.Max(r, 2.6*g.MinRadius)
		bridge := math.Max(o+4*width, deck/g.MaxGrade)
		// The shared branch split must leave enough run for the elevated approach.
		station := math.Max(g.MinRadius+o+2*width, bridge+2*deck/g.MaxGrade)
		split := 1.25 * math.Max(4*r, run)
		p["rotation_radians"], p["carriageway_offset"] = c.Rotation, o
		p["mainline_portal"], p["branch_portal"] = c.ApproachReach, c.BranchReach
		p["loop_radius"], p["bridge_start"] = r, bridge
		p["branch_station"], p["mainline_station"] = station, split
		rightMain, rightBranch := c.RightTurnMainlineStation, c.RightTurnBranchStation
		if rightBranch == 0 {
			rightBranch = station
		}
		if rightMain == 0 {
			rightMain = rightBranch
		}
		if rightMain >= c.ApproachReach || rightBranch >= c.BranchReach || rightBranch <= bridge {
			return contract.Result{}, fmt.Errorf("right-turn stations exceed port bounds or intersect the bridge transition")
		}
		p["right_main_station"], p["right_branch_station"] = rightMain, rightBranch
		p["right_control_x"], p["right_control_y"] = rightMain*.35, rightBranch*.35
	case "cloverleaf":
		frames := builder{in: layoutInput{Input: in}}
		skew := 0.
		for k := 0; k < 4; k++ {
			a, b := frames.axis(k).t, frames.axis((k+1)%4).t
			skew = math.Max(skew, math.Abs(a.X*b.X+a.Y*b.Y))
		}
		if skew >= 1 {
			return contract.Result{}, fmt.Errorf("parallel collector roads")
		}
		r = (r + 4*width) * math.Sqrt(1+skew) / (1 - skew)
		cdOffset := o + (float64(c.MainlineLanes+c.CollectorLanes)/2+1)*width
		rr := (r*(1+math.Sqrt2)+2*width)/(math.Sqrt2-1) + width
		cd := rr + cdOffset + 2*width
		p["mainline_offset"], p["cd_offset"] = o, cdOffset
		p["loop_radius"], p["right_radius"], p["cd_station"], p["split_station"], p["portal_station"] = r, rr, cd, cd+2*math.Max(2*r, run), c.ApproachReach
		p["cd_lanes"] = float64(c.CollectorLanes)
		p["mainline_speed"], p["cd_speed"], p["loop_speed"], p["right_speed"] = c.SpeedKPH, 40, 30, 40
	}
	if in.Type == "trumpet" {
		return compactTrumpet(ctx, in, p)
	}
	return assessedLayout(ctx, in, p)
}

// Minimize the ramp envelope along its two free dimensions. Each accepted
// layout has passed the same pavement and curvature checks as the final graph.
func compactTrumpet(ctx context.Context, in contract.Input, p map[string]float64) (contract.Result, error) {
	best, err := assessedLayout(ctx, in, p)
	if err != nil {
		return best, err
	}
	candidates := 1
	for _, key := range []string{"loop_radius", "mainline_station"} {
		low := in.Constraints.MinRadius
		if key == "mainline_station" {
			low = best.SolvedLayout["loop_radius"] + in.Conditions.CarriagewayOffset
		}
		high := best.SolvedLayout[key]
		for high-low > .25 {
			if err := ctx.Err(); err != nil {
				return contract.Result{}, err
			}
			mid := (low + high) / 2
			trial := maps.Clone(best.SolvedLayout)
			trial[key] = mid
			candidate, e := assessedLayout(ctx, in, trial)
			candidates++
			if e != nil || candidate.Layout.EnvelopeArea > best.Layout.EnvelopeArea {
				low = mid
				continue
			}
			high = mid
			best = candidate
		}
	}
	best.Layout.Candidates = candidates
	return best, nil
}
func assessedLayout(ctx context.Context, in contract.Input, p map[string]float64) (contract.Result, error) {
	out, err := buildLayout()(ctx, layoutInput{Input: in, Parameters: p})
	if err != nil {
		return out, err
	}
	m, err := measureLayout(out)
	if err != nil {
		return contract.Result{}, err
	}
	m.Candidates = 1
	out.Layout = &m
	out.Interchange.Layout = &m
	out.SolvedLayout = p
	if err = in.Assess(out); err != nil {
		return contract.Result{}, err
	}
	return out, nil
}
func measureLayout(out contract.Result) (road.LayoutMetrics, error) {
	m := road.LayoutMetrics{MinRadius: math.Inf(1)}
	lo, hi := v(math.Inf(1), math.Inf(1)), v(math.Inf(-1), math.Inf(-1))
	for _, w := range out.Ways {
		p, err := road.CompilePath3D(w.Alignment, 2)
		if err != nil {
			return m, fmt.Errorf("road %s: %w", w.ID, err)
		}
		ramp := w.Role != "mainline" && w.Role != "branch"
		if ramp {
			m.RampLength += p.Length
		}
		for _, s := range p.Samples {
			m.MaxGrade = math.Max(m.MaxGrade, math.Abs(s.Grade))
			if s.Curvature > 1e-12 {
				m.MinRadius = math.Min(m.MinRadius, 1/s.Curvature)
			}
			if ramp {
				h := float64(w.Lanes) * w.LaneWidth / 2
				lo.X = math.Min(lo.X, s.Position.X-h)
				lo.Y = math.Min(lo.Y, s.Position.Y-h)
				hi.X = math.Max(hi.X, s.Position.X+h)
				hi.Y = math.Max(hi.Y, s.Position.Y+h)
			}
		}
	}
	m.EnvelopeArea = (hi.X - lo.X) * (hi.Y - lo.Y)
	if math.IsInf(m.MinRadius, 1) {
		m.MinRadius = 0
	}
	return m, nil
}
