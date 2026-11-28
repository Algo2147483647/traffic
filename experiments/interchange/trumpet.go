package interchange

import (
	"fmt"
	"math"
	road "traffic/core/infrastructure/road"
)

func validateTrumpet(p map[string]float64) error {
	if err := positive(p, "loop_radius", "carriageway_offset", "sample_spacing", "mainline_station", "mainline_portal", "branch_station", "branch_portal", "bridge_start", "right_control_x", "right_control_y", "lane_width", "deck_height"); err != nil {
		return err
	}
	for _, k := range []string{"bridge_end", "semi_control_x", "semi_control_y"} {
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
	if math.Max(p["mainline_portal"], math.Max(math.Abs(p["semi_control_y"]), math.Abs(p["semi_control_x"])))/p["sample_spacing"] > 10000 {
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
	xy := func(p road.Vec3) road.Vec3 { return rotate(p, angle, b.in.Center.XY()) }
	n := func(tag string, x, y float64, layer int) string {
		return b.profileNode(b.in.ID+"_"+tag, xy(v(x, y)), layer)
	}
	wi, wo, ei, eo := n("W_in", -port, o, 0), n("W_out", -port, -o, 0), n("E_in", port, -o, 0), n("E_out", port, o, 0)
	si, so := n("S_in", o, branch, 0), n("S_out", -o, branch, 0)
	ws, em, es, wm := n("W_split", -split, o, 0), n("E_merge", split, o, 0), n("Loop_split", -r-o, -o, 0), n("W_merge", -split, -o, 0)
	ss, sm := n("S_split", o, station, 0), n("S_merge", -o, station, 0)
	nb, ne := n("North_bridge_start", o, p["bridge_start"], 1), n("North_bridge_end", o, p["bridge_end"], 1)
	sb, se := n("South_bridge_start", -o, -r-o, 1), n("South_bridge_end", -o, p["bridge_start"], 1)
	add := func(a, c string, lanes int, role, structure string, curves []road.Curve3D) string {
		speed := 80.
		switch role {
		case "semi_direct_ramp":
			speed = 25
		case "loop_ramp":
			speed = 30
		case "right_ramp":
			speed = 40
		}
		return b.profileWay(a, c, lanes, role, structure, speed/3.6, curves)
	}
	wa, wt, we := add(wi, ws, lanes, "mainline", "ground", nil), add(ws, em, lanes, "mainline", "ground", nil), add(em, eo, lanes, "mainline", "ground", nil)
	ea, et, ee := add(ei, es, lanes, "mainline", "ground", nil), add(es, wm, lanes, "mainline", "ground", nil), add(wm, wo, lanes, "mainline", "ground", nil)
	sa, sx := add(si, ss, 2, "branch", "ground", nil), add(sm, so, 2, "branch", "ground", nil)
	wr := add(ws, sm, 1, "right_ramp", "ramp", spatialBend(v(-split, o), v(-p["right_control_x"], o), v(-o, p["right_control_y"]), v(-o, station), 0, 0, xy))
	sr := add(ss, em, 1, "right_ramp", "ramp", spatialBend(v(o, station), v(o, p["right_control_y"]), v(p["right_control_x"], o), v(split, o), 0, 0, xy))
	na, nt := add(ss, nb, 1, "branch", "ramp", nil), add(nb, ne, 1, "branch", "bridge", nil)
	nl := add(ne, wm, 1, "semi_direct_ramp", "ramp", spatialBend(v(o, p["bridge_end"]), v(o, p["semi_control_y"]), v(p["semi_control_x"], -o), v(-split, -o), p["deck_height"], 0, xy))
	el := add(es, sb, 1, "loop_ramp", "ramp", spatialArc(v(-r-o, -r-o), r, math.Pi/2, 1.5*math.Pi, 0, p["deck_height"], xy))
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
