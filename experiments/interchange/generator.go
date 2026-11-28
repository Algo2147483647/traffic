package interchange

import (
	"context"
	"fmt"
	"math"
	"sync"
	road "traffic/core/infrastructure/road"
	contract "traffic/core/infrastructure/road/interchange"
)

// New returns a stateless native capability. Type selection belongs to this
// algorithm, never to the infrastructure contract or external-process host.
func New() contract.Generator {
	var mutex sync.Mutex
	solved := map[string]map[string]float64{}
	return func(ctx context.Context, in contract.Input) (contract.Result, error) {
		if err := ctx.Err(); err != nil {
			return contract.Result{}, err
		}
		if in.Conditions == nil {
			return contract.Result{}, fmt.Errorf("interchange design conditions are required")
		}
		if in.Assess == nil {
			return contract.Result{}, fmt.Errorf("interchange pavement assessor is required")
		}
		conditions := *in.Conditions
		conditions.Rotation = 0
		key := fmt.Sprintf("%s/%+v/%+v", in.Type, conditions, in.Constraints)
		mutex.Lock()
		cached := solved[key]
		mutex.Unlock()
		if cached != nil {
			p := map[string]float64{}
			for k, v := range cached {
				p[k] = v
			}
			p["rotation_radians"] = in.Conditions.Rotation
			candidate := in
			candidate.Parameters = p
			if out, e := buildLayout()(ctx, candidate); e == nil {
				if e = in.Assess(out); e == nil {
					m := MeasureLayout(out)
					m.Candidates = 1
					out.Layout = &m
					out.Interchange.Layout = &m
					out.SolvedLayout = p
					return out, nil
				}
			}
		}
		out, err := solveLayout(ctx, in)
		if err == nil {
			mutex.Lock()
			solved[key] = out.SolvedLayout
			mutex.Unlock()
		}
		return out, err
	}
}
func buildLayout() contract.Generator {
	return func(ctx context.Context, in contract.Input) (contract.Result, error) {
		if err := ctx.Err(); err != nil {
			return contract.Result{}, err
		}
		required := []string{"portal_m", "carriageway_offset_m", "lane_width_m", "speed_limit_kmh"}
		switch in.Type {
		case "cloverleaf":
			if err := validateCloverleaf(in.Parameters); err != nil {
				return contract.Result{}, err
			}
			required = nil
		case "trumpet":
			if err := validateTrumpet(in.Parameters); err != nil {
				return contract.Result{}, err
			}
			required = nil
		case "stack":
			required = append(required, "turn_station_m", "right_station_m", "sample_spacing_m", "deck_spacing_m")
		case "diamond":
			required = append(required, "split_m", "terminal_offset_m", "deck_height_m")
		default:
			return contract.Result{}, fmt.Errorf("unsupported interchange type %q", in.Type)
		}
		for _, k := range required {
			v := in.Parameters[k]
			if v <= 0 || v > 100000 || math.IsNaN(v) || math.IsInf(v, 0) {
				return contract.Result{}, fmt.Errorf("invalid %s", k)
			}
		}
		if in.Type == "stack" && (in.Parameters["portal_m"] <= in.Parameters["right_station_m"] || in.Parameters["portal_m"] <= in.Parameters["turn_station_m"]) {
			return contract.Result{}, fmt.Errorf("turn stations must be inside portal")
		}
		if in.Type == "diamond" && (in.Parameters["portal_m"] <= in.Parameters["split_m"] || math.Abs(in.Direction.Length()-1) > 1e-8) {
			return contract.Result{}, fmt.Errorf("invalid diamond boundary")
		}
		if in.Type == "stack" && in.Parameters["portal_m"]/in.Parameters["sample_spacing_m"] > 10000 {
			return contract.Result{}, fmt.Errorf("sampling budget exceeded")
		}
		// Build local elevations then translate the entire capability, including ports.
		zOrigin := in.Center.Z
		if !in.Center.Finite() || !in.Direction.Finite() || in.Direction.Z != 0 {
			return contract.Result{}, fmt.Errorf("invalid spatial placement or nonhorizontal plan direction")
		}
		for i := range in.Ports {
			in.Ports[i].Position.Z -= zOrigin
		}
		b := builder{in: in, nodes: map[string]road.IntersectionConfig{}}
		b.out.Interchange = road.Interchange{ID: in.ID, Type: in.Type, Center: in.Center}
		switch in.Type {
		case "stack":
			b.stack()
			if err := b.stackSpatial(); err != nil {
				return contract.Result{}, err
			}
		case "diamond":
			b.diamond()
		case "cloverleaf":
			b.cloverleaf()
		case "trumpet":
			b.trumpet()
		}
		assembled := road.CityConfig{Intersections: b.out.Nodes, Ways: append(append([]road.WayConfig(nil), in.BoundaryWays...), b.out.Ways...)}
		compileFlow(&assembled)
		b.out.Nodes = assembled.Intersections
		if err := b.finishSpatial(); err != nil {
			return contract.Result{}, err
		}
		for i := range b.out.Nodes {
			b.out.Nodes[i].Position.Z += zOrigin
		}
		for i := range b.out.Ways {
			for j := range b.out.Ways[i].Alignment {
				for k := range b.out.Ways[i].Alignment[j].Controls {
					b.out.Ways[i].Alignment[j].Controls[k].Z += zOrigin
				}
			}
		}
		return b.out, nil
	}
}

