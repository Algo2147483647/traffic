package interchange

import (
	"context"
	"fmt"
	"math"

	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

// New generates a layout for the supplied boundary roads.
func New() contract.Generator {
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
		return solveLayout(ctx, in)
	}
}

type layoutInput struct {
	contract.Input
	Parameters map[string]float64
}

func buildLayout() func(context.Context, layoutInput) (contract.Result, error) {
	return func(ctx context.Context, in layoutInput) (contract.Result, error) {
		if err := ctx.Err(); err != nil {
			return contract.Result{}, err
		}
		required := []string{"portal", "carriageway_offset", "lane_width", "speed_limit"}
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
			required = append(required, "turn_station", "right_station", "sample_spacing", "deck_spacing")
		case "diamond":
			required = append(required, "split", "terminal_offset", "deck_height")
		default:
			return contract.Result{}, fmt.Errorf("unsupported interchange type %q", in.Type)
		}
		for _, k := range required {
			v := in.Parameters[k]
			if v <= 0 || v > 100000 || math.IsNaN(v) || math.IsInf(v, 0) {
				return contract.Result{}, fmt.Errorf("invalid %s", k)
			}
		}
		if in.Type == "stack" && (in.Parameters["portal"] <= in.Parameters["right_station"] || in.Parameters["portal"] <= in.Parameters["turn_station"]) {
			return contract.Result{}, fmt.Errorf("turn stations must be inside portal")
		}
		if in.Type == "diamond" && (in.Parameters["portal"] <= in.Parameters["split"] || math.Abs(in.Direction.Length()-1) > 1e-8) {
			return contract.Result{}, fmt.Errorf("invalid diamond boundary")
		}
		if in.Type == "stack" && in.Parameters["portal"]/in.Parameters["sample_spacing"] > 10000 {
			return contract.Result{}, fmt.Errorf("sampling budget exceeded")
		}
		// Build local elevations then translate the entire capability, including ports.
		zOrigin := in.Center.Z
		if !in.Center.Finite() || !in.Direction.Finite() || in.Direction.Z != 0 {
			return contract.Result{}, fmt.Errorf("invalid spatial placement or nonhorizontal plan direction")
		}
		in.Ports = append([]contract.SpatialPort(nil), in.Ports...)
		for i := range in.Ports {
			in.Ports[i].Position.Z -= zOrigin
		}
		b := builder{in: in, nodes: map[string]junction.IntersectionConfig{}}
		b.out.Nodes = make(junction.IntersectionConfigs)
		b.out.Interchange = road.Interchange{ID: in.ID, InterchangeConfig: road.InterchangeConfig{Type: in.Type, Center: in.Center}}
		switch in.Type {
		case "stack":
			b.stack()
			if err := b.stackSpatial(); err != nil {
				return contract.Result{}, err
			}
		case "diamond":
			if err := b.diamond(); err != nil {
				return contract.Result{}, err
			}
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
				if e := b.out.Ways[i].Alignment[j].ArcElevation; e != nil {
					e.Start += zOrigin
					e.End += zOrigin
				}
				for k := range b.out.Ways[i].Alignment[j].Controls {
					b.out.Ways[i].Alignment[j].Controls[k].Z += zOrigin
				}
			}
		}
		return b.out, nil
	}
}

type builder struct {
	spatialDirections map[string][2]maths.Vec3
	in                layoutInput
	out               contract.Result
	nodes             map[string]junction.IntersectionConfig
}

func (b *builder) node(id string, p maths.Vec3, z float64, flow bool) string {
	n := junction.IntersectionConfig{Name: id, Position: maths.Vec3{X: p.X, Y: p.Y, Z: z}, Interchange: b.in.ID}
	if flow {
		n.Traffic.Mode = "flow"
	}
	b.nodes[id] = n
	b.out.Nodes[id] = &n
	return id
}
func (b *builder) way(a, c string, lanes int, role string) string {
	id := a + "__" + c
	no := false
	speed := b.in.Parameters["speed_limit"]
	if role != "mainline" {
		speed = 40 / 3.6
	}
	w := road.WayConfig{WayAttributes: road.WayAttributes{Name: a + " to " + c, From: a, To: c, Lanes: lanes, LaneWidth: b.in.Parameters["lane_width"], SpeedLimit: speed}, ID: id, Role: role, Geometry: "sampled", TripAccess: &no}
	b.out.Ways = append(b.out.Ways, w)
	return id
}
func v(x, y float64) maths.Vec3 { return maths.Vec3{X: x, Y: y} }
func rotate(p maths.Vec3, a float64, c maths.Vec3) maths.Vec3 {
	return v(math.Round((c.X+p.X*math.Cos(a)-p.Y*math.Sin(a))*1e5)/1e5, math.Round((c.Y+p.X*math.Sin(a)+p.Y*math.Cos(a))*1e5)/1e5)
}

