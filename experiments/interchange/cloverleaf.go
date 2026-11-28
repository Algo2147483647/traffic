package interchange

import (
	"fmt"
	"math"
	road "traffic/core/infrastructure/road"
)

func positive(p map[string]float64, keys ...string) error {
	for _, k := range keys {
		v := p[k]
		if v <= 0 || v > 100000 || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("invalid %s", k)
		}
	}
	return nil
}
func validateCloverleaf(p map[string]float64) error {
	if err := positive(p, "mainline_offset", "cd_offset", "lane_width", "loop_radius", "right_radius", "split_station", "cd_station", "portal_station", "deck_height", "sample_spacing", "mainline_lanes", "cd_lanes", "mainline_speed", "cd_speed", "loop_speed", "right_speed"); err != nil {
		return err
	}
	for _, k := range []string{"mainline_lanes", "cd_lanes"} {
		if p[k] != math.Trunc(p[k]) || p[k] > 16 {
			return fmt.Errorf("invalid lane count %s", k)
		}
	}
	if !(p["mainline_offset"]+p["mainline_lanes"]*p["lane_width"]/2 < p["cd_offset"]-p["cd_lanes"]*p["lane_width"]/2) {
		return fmt.Errorf("mainline and collector envelopes overlap")
	}
	if !(p["portal_station"] > p["split_station"] && p["split_station"] > p["cd_station"] && p["cd_station"] > p["right_radius"]+p["cd_offset"] && p["right_radius"] > p["loop_radius"]) {
		return fmt.Errorf("invalid exit/merge station order")
	}
	if math.Sqrt2*(p["right_radius"]-p["loop_radius"])-p["right_radius"]-p["loop_radius"] < 2*p["lane_width"] {
		return fmt.Errorf("right ramp overlaps loop envelope")
	}
	if p["portal_station"]/p["sample_spacing"] > 10000 {
		return fmt.Errorf("sampling budget exceeded")
	}
	return nil
}

func (b *builder) profileNode(id string, p road.Vec3, layer int) string {
	name := b.node(id, p, float64(layer)*b.in.Parameters["deck_height"], true)
	b.out.Nodes[len(b.out.Nodes)-1].Layer = layer
	return name
}
func (b *builder) profileWay(a, c string, lanes int, role, structure string, speed float64, curves []road.Curve3D) string {
	id := b.way(a, c, lanes, role, nil)
	w := &b.out.Ways[len(b.out.Ways)-1]
	w.Alignment = curves
	w.LaneWidth = b.in.Parameters["lane_width"]
	w.SpeedLimit = speed
	w.Structure = structure
	w.RoadClass = "arterial"
	if structure == "ramp" {
		w.RoadClass = "ramp"
	}
	return id
}
func (b *builder) cloverleaf() {
	p := b.in.Parameters
	o, r, rr := p["cd_offset"], p["loop_radius"], p["right_radius"]
	type direction struct {
		cd                                       []string
		approach, bypass, departure, entry, exit string
		segments                                 []string
	}
	dirs := []direction{}
	arrivals, departures := []string{"W", "N", "E", "S"}, []string{"E", "S", "W", "N"}
	for k := 0; k < 4; k++ {
		angle := float64(k) * math.Pi / 2
		level := 0
		if k%2 == 0 {
			level = 1
		}
		n := func(tag string, x, y float64, z int) string {
			return b.profileNode(fmt.Sprintf("%s_D%d_%s", b.in.ID, k, tag), rotate(v(x, y), angle, b.in.Center.XY()), z)
		}
		a, c := n("in", -p["portal_station"], p["mainline_offset"], 0), n("out", p["portal_station"], p["mainline_offset"], 0)
		split, merge := n("split", -p["split_station"], p["mainline_offset"], level), n("merge", p["split_station"], p["mainline_offset"], level)
		stations := []float64{-p["cd_station"], -rr - o, -r - o, r + o, rr + o, p["cd_station"]}
		tags := []string{"cd_in", "right_exit", "loop_merge", "loop_exit", "right_merge", "cd_out"}
		cd := []string{}
		for i, x := range stations {
			cd = append(cd, n(tags[i], x, o, level))
		}
		structure, approachStructure := "ground", "ground"
		if level != 0 {
			structure, approachStructure = "bridge", "ramp"
		}
		add := func(a, c string, lanes float64, role, structure string, speed float64, curves []road.Curve3D) string {
			return b.profileWay(a, c, int(lanes), role, structure, speed, curves)
		}
		d := direction{cd: cd}
		d.approach = add(a, split, p["mainline_lanes"], "mainline", approachStructure, p["mainline_speed"], nil)
		d.bypass = add(split, merge, p["mainline_lanes"], "mainline", structure, p["mainline_speed"], nil)
		d.departure = add(merge, c, p["mainline_lanes"], "mainline", approachStructure, p["mainline_speed"], nil)
		transform := func(point road.Vec3) road.Vec3 { return rotate(point, angle, b.in.Center.XY()) }
		entry := spatialBend(v(-p["split_station"], p["mainline_offset"]), v(-p["split_station"]+70, p["mainline_offset"]), v(-p["cd_station"]-70, o), v(-p["cd_station"], o), float64(level)*p["deck_height"], float64(level)*p["deck_height"], transform)
		exit := spatialBend(v(p["cd_station"], o), v(p["cd_station"]+70, o), v(p["split_station"]-70, p["mainline_offset"]), v(p["split_station"], p["mainline_offset"]), float64(level)*p["deck_height"], float64(level)*p["deck_height"], transform)
		d.entry = add(split, cd[0], p["cd_lanes"], "cd_transition", structure, p["cd_speed"], entry)
		for i := 0; i < 5; i++ {
			d.segments = append(d.segments, add(cd[i], cd[i+1], p["cd_lanes"], "collector_distributor", structure, p["cd_speed"], nil))
		}
		d.exit = add(cd[5], merge, p["cd_lanes"], "cd_transition", structure, p["cd_speed"], exit)
		dirs = append(dirs, d)
	}
	for k, d := range dirs {
		left, right := dirs[(k+3)%4], dirs[(k+1)%4]
		angle := float64(k) * math.Pi / 2
		transform := func(point road.Vec3) road.Vec3 { return rotate(point, angle, b.in.Center.XY()) }
		loop := b.profileWay(d.cd[3], left.cd[2], 1, "loop_ramp", "ramp", p["loop_speed"], spatialArc(v(r+o, r+o), r, -math.Pi/2, 1.5*math.Pi, b.nodes[d.cd[3]].Position.Z, b.nodes[left.cd[2]].Position.Z, transform))
		direct := b.profileWay(d.cd[1], right.cd[4], 1, "right_ramp", "ramp", p["right_speed"], spatialArc(v(-rr-o, rr+o), rr, -math.Pi/2, math.Pi/2, b.nodes[d.cd[1]].Position.Z, b.nodes[right.cd[4]].Position.Z, transform))
		b.route(arrivals[k], departures[k], "through", []string{d.approach, d.bypass, d.departure})
		path := []string{d.approach, d.entry}
		path = append(path, d.segments[:3]...)
		path = append(path, loop)
		path = append(path, left.segments[2:]...)
		path = append(path, left.exit, left.departure)
		b.route(arrivals[k], departures[(k+3)%4], "left", path)
		b.route(arrivals[k], departures[(k+1)%4], "right", []string{d.approach, d.entry, d.segments[0], direct, right.segments[4], right.exit, right.departure})
	}
	b.out.Interchange.Name = "Central cloverleaf"
}