type builder struct {
	spatialDirections map[string][2]road.Vec3
	in                contract.Input
	out               contract.Result
	nodes             map[string]road.IntersectionConfig
}

func (b *builder) node(id string, p road.Vec3, z float64, flow bool) string {
	n := road.IntersectionConfig{ID: id, Name: id, Position: road.Vec3{X: p.X, Y: p.Y, Z: z}, Layer: int(z / 5), Interchange: b.in.ID}
	if flow {
		n.Traffic.Mode = "flow"
	}
	b.nodes[id] = n
	b.out.Nodes = append(b.out.Nodes, n)
	return id
}
func (b *builder) way(a, c string, lanes int, role string, points []road.Vec3) string {
	id := a + "__" + c
	no := false
	structure := "ground"
	if b.nodes[a].Position.Z != b.nodes[c].Position.Z {
		structure = "ramp"
	} else if b.nodes[a].Position.Z != 0 {
		structure = "bridge"
	}
	speed := b.in.Parameters["speed_limit_kmh"] / 3.6
	if role != "mainline" {
		speed = 40 / 3.6
	}
	class := "local"
	if lanes >= 3 {
		class = "arterial"
	}
	w := road.WayConfig{ID: id, Name: a + " to " + c, From: a, To: c, Lanes: lanes, LaneWidth: b.in.Parameters["lane_width_m"], SpeedLimit: speed, Role: role, Geometry: "sampled", Structure: structure, RoadClass: class, TripAccess: &no}
	if len(points) > 0 {
		w.Points = append([]road.Vec3{b.nodes[a].Position}, points...)
		w.Points = append(w.Points, b.nodes[c].Position)
	}
	b.out.Ways = append(b.out.Ways, w)
	return id
}
func v(x, y float64) road.Vec3 { return road.Vec3{X: x, Y: y} }
func rotate(p road.Vec3, a float64, c road.Vec3) road.Vec3 {
	return v(math.Round((c.X+p.X*math.Cos(a)-p.Y*math.Sin(a))*1e5)/1e5, math.Round((c.Y+p.X*math.Sin(a)+p.Y*math.Cos(a))*1e5)/1e5)
}