func (b *builder) stack() {
	p := b.in.Parameters
	lanes := int(p["mainline_lanes"])
	if lanes == 0 {
		lanes = 4
	}
	portal, s, right, o, deck := p["portal"], p["turn_station"], p["right_station"], p["carriageway_offset"], p["deck_spacing"]
	b.spatialDirections = map[string][2]maths.Vec3{}
	dirs := [][2]string{}
	for k := 0; k < 4; k++ {
		axis := b.axis(k)
		n := func(tag string, x, y, z float64) string {
			return b.node(fmt.Sprintf("%s_S%d_%s", b.in.ID, k, tag), axis.point(x, y), z, true)
		}
		a, c := n("in", -portal, o, deck), n("out", portal, o, deck)
		h := deck * float64(1+k%2)
		u, w := n("through_in", -s, o, h), n("through_out", s, o, h)
		split := p["split_station"]
		if split == 0 {
			split = portal
		}
		entrance, departure := a, c
		if split < portal {
			entrance = n("split", -split, o, deck)
			departure = n("merge", split, o, deck)
			b.way(a, entrance, lanes, "mainline")
			b.way(departure, c, lanes, "mainline")
		}
		b.way(entrance, u, lanes, "mainline")
		b.way(u, w, lanes, "mainline")
		b.way(w, departure, lanes, "mainline")
		dirs = append(dirs, [2]string{entrance, departure})
	}
	for k, d := range dirs {
		for _, turn := range []string{"left", "right"} {
			sign, offset, station, z, target := 1., 40., right, deck, (k+1)%4
			if turn == "left" {
				sign, offset, station, z, target = -1, 80, s, deck*float64(3+k%2), (k+3)%4
			}
			axis := b.axis(k)
			start, end := v(-station, offset), v(-offset, sign*station)
			if sign < 0 {
				end.X = offset
			}
			u := b.node(fmt.Sprintf("%s_S%d_%s_in", b.in.ID, k, turn), axis.point(start.X, start.Y), z, true)
			w := b.node(fmt.Sprintf("%s_S%d_%s_out", b.in.ID, k, turn), b.axis(target).point(sign*end.Y, -sign*end.X), z, true)
			forward := axis.t
			onward := b.axis(target).t
			entry := b.way(d[0], u, 1, "semi_direct_ramp")
			turnWay := b.way(u, w, 1, "semi_direct_ramp")
			exit := b.way(w, dirs[target][1], 1, "semi_direct_ramp")
			b.spatialDirections[entry] = [2]maths.Vec3{forward, forward}
			b.spatialDirections[turnWay] = [2]maths.Vec3{forward, onward}
			b.spatialDirections[exit] = [2]maths.Vec3{onward, onward}

		}
	}
	b.out.Interchange.Name = "Central directional stack"
}
func (b *builder) diamond() error {
	p := b.in.Parameters
	lanes := int(p["mainline_lanes"])
	if lanes < 1 {
		return fmt.Errorf("diamond requires a positive mainline lane count")
	}
	end, split, offset, terminal, height := p["portal"], p["split"], p["carriageway_offset"], p["terminal_offset"], p["deck_height"]
	xy := func(u, w float64) maths.Vec3 {
		d := b.in.Direction
		return b.in.Center.XY().Add(v(d.X*u-d.Y*w, d.Y*u+d.X*w))
	}

	for _, sign := range []float64{1, -1} {
		label := "outbound"
		if sign < 0 {
			label = "inbound"
		}
		prefix := b.in.ID + "_" + label + "_"
		base := xy
		project := b.boundaryMap([3]string{prefix + "in", prefix + "out", prefix + "terminal"}, [3]maths.Vec3{v(-sign*end, sign*offset), v(sign*end, sign*offset), v(0, sign*terminal)}, func(p maths.Vec3) maths.Vec3 { return base(p.X, p.Y) })
		xy := func(x, y float64) maths.Vec3 { return project(v(x, y)) }
		n := func(tag string, u, w, z float64, flow bool) string {
			return b.node(b.in.ID+"_"+label+"_"+tag, xy(u, w), z, flow)
		}
		a, u, w, c := n("in", -sign*end, sign*offset, height, true), n("split", -sign*split, sign*offset, height, true), n("merge", sign*split, sign*offset, height, true), n("out", sign*end, sign*offset, height, true)
		b.way(a, u, lanes, "mainline")
		b.way(u, w, lanes, "mainline")
		b.way(w, c, lanes, "mainline")
		t := n("terminal", 0, sign*terminal, 0, false)
		// Both ramps leave and arrive parallel to this direction of the mainline.
		// Use the measured chord for the Hermite endpoint derivatives.
		tangent := xy(sign, 0).Sub(xy(0, 0)).Unit()
		for _, ramp := range []struct{ from, to, role string }{{u, t, "exit_ramp"}, {t, w, "entry_ramp"}} {
			b.way(ramp.from, ramp.to, 1, ramp.role)
			start, end := b.nodes[ramp.from].Position, b.nodes[ramp.to].Position
			curve := road.QuinticHermite(start, end, tangent, tangent, end.Sub(start).Length()/5)
			b.out.Ways[len(b.out.Ways)-1].Alignment = []geometry.Curve{curve}
		}
	}
	a, other := b.in.ID+"_inbound_terminal", b.in.ID+"_outbound_terminal"
	for _, ends := range [][2]string{{a, other}, {other, a}} {
		start, end := b.in.Terminals[ends[0]].Entrance, b.in.Terminals[ends[1]].Exit
		if start.Lanes < 1 || end.Lanes < 1 {
			return fmt.Errorf("missing directed diamond terminal mouths for %s to %s", ends[0], ends[1])
		}
		// The exit junction owns any change to the receiving road's lane count.
		a, z := start.Position, end.Position
		a.Z -= b.in.Center.Z
		z.Z -= b.in.Center.Z
		b.way(ends[0], ends[1], start.Lanes, "cross_street")
		w := &b.out.Ways[len(b.out.Ways)-1]
		w.LaneWidth = start.LaneWidth
		curve := road.QuinticHermite(a, z, start.Forward, end.Forward, z.Sub(a).Length()/5)
		w.Alignment = []geometry.Curve{curve}
	}
	b.out.Interchange.Name = b.in.ID + " diamond"
	return nil
}
