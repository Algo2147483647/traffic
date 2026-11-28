package interchange

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

func validateTrumpet(p map[string]float64) error {
	if err := positive(p, "loop_radius", "carriageway_offset", "sample_spacing", "mainline_station", "mainline_portal", "branch_station", "branch_portal", "bridge_start", "right_control_x", "right_control_y", "lane_width", "deck_height"); err != nil {
		return err
	}
	a := p["rotation_radians"]
	if math.IsNaN(a) || math.IsInf(a, 0) {
		return fmt.Errorf("invalid rotation")
	}
	if !(p["mainline_portal"] > p["mainline_station"] && p["mainline_station"] > p["loop_radius"]+p["carriageway_offset"] && p["branch_portal"] > p["branch_station"] && p["branch_station"] > p["bridge_start"]) {
		return fmt.Errorf("invalid trumpet profile")
	}
	if math.Max(p["mainline_portal"], p["branch_portal"])/p["sample_spacing"] > 10000 {
		return fmt.Errorf("sampling budget exceeded")
	}
	return nil
}
func (b *builder) trumpet() {
	p := b.in.Parameters
	lanes := int(p["mainline_lanes"])
	if lanes == 0 {
		lanes = 3
	}
	r, o, split, port, branch := p["loop_radius"], p["carriageway_offset"], p["mainline_station"], p["mainline_portal"], p["branch_portal"]
	angle := p["rotation_radians"]
	base := func(p maths.Vec3) maths.Vec3 { return rotate(p, angle, b.in.Center.XY()) }
	// Each directed port fixes its own longitudinal station.
	stationAt := func(tag string, fallback float64) float64 {
		for _, mouth := range b.in.Ports {
			if mouth.ID == b.in.ID+"_"+tag {
				return mouth.Position.Sub(b.in.Center).Dot(v(math.Cos(angle), math.Sin(angle)))
			}
		}
		return fallback
	}
	frame := func(w, e, s string, y, x float64) func(maths.Vec3) maths.Vec3 {
		return b.boundaryMap([3]string{b.in.ID + "_" + w, b.in.ID + "_" + e, b.in.ID + "_" + s}, [3]maths.Vec3{v(stationAt(w, -port), y), v(stationAt(e, port), y), v(x, branch)}, base)
	}
	westSouth := frame("W_in", "E_out", "S_out", o, -o)
	southEast := frame("W_in", "E_out", "S_in", o, o)
	eastSouth := frame("W_out", "E_in", "S_out", -o, -o)
	southWest := frame("W_out", "E_in", "S_in", -o, o)
	n := func(tag string, x, y float64, layer int) string {
		xy := westSouth
		switch tag {
		case "S_in", "S_split", "North_bridge_start", "North_bridge_end":
			xy = southWest
		case "E_in", "W_out", "Loop_split", "W_merge", "South_bridge_start", "South_bridge_end":
			xy = eastSouth
		}
		return b.profileNode(b.in.ID+"_"+tag, xy(v(x, y)), layer)
	}
	wi, wo, ei, eo := n("W_in", stationAt("W_in", -port), o, 0), n("W_out", stationAt("W_out", -port), -o, 0), n("E_in", stationAt("E_in", port), -o, 0), n("E_out", stationAt("E_out", port), o, 0)
	si, so := n("S_in", o, branch, 0), n("S_out", -o, branch, 0)
	rightMain, rightBranch := p["right_main_station"], p["right_branch_station"]
	ws, em, es, wm := n("W_split", -rightMain, o, 0), n("E_merge", rightMain, o, 0), n("Loop_split", -r-o, -o, 0), n("W_merge", -split, -o, 0)
	ss, sm := n("S_split", o, rightBranch, 0), n("S_merge", -o, rightBranch, 0)
	nb, ne := n("North_bridge_start", o, p["bridge_start"], 1), n("North_bridge_end", o, -r-o, 1)
	sb, se := n("South_bridge_start", -o, -r-o, 1), n("South_bridge_end", -o, p["bridge_start"], 1)
	add := func(a, c string, lanes int, role string, curves []geometry.Curve) string {
		speed := 80.
		switch role {
		case "semi_direct_ramp":
			speed = 25
		case "loop_ramp":
			speed = 30
		case "right_ramp":
			speed = 40
		}
		if len(curves) > 0 {
			first, last := curves[0], curves[len(curves)-1]
			// Match the two receiving carriageways, including their independent bearings.
			tangent := func(from, to string) maths.Vec3 { return b.nodes[to].Position.Sub(b.nodes[from].Position).XY().Unit() }
			var ta, tb maths.Vec3
			switch a {
			case ws:
				ta, tb = tangent(wi, ws), tangent(sm, so)
			case ss:
				ta, tb = tangent(si, ss), tangent(em, eo)
			case ne:
				ta, tb = tangent(nb, ne), tangent(wm, wo)
			case es:
				ta, tb = tangent(ei, es), tangent(sb, se)
			}
			da := first.Controls[1].Sub(first.Controls[0]).Length()
			dz := last.Controls[5].Sub(last.Controls[4]).Length()
			for i := 0; i < 3; i++ {
				first.Controls[i] = b.nodes[a].Position.Add(ta.Mul(float64(i) * da))
				last.Controls[5-i] = b.nodes[c].Position.Sub(tb.Mul(float64(i) * dz))
			}
		}
		return b.profileWay(a, c, lanes, role, speed/3.6, curves)
	}
	add(wi, ws, lanes, "mainline", nil)
	add(ws, em, lanes, "mainline", nil)
	add(em, eo, lanes, "mainline", nil)
	add(ei, es, lanes, "mainline", nil)
	add(es, wm, lanes, "mainline", nil)
	add(wm, wo, lanes, "mainline", nil)
	entryLanes, exitLanes := lanes, lanes
	for _, port := range b.in.Ports {
		switch port.ID {
		case si:
			entryLanes = port.Lanes
		case so:
			exitLanes = port.Lanes
		}
	}
	add(si, ss, entryLanes, "branch", nil)
	add(sm, so, exitLanes, "branch", nil)
	add(ws, sm, 1, "right_ramp", spatialBend(v(-rightMain, o), v(-p["right_control_x"], o), v(-o, p["right_control_y"]), v(-o, rightBranch), 0, 0, westSouth))
	add(ss, em, 1, "right_ramp", spatialBend(v(o, rightBranch), v(o, p["right_control_y"]), v(p["right_control_x"], o), v(rightMain, o), 0, 0, southEast))
	add(ss, nb, 1, "branch", nil)
	add(nb, ne, 1, "branch", nil)
	// Turn beyond the loop envelope, then descend toward the receiving mainline.
	outer := r + 2*o
	center := v(-r-o, -r-o)
	apex := v(center.X, center.Y-outer)
	first := spatialArc(center, outer, 0, -math.Pi/2, p["deck_height"], p["deck_height"], southWest)
	// Linear longitudinal progress and a quintic lateral shift give both
	// joins a common tangent and zero endpoint curvature.
	end := v(-split, -o)
	controls := make([]maths.Vec3, 6)
	for i := range controls {
		y, z := apex.Y, p["deck_height"]
		if i >= 3 {
			y, z = end.Y, 0
		}
		controls[i] = southWest(v(apex.X+(end.X-apex.X)*float64(i)/5, y))
		controls[i].Z = z
	}
	second := []geometry.Curve{{Controls: controls}}
	add(ne, wm, 1, "semi_direct_ramp", append(first, second...))
	add(es, sb, 1, "loop_ramp", spatialArc(v(-r-o, -r-o), r, math.Pi/2, 1.5*math.Pi, 0, p["deck_height"], eastSouth))
	add(sb, se, 1, "branch", nil)
	add(se, sm, 1, "branch", nil)
	name := map[string]string{"N": "North", "S": "South", "W": "West", "E": "East"}[b.in.ID]
	if name == "" {
		name = b.in.ID
	}
	b.out.Interchange.Name = name + " trumpet"
}
