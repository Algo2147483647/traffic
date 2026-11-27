package interchange

import (
	"context"
	"fmt"
	"math"
	road "traffic/internal/infrastructure/road"
	contract "traffic/internal/infrastructure/road/interchange"
)

// New returns a stateless native capability. Type selection belongs to this
// algorithm, never to the infrastructure contract or external-process host.
func New() contract.Generator {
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
			required = append(required, "split_m", "terminal_offset_m", "elevation_m")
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
		b := builder{in: in, nodes: map[string]road.IntersectionConfig{}}
		b.out.Interchange = road.Interchange{ID: in.ID, Type: in.Type, Center: in.Center}
		switch in.Type {
		case "stack":
			b.stack()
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
		return b.out, nil
	}
}

type builder struct {
	in    contract.Input
	out   contract.Result
	nodes map[string]road.IntersectionConfig
}

func (b *builder) node(id string, p road.Vec2, z float64, flow bool) string {
	n := road.IntersectionConfig{ID: id, Name: id, Position: p, Elevation: z, Layer: int(z / 5), Interchange: b.in.ID}
	if flow {
		n.Traffic.Mode = "flow"
	}
	b.nodes[id] = n
	b.out.Nodes = append(b.out.Nodes, n)
	return id
}
func (b *builder) way(a, c string, lanes int, role string, points []road.Vec2) string {
	id := a + "__" + c
	no := false
	structure := "ground"
	if b.nodes[a].Elevation != b.nodes[c].Elevation {
		structure = "ramp"
	} else if b.nodes[a].Elevation != 0 {
		structure = "bridge"
	}
	speed := b.in.Parameters["speed_limit_kmh"] / 3.6
	if role != "mainline" {
		speed = 40 / 3.6
	}
	class := "local"
	if lanes == 4 {
		class = "arterial"
	}
	w := road.WayConfig{ID: id, Name: a + " to " + c, From: a, To: c, Lanes: lanes, LaneWidth: b.in.Parameters["lane_width_m"], SpeedLimit: speed, Role: role, Geometry: "sampled", Structure: structure, RoadClass: class, TripAccess: &no}
	if len(points) > 0 {
		w.Points = append([]road.Vec2{b.nodes[a].Position}, points...)
		w.Points = append(w.Points, b.nodes[c].Position)
	}
	b.out.Ways = append(b.out.Ways, w)
	return id
}
func v(x, y float64) road.Vec2 { return road.Vec2{X: x, Y: y} }
func rotate(p road.Vec2, a float64, c road.Vec2) road.Vec2 {
	return v(math.Round((c.X+p.X*math.Cos(a)-p.Y*math.Sin(a))*1e5)/1e5, math.Round((c.Y+p.X*math.Sin(a)+p.Y*math.Cos(a))*1e5)/1e5)
}
func cubic(a, b, c, d road.Vec2, spacing float64) []road.Vec2 {
	n := int(math.Max(8, math.Ceil((b.Sub(a).Length()+c.Sub(b).Length()+d.Sub(c).Length())/spacing)))
	out := make([]road.Vec2, 0, n-1)
	for i := 1; i < n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		out = append(out, a.Mul(u*u*u).Add(b.Mul(3*u*u*t)).Add(c.Mul(3*u*t*t)).Add(d.Mul(t*t*t)))
	}
	return out
}
func (b *builder) route(from, to, turn string, ways []string) {
	b.out.Interchange.Routes = append(b.out.Interchange.Routes, road.InterchangeRoute{Origin: from, Destination: to, Turn: turn, WayIDs: ways})
}
func (b *builder) stack() {
	p := b.in.Parameters
	portal, s, right, o, step, deck := p["portal_m"], p["turn_station_m"], p["right_station_m"], p["carriageway_offset_m"], p["sample_spacing_m"], p["deck_spacing_m"]
	arrivals := []string{"W", "N", "E", "S"}
	departures := []string{"E", "S", "W", "N"}
	type dir struct {
		a, c string
		path []string
	}
	dirs := []dir{}
	for k := 0; k < 4; k++ {
		angle := float64(k) * math.Pi / 2
		n := func(tag string, x, y, z float64) string {
			return b.node(fmt.Sprintf("S%d_%s", k, tag), rotate(v(x, y), angle, b.in.Center), z, true)
		}
		a, c := n("in", -portal, o, deck), n("out", portal, o, deck)
		h := deck * float64(1+k%2)
		u, w := n("through_in", -s, o, h), n("through_out", s, o, h)
		dirs = append(dirs, dir{a, c, []string{b.way(a, u, 4, "mainline", nil), b.way(u, w, 4, "mainline", nil), b.way(w, c, 4, "mainline", nil)}})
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
			u := b.node(fmt.Sprintf("S%d_%s_in", k, turn), rotate(start, angle, b.in.Center), z, true)
			w := b.node(fmt.Sprintf("S%d_%s_out", k, turn), rotate(end, angle, b.in.Center), z, true)
			out := v(-o, sign*portal)
			if sign < 0 {
				out.X = o
			}
			transform := func(ps []road.Vec2) []road.Vec2 {
				for i := range ps {
					ps[i] = rotate(ps[i], angle, b.in.Center)
				}
				return ps
			}
			entry := transform(cubic(v(-portal, o), v(-portal+150, o), v(-station-100, offset), start, step))
			curve := transform(cubic(start, v(-station*.35, offset), v(end.X, sign*station*.35), end, step))
			exit := transform(cubic(end, v(end.X, end.Y+sign*100), v(out.X, out.Y-sign*150), out, step))
			b.route(arrivals[k], departures[target], turn, []string{b.way(d.a, u, 1, "semi_direct_ramp", entry), b.way(u, w, 1, "semi_direct_ramp", curve), b.way(w, dirs[target].c, 1, "semi_direct_ramp", exit)})
		}
	}
	b.out.Interchange.Name = "Central directional stack"
}
func (b *builder) diamond() {
	p := b.in.Parameters
	end, split, offset, terminal, height := p["portal_m"], p["split_m"], p["carriageway_offset_m"], p["terminal_offset_m"], p["elevation_m"]
	xy := func(u, w float64) road.Vec2 { d := b.in.Direction; return b.in.Center.Add(v(d.X*u-d.Y*w, d.Y*u+d.X*w)) }
	transform := func(ps []road.Vec2) []road.Vec2 {
		for i := range ps {
			ps[i] = xy(ps[i].X, ps[i].Y)
		}
		return ps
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
		main := []string{b.way(a, u, 4, "mainline", nil), b.way(u, w, 4, "mainline", nil), b.way(w, c, 4, "mainline", nil)}
		b.route(label, label, "through", main)
		t := n("terminal", 0, sign*terminal, 0, false)
		off := b.way(u, t, 1, "exit_ramp", transform(cubic(v(-sign*split, sign*offset), v(-sign*(split-100), sign*offset), v(-sign*80, sign*terminal), v(0, sign*terminal), 5)))
		on := b.way(t, w, 1, "entry_ramp", transform(cubic(v(0, sign*terminal), v(sign*80, sign*terminal), v(sign*(split-100), sign*offset), v(sign*split, sign*offset), 5)))
		b.route(label, "terminal "+label, "exit", []string{main[0], off})
		b.route("terminal "+label, label, "entry", []string{on, main[2]})
	}
	b.out.Interchange.Name = b.in.ID + " diamond"
}