func (b *builder) route(from, to, turn string, ways []string) {
	b.out.Interchange.Routes = append(b.out.Interchange.Routes, road.InterchangeRoute{Origin: from, Destination: to, Turn: turn, WayIDs: ways})
}
func (b *builder) stack() {
	p := b.in.Parameters
	lanes := int(p["mainline_lanes"])
	if lanes == 0 {
		lanes = 4
	}
	portal, s, right, o, deck := p["portal_m"], p["turn_station_m"], p["right_station_m"], p["carriageway_offset_m"], p["deck_spacing_m"]
	b.spatialDirections = map[string][2]road.Vec3{}
	arrivals := []string{"W", "N", "E", "S"}
	departures := []string{"E", "S", "W", "N"}
	type dir struct {
		a, c                string
		path                []string
		approach, departure string
	}
	dirs := []dir{}
	for k := 0; k < 4; k++ {
		angle := float64(k) * math.Pi / 2
		n := func(tag string, x, y, z float64) string {
			return b.node(fmt.Sprintf("S%d_%s", k, tag), rotate(v(x, y), angle, b.in.Center.XY()), z, true)
		}
		a, c := n("in", -portal, o, deck), n("out", portal, o, deck)
		h := deck * float64(1+k%2)
		u, w := n("through_in", -s, o, h), n("through_out", s, o, h)
		split := p["split_station_m"]
		if split == 0 {
			split = portal
		}
		entrance, departure := a, c
		prefix, suffix := "", ""
		if split < portal {
			entrance = n("split", -split, o, deck)
			departure = n("merge", split, o, deck)
			prefix = b.way(a, entrance, lanes, "mainline", nil)
			suffix = b.way(departure, c, lanes, "mainline", nil)
		}
		path := []string{b.way(entrance, u, lanes, "mainline", nil), b.way(u, w, lanes, "mainline", nil), b.way(w, departure, lanes, "mainline", nil)}
		if prefix != "" {
			path = append([]string{prefix}, path...)
			path = append(path, suffix)
		}
		dirs = append(dirs, dir{entrance, departure, path, prefix, suffix})
	}
	for k, d := range dirs {
		b.route(arrivals[k], departures[k], "through", d.path)
		for _, turn := range []string{"left", "right"} {
			sign, offset, station, z, target := 1., 40., right, deck, (k+1)%4
			if turn == "left" {
				sign, offset, station, z, target = -1, 80, s, deck*float64(3+k%2), (k+3)%4
			}
			angle := float64(k) * math.Pi / 2
			start, end := v(-station, offset), v(-offset, sign*station)
			if sign < 0 {
				end.X = offset
			}
			u := b.node(fmt.Sprintf("S%d_%s_in", k, turn), rotate(start, angle, b.in.Center.XY()), z, true)
			w := b.node(fmt.Sprintf("S%d_%s_out", k, turn), rotate(end, angle, b.in.Center.XY()), z, true)
			forward := road.Vec3{X: math.Cos(angle), Y: math.Sin(angle)}
			onward := road.Vec3{X: -sign * math.Sin(angle), Y: sign * math.Cos(angle)}
			entry := b.way(d.a, u, 1, "semi_direct_ramp", nil)
			turnWay := b.way(u, w, 1, "semi_direct_ramp", nil)
			exit := b.way(w, dirs[target].c, 1, "semi_direct_ramp", nil)
			b.spatialDirections[entry] = [2]road.Vec3{forward, forward}
			b.spatialDirections[turnWay] = [2]road.Vec3{forward, onward}
			b.spatialDirections[exit] = [2]road.Vec3{onward, onward}
			path := []string{entry, turnWay, exit}
			if d.approach != "" {
				path = append([]string{d.approach}, path...)
				path = append(path, dirs[target].departure)
			}
			b.route(arrivals[k], departures[target], turn, path)
		}
	}
	b.out.Interchange.Name = "Central directional stack"
}
func (b *builder) diamond() {
	p := b.in.Parameters
	lanes := int(p["mainline_lanes"])
	if lanes == 0 {
		lanes = 4
	}
	end, split, offset, terminal, height := p["portal_m"], p["split_m"], p["carriageway_offset_m"], p["terminal_offset_m"], p["deck_height_m"]
	xy := func(u, w float64) road.Vec3 {
		d := b.in.Direction
		return b.in.Center.XY().Add(v(d.X*u-d.Y*w, d.Y*u+d.X*w))
	}

	for _, sign := range []float64{1, -1} {
		label := "outbound"
		if sign < 0 {
			label = "inbound"
		}
		n := func(tag string, u, w, z float64, flow bool) string {
			return b.node(b.in.ID+"_"+label+"_"+tag, xy(u, w), z, flow)
		}
		a, u, w, c := n("in", -sign*end, sign*offset, height, true), n("split", -sign*split, sign*offset, height, true), n("merge", sign*split, sign*offset, height, true), n("out", sign*end, sign*offset, height, true)
		main := []string{b.way(a, u, lanes, "mainline", nil), b.way(u, w, lanes, "mainline", nil), b.way(w, c, lanes, "mainline", nil)}
		b.route(label, label, "through", main)
		t := n("terminal", 0, sign*terminal, 0, false)
		off := b.way(u, t, 1, "exit_ramp", nil)
		on := b.way(t, w, 1, "entry_ramp", nil)
		transform := func(p road.Vec3) road.Vec3 { return xy(p.X, p.Y) }
		b.out.Ways[len(b.out.Ways)-2].Alignment = spatialBend(v(-sign*split, sign*offset), v(-sign*(split-100), sign*offset), v(-sign*80, sign*terminal), v(0, sign*terminal), height, 0, transform)
		b.out.Ways[len(b.out.Ways)-1].Alignment = spatialBend(v(0, sign*terminal), v(sign*80, sign*terminal), v(sign*(split-100), sign*offset), v(sign*split, sign*offset), 0, height, transform)
		b.route(label, "terminal "+label, "exit", []string{main[0], off})
		b.route("terminal "+label, label, "entry", []string{on, main[2]})
	}
	b.out.Interchange.Name = b.in.ID + " diamond"
}
