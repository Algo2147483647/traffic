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
	if in.Type != "trumpet" {
		return solveAtCenter(ctx, in)
	}
	in = alignTrumpet(in)
	result, firstErr := solveAtCenter(ctx, in)
	if firstErr == nil {
		return result, nil
	}
	// A displaced branch may leave too little space for the loop-side descent.
	// Shift the crossing along AB and validate each alternative against all ports.
	origin := in.Center
	step := in.Constraints.MinRadius / 8
	normal := in.Direction
	normal.X, normal.Y = -normal.Y, normal.X
	for i := 0; i <= 10; i++ {
		for _, sign := range []float64{1, -1} {
			if i == 0 && sign < 0 {
				continue
			}
			for _, lateral := range []float64{0, -.5, .5, -1, 1, -2, 2} {
				if i == 0 && lateral == 0 {
					continue
				}
				if err := ctx.Err(); err != nil {
					return contract.Result{}, err
				}
				in.Center = origin.Add(in.Direction.Mul(sign * float64(i) * step)).Add(normal.Mul(lateral * step))
				if candidate, err := solveAtCenter(ctx, in); err == nil {
					return candidate, nil
				}
			}
		}
	}
	return contract.Result{}, firstErr
}

func solveAtCenter(ctx context.Context, in contract.Input) (contract.Result, error) {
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
	p := map[string]float64{"mainline_lanes": float64(c.MainlineLanes), "lane_width": width, "speed_limit": c.SpeedLimit, "carriageway_offset": o, "sample_spacing": 2, "portal": c.ApproachReach, "deck_spacing": deck, "deck_height": deck}
	switch in.Type {
	case "stack":
		turn := math.Max(2*(r+80), 2*o+8*width)
		p["turn_station"], p["right_station"], p["split_station"] = turn, 1.15*turn, turn+3*run
		if p["split_station"] >= c.ApproachReach {
			return contract.Result{}, fmt.Errorf("stack split outside boundary")
		}
	case "diamond":
		p["terminal_offset"], p["split"] = math.Max(2*o+4*width, r), 2*math.Max(run, 2*r)
	case "trumpet":
		r = math.Max(r, 1.1*g.MinRadius)
		bridge := math.Max(o+4*width, .45*deck/g.MaxGrade)
		// The shared branch split must leave enough run for the elevated approach.
		station := math.Max(g.MinRadius+o+2*width, bridge+2*deck/g.MaxGrade)
		split := math.Max(4.25*r, run)
		for _, port := range in.Ports {
			if port.ID == in.ID+"_W_out" {
				split = math.Min(split, math.Abs(port.Position.Sub(in.Center).Dot(in.Direction))-4*width)
			}
		}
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
			for _, port := range in.Ports {
				if port.ID == in.ID+"_E_out" {
					reach := port.Position.Sub(in.Center).Dot(in.Direction)
					rightMain = math.Min(rightMain, reach*.55)
				}
			}
		}
		if rightMain >= c.ApproachReach || rightBranch >= c.BranchReach || rightBranch <= bridge {
			return contract.Result{}, fmt.Errorf("right-turn stations exceed port bounds or intersect the bridge transition")
		}
		p["right_main_station"], p["right_branch_station"] = rightMain, rightBranch
		p["right_control_x"], p["right_control_y"] = rightMain*.54, rightBranch*.54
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
		p["mainline_speed"], p["cd_speed"], p["loop_speed"], p["right_speed"] = c.SpeedLimit, 40/3.6, 30/3.6, 40/3.6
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
	candidates := 1
	if err != nil {
		// A short approach can make the initial loop too large for the descent.
		firstErr := err
		for i := 1; i <= 5; i++ {
			radius := p["loop_radius"] + (in.Constraints.MinRadius-p["loop_radius"])*float64(i)/5
			if ctx.Err() != nil {
				return contract.Result{}, ctx.Err()
			}
			trial := maps.Clone(p)
			trial["loop_radius"] = radius
			best, err = assessedLayout(ctx, in, trial)
			candidates++
			if err == nil {
				break
			}
		}
		if err != nil {
			return best, firstErr
		}
	}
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
