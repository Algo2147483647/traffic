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
	for _, k := range []string{"bridge_end"} {
		x, ok := p[k]
		if !ok || math.IsNaN(x) || math.IsInf(x, 0) || math.Abs(x) > 100000 {
			return fmt.Errorf("invalid %s", k)
		}
	}
	a := p["rotation_radians"]
	if math.IsNaN(a) || math.IsInf(a, 0) {
		return fmt.Errorf("invalid rotation")
	}
	if !(p["mainline_portal"] > p["mainline_station"] && p["mainline_station"] > p["loop_radius"]+p["carriageway_offset"] && p["branch_portal"] > p["branch_station"] && p["branch_station"] > p["bridge_start"] && p["bridge_end"] < -p["carriageway_offset"]) {
		return fmt.Errorf("invalid trumpet profile")
	}
	if math.Max(p["mainline_portal"], math.Abs(p["bridge_end"])+2*p["loop_radius"])/p["sample_spacing"] > 10000 {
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
	r, o, split, port, branch, station := p["loop_radius"], p["carriageway_offset"], p["mainline_station"], p["mainline_portal"], p["branch_portal"], p["branch_station"]
	angle := p["rotation_radians"]
	base := func(p maths.Vec3) maths.Vec3 { return rotate(p, angle, b.in.Center.XY()) }
	frame := func(w, e, s string, y, x float64) func(maths.Vec3) maths.Vec3 {
		return b.boundaryMap([3]string{b.in.ID + "_" + w, b.in.ID + "_" + e, b.in.ID + "_" + s}, [3]maths.Vec3{v(-port, y), v(port, y), v(x, branch)}, base)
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
	wi, wo, ei, eo := n("W_in", -port, o, 0), n("W_out", -port, -o, 0), n("E_in", port, -o, 0), n("E_out", port, o, 0)
	si, so := n("S_in", o, branch, 0), n("S_out", -o, branch, 0)
	ws, em, es, wm := n("W_split", -split, o, 0), n("E_merge", split, o, 0), n("Loop_split", -r-o, -o, 0), n("W_merge", -split, -o, 0)
	ss, sm := n("S_split", o, station, 0), n("S_merge", -o, station, 0)
	nb, ne := n("North_bridge_start", o, p["bridge_start"], 1), n("North_bridge_end", o, p["bridge_end"], 1)
	sb, se := n("South_bridge_start", -o, -r-o, 1), n("South_bridge_end", -o, p["bridge_start"], 1)
	add := func(a, c string, lanes int, role, structure string, curves []geometry.Curve) string {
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
		return b.profileWay(a, c, lanes, role, structure, speed/3.6, curves)
	}
	wa, wt, we := add(wi, ws, lanes, "mainline", "ground", nil), add(ws, em, lanes, "mainline", "ground", nil), add(em, eo, lanes, "mainline", "ground", nil)
	ea, et, ee := add(ei, es, lanes, "mainline", "ground", nil), add(es, wm, lanes, "mainline", "ground", nil), add(wm, wo, lanes, "mainline", "ground", nil)
	sa, sx := add(si, ss, 2, "branch", "ground", nil), add(sm, so, 2, "branch", "ground", nil)
	wr := add(ws, sm, 1, "right_ramp", "ramp", spatialBend(v(-split, o), v(-p["right_control_x"], o), v(-o, p["right_control_y"]), v(-o, station), 0, 0, westSouth))
	sr := add(ss, em, 1, "right_ramp", "ramp", spatialBend(v(o, station), v(o, p["right_control_y"]), v(p["right_control_x"], o), v(split, o), 0, 0, southEast))
	na, nt := add(ss, nb, 1, "branch", "ramp", nil), add(nb, ne, 1, "branch", "bridge", nil)
	// Turn beyond the loop envelope, then descend toward the receiving mainline.
	apex := v(-2*r-o, p["bridge_end"]-r)
	first := spatialBend(v(o, p["bridge_end"]), v(o, p["bridge_end"]-.8*r), v(apex.X+r, apex.Y), apex, p["deck_height"], p["deck_height"], southWest)
	second := spatialBend(apex, v(apex.X-r, apex.Y), v(-split+r, -o), v(-split, -o), p["deck_height"], 0, southWest)
	nl := add(ne, wm, 1, "semi_direct_ramp", "ramp", append(first, second...))
	el := add(es, sb, 1, "loop_ramp", "ramp", spatialArc(v(-r-o, -r-o), r, math.Pi/2, 1.5*math.Pi, 0, p["deck_height"], eastSouth))
	st, sd := add(sb, se, 1, "branch", "bridge", nil), add(se, sm, 1, "branch", "ramp", nil)
	compass := func(local string) string {
		idx := map[string]int{"E": 0, "S": 1, "W": 2, "N": 3}[local]
		rotation := int(math.Round(angle / (math.Pi / 2)))
		return []string{"E", "S", "W", "N"}[((idx+rotation)%4+4)%4]
	}
	route := func(a, c, turn string, path []string) { b.route(compass(a), compass(c), turn, path) }
	route("W", "E", "through", []string{wa, wt, we})
	route("E", "W", "through", []string{ea, et, ee})
	route("W", "S", "right", []string{wa, wr, sx})
	route("S", "E", "right", []string{sa, sr, we})
	route("E", "S", "left", []string{ea, el, st, sd, sx})
	route("S", "W", "left", []string{sa, na, nt, nl, ee})
	name := map[string]string{"N": "North", "S": "South", "W": "West", "E": "East"}[b.in.ID]
	if name == "" {
		name = b.in.ID
	}
	b.out.Interchange.Name = name + " trumpet"
}
