package road

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	model "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/compile"
	"traffic/core/infrastructure/road/geometry"
	facility "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
)

type boundPort struct {
	model.PortConfig
	input      bool
	index      int
	seam, slot string
	inner      maths.Vec3
}

func expandScene(ctx context.Context, c model.CityConfig, generate facility.Generator) (model.CityConfig, error) {
	anchors := map[string]string{}
	for id, n := range c.Intersections {
		if n.Interchange == "" {
			continue
		}
		if _, ok := c.Interchanges[n.Interchange]; !ok || anchors[n.Interchange] != "" {
			return c, fmt.Errorf("invalid interchange anchor %s at %s", n.Interchange, id)
		}
		anchors[n.Interchange] = id
	}
	byWay := map[string]int{}
	for i, w := range c.Ways {
		if _, ok := byWay[w.ID]; ok {
			return c, fmt.Errorf("duplicate road %s", w.ID)
		}
		byWay[w.ID] = i
	}
	starts, ends := map[int]*boundPort{}, map[int]*boundPort{}
	groups := map[string][]*boundPort{}
	for _, id := range slices.Sorted(maps.Keys(c.Interchanges)) {
		spec := c.Interchanges[id]
		anchor := anchors[id]
		if anchor == "" || spec.SpeedLimit <= 0 {
			return c, fmt.Errorf("interchange %s needs an anchor and positive speed limit", id)
		}
		for _, p := range spec.Ports {
			i, ok := byWay[p.Way]
			if !ok {
				return c, fmt.Errorf("%s: unknown road %s", id, p.Way)
			}
			w := c.Ways[i]
			incoming := w.To == anchor
			if incoming == (w.From == anchor) {
				return c, fmt.Errorf("%s: ambiguous or unrelated road %s", id, p.Way)
			}
			if p.Direction.XY().Length() < 1e-9 || p.ApproachReach <= 0 || p.Lanes < 1 || p.LaneWidth <= 0 || math.Abs(p.Direction.Length()-1) > 1e-6 || math.Abs(p.Up.Length()-1) > 1e-6 || math.Abs(p.Direction.Dot(p.Up)) > 1e-6 {
				return c, fmt.Errorf("%s/%s: invalid port dimensions or frame", id, p.Way)
			}
			bindings := starts
			sign := -1.
			if incoming {
				bindings = ends
				sign = 1
			}
			if bindings[i] != nil {
				return c, fmt.Errorf("%s/%s: duplicate port", id, p.Way)
			}
			b := &boundPort{PortConfig: p, index: i, input: incoming, seam: id + "/port/" + p.Way, inner: p.Position.Add(p.Direction.Mul(sign * p.ApproachReach))}
			bindings[i] = b
			groups[id] = append(groups[id], b)
		}
	}
	for i := range c.Ways {
		w := &c.Ways[i]
		a, b := c.Intersections[w.From], c.Intersections[w.To]
		if a == nil || b == nil {
			return c, fmt.Errorf("%s: unknown endpoint", w.ID)
		}
		start, end := a.Position, b.Position
		if starts[i] != nil {
			start = starts[i].Position
		} else if a.Interchange != "" {
			return c, fmt.Errorf("%s/%s: missing exit port", a.Interchange, w.ID)
		}
		if ends[i] != nil {
			end = ends[i].Position
		} else if b.Interchange != "" {
			return c, fmt.Errorf("%s/%s: missing entrance port", b.Interchange, w.ID)
		}
		if len(w.Alignment) == 0 {
			delta := end.Sub(start)
			if delta.Length() < 1e-9 {
				return c, fmt.Errorf("%s: coincident endpoints require explicit geometry", w.ID)
			}
			t, u := delta.Unit(), delta.Unit()
			if starts[i] != nil {
				t = starts[i].Direction
			}
			if ends[i] != nil {
				u = ends[i].Direction
			}
			w.Alignment = []geometry.Curve{model.QuinticHermite(start, end, t, u, delta.Length()/5)}
		}
		for k, p := range []*boundPort{starts[i], ends[i]} {
			idx, pos := 0, start
			if k == 1 {
				idx = len(w.Alignment) - 1
				pos = end
			}
			v, d, _ := w.Alignment[idx].Eval(float64(k))
			if v.Sub(pos).Length() > 1e-4 || p != nil && (d.Length() < 1e-9 || d.Unit().Dot(p.Direction) < .99999) {
				return c, fmt.Errorf("%s: incompatible geometry at endpoint %d", w.ID, k)
			}
			if p != nil {
				ang := portBank(p.Direction, p.Up)
				if k == 0 {
					w.Alignment[idx].BankStart = ang
				} else {
					w.Alignment[idx].BankEnd = ang
				}
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(c.Interchanges)) {
		if err := ctx.Err(); err != nil {
			return c, err
		}
		if err := expandFacility(ctx, &c, id, anchors[id], groups[id], generate); err != nil {
			return c, fmt.Errorf("interchange %s: %w", id, err)
		}
	}
	return c, nil
}

func portBank(t, up maths.Vec3) float64 {
	side := maths.Vec3{X: -t.Y, Y: t.X}.Unit()
	return math.Atan2(-up.Dot(side), up.Dot(t.Cross(side)))
}

// Number the four through directions by cyclic order in the actual port frame.
// The outgoing cycle may start on either side of the reference heading.
func fourDirections(ports []*boundPort, reference *boundPort) (map[*boundPort]int, error) {
	var entries, exits []*boundPort
	for _, p := range ports {
		if p.input {
			entries = append(entries, p)
		} else {
			exits = append(exits, p)
		}
	}
	if len(entries) != 4 || len(exits) != 4 {
		return nil, fmt.Errorf("expected four entrances and four exits")
	}
	heading := func(p *boundPort) float64 { return math.Atan2(p.Direction.Y, p.Direction.X) }
	order := func(ports []*boundPort) {
		sort.SliceStable(ports, func(i, j int) bool { return heading(ports[i]) < heading(ports[j]) })
	}
	order(entries)
	order(exits)
	first := slices.Index(entries, reference)
	slots := map[*boundPort]int{}
	for i, p := range entries {
		slots[p] = (i - first + 4) % 4
	}
	best, score := 0, math.Inf(-1)
	for shift := 0; shift < 4; shift++ {
		sum := 0.
		for i, p := range entries {
			sum += math.Cos(heading(p) - heading(exits[(i+shift)%4]))
		}
		if sum > score {
			best, score = shift, sum
		}
	}
	for i, p := range entries {
		slots[exits[(i+best)%4]] = slots[p]
	}
	return slots, nil
}

func expandFacility(ctx context.Context, c *model.CityConfig, id, anchor string, ports []*boundPort, generate facility.Generator) error {
	spec := c.Interchanges[id]
	center := c.Intersections[anchor].Position
	sort.Slice(ports, func(i, j int) bool { return ports[i].Way < ports[j].Way })
	var main *boundPort
	for _, p := range ports {
		if p.input && (main == nil || p.Lanes > main.Lanes || p.Lanes == main.Lanes && p.inner.Sub(center).XY().Length() > main.inner.Sub(center).XY().Length()) {
			main = p
		}
	}
	if spec.Type == "diamond" {
		if raw, ok := spec.GeometryParams["mainline_way"]; ok {
			var way string
			if err := json.Unmarshal(raw, &way); err != nil {
				return err
			}
			main = nil
			for _, p := range ports {
				if p.Way == way && p.input {
					main = p
					break
				}
			}
			if main == nil {
				return fmt.Errorf("mainline_way %q must bind an incoming port", way)
			}
		}
	}
	required := 8
	if spec.Type == "trumpet" {
		required = 6
	}
	if len(ports) != required {
		return fmt.Errorf("%s requires %d directed ports, got %d", spec.Type, required, len(ports))
	}
	if main == nil {
		return fmt.Errorf("missing incoming roads")
	}
	roles := map[string]string{}
	if spec.Type == "trumpet" && spec.GeometryParams["arms"] != nil {
		var arms map[string]struct{ In, Out string }
		var line []string
		if json.Unmarshal(spec.GeometryParams["arms"], &arms) != nil || json.Unmarshal(spec.GeometryParams["mainline"], &line) != nil || len(arms) != 3 || len(line) != 2 || line[0] == line[1] {
			return fmt.Errorf("%s: invalid three-arm role mapping", id)
		}
		for role, pair := range arms {
			tag := "S"
			if role == line[0] {
				tag = "W"
			} else if role == line[1] {
				tag = "E"
			}
			for _, port := range ports {
				if port.input && port.Way == pair.In || !port.input && port.Way == pair.Out {
					if roles[port.Way] != "" {
						return fmt.Errorf("%s: overlapping arms", id)
					}
					roles[port.Way] = tag
					if tag == "W" && port.input {
						main = port
					}
				}
			}
		}
		if len(roles) != 6 || arms[line[0]].In == "" || arms[line[1]].In == "" {
			return fmt.Errorf("%s: incomplete arm mapping", id)
		}
	}
	axis := main.Direction.XY().Unit()
	if axis.Length() == 0 {
		return fmt.Errorf("vertical approach")
	}
	side := maths.Vec3{X: -axis.Y, Y: axis.X}
	constraints := c.SpatialConstraints
	raw, err := json.Marshal(spec.GeometryParams)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, &constraints); err != nil {
		return err
	}
	cond := facility.DesignConditions{MainlineLanes: main.Lanes, CollectorLanes: 2, LaneWidth: main.LaneWidth, SpeedLimit: spec.SpeedLimit}
	for _, p := range ports {
		delta := p.inner.Sub(center).XY()
		if math.Abs(axis.Dot(p.Direction.XY().Unit())) > .7 {
			cond.ApproachReach = math.Max(cond.ApproachReach, math.Abs(delta.Dot(axis)))
			cond.CarriagewayOffset = math.Max(cond.CarriagewayOffset, math.Abs(delta.Dot(side)))
		} else {
			cond.BranchReach = math.Max(cond.BranchReach, math.Abs(delta.Dot(side)))
		}
	}
	if cond.CarriagewayOffset < .01 {
		cond.CarriagewayOffset = main.LaneWidth * float64(main.Lanes) / 2
	}
	if spec.Type == "trumpet" {
		for _, p := range ports {
			if math.Abs(axis.Dot(p.Direction.XY().Unit())) < .7 && p.inner.Sub(center).Dot(side) < 0 {
				axis = axis.Mul(-1)
				side = side.Mul(-1)
				break
			}
		}
	}
	cond.Rotation = math.Atan2(axis.Y, axis.X)
	if val := spec.GeometryParams["collector_lanes"]; val != nil {
		if err := json.Unmarshal(val, &cond.CollectorLanes); err != nil {
			return err
		}
	}
	in := facility.Input{ID: id, Type: spec.Type, Center: center, Direction: axis, Conditions: &cond, Constraints: constraints}
	var slots map[*boundPort]int
	if spec.Type == "stack" || spec.Type == "cloverleaf" {
		slots, err = fourDirections(ports, main)
		if err != nil {
			return err
		}
	}
	if spec.Type == "trumpet" {
		for key, target := range map[string]*float64{"right_turn_mainline_station": &cond.RightTurnMainlineStation, "right_turn_branch_station": &cond.RightTurnBranchStation} {
			if raw, ok := spec.GeometryParams[key]; ok {
				if err := json.Unmarshal(raw, target); err != nil || *target <= 0 {
					return fmt.Errorf("%s must be a positive distance", key)
				}
			}
		}
	}
	unique := map[string]*boundPort{}
	used := map[string]bool{}
	for _, p := range ports {
		t := p.Direction.XY().Unit()
		suffix := "out"
		if p.input {
			suffix = "in"
		}
		switch spec.Type {
		case "stack", "cloverleaf":
			k := slots[p]
			p.slot = fmt.Sprintf("%s_S%d_%s", id, k, suffix)
			if spec.Type == "cloverleaf" {
				p.slot = fmt.Sprintf("%s_D%d_%s", id, k, suffix)
			}
		case "diamond":
			label := "outbound"
			if math.Abs(t.Dot(axis)) > .7 {
				if t.Dot(axis) < 0 {
					label = "inbound"
				}
			} else {
				suffix = "terminal"
				if p.inner.Sub(center).Dot(side) < 0 {
					label = "inbound"
				}
			}
			p.slot = id + "_" + label + "_" + suffix
		case "trumpet":
			label := "S"
			if math.Abs(t.Dot(axis)) > .7 {
				label = "E"
				if p.inner.Sub(center).Dot(axis) < 0 {
					label = "W"
				}
			}
			if role := roles[p.Way]; role != "" {
				label = role
			}
			p.slot = id + "_" + label + "_" + suffix
		default:
			return fmt.Errorf("unknown type %q", spec.Type)
		}
		if suffix == "terminal" {
			if in.Terminals == nil {
				in.Terminals = make(map[string]facility.TerminalMouths)
			}
			pair := in.Terminals[p.slot]
			mouth := facility.SpatialPort{Position: p.inner, Forward: p.Direction, Up: p.Up, Lanes: p.Lanes, LaneWidth: p.LaneWidth}
			if p.input {
				pair.Entrance = mouth
			} else {
				pair.Exit = mouth
			}
			in.Terminals[p.slot] = pair
		}
		key := fmt.Sprintf("%s/%t", p.slot, p.input)
		if used[key] {
			return fmt.Errorf("road %s duplicates the %s interface", p.Way, p.slot)
		}
		used[key] = true
		if prior := unique[p.slot]; prior != nil {
			if suffix != "terminal" || prior.input == p.input {
				return fmt.Errorf("incompatible ports %s and %s", prior.Way, p.Way)
			}
			for i := range in.Ports {
				if in.Ports[i].ID == p.slot {
					in.Ports[i].Position = prior.inner.Add(p.inner).Mul(.5)
					break
				}
			}
			continue
		}
		unique[p.slot] = p
		in.Ports = append(in.Ports, facility.SpatialPort{ID: p.slot, Position: p.inner, Forward: p.Direction, Up: p.Up, Lanes: p.Lanes, LaneWidth: p.LaneWidth, PositionOnly: suffix == "terminal"})
	}
	for _, p := range ports {
		if math.Abs(p.Direction.Z)/p.Direction.XY().Length() > constraints.MaxGrade {
			return fmt.Errorf("%s: adapter grade exceeds %g", p.Way, constraints.MaxGrade)
		}
	}
	in.Assess = func(result facility.Result) error {
		return compile.AssessFacility(result.Nodes, result.Ways, constraints, NewRegion(), c.Simulation.Intersection)
	}
	out, err := generate(ctx, in)
	if err != nil {
		return err
	}
	for nodeID, n := range out.Nodes {
		if c.Intersections[nodeID] != nil {
			return fmt.Errorf("node collision %s", nodeID)
		}
		c.Intersections[nodeID] = n
	}
	for _, w := range out.Ways {
		w.SpeedLimit = spec.SpeedLimit
		c.Ways = append(c.Ways, w)
	}
	for _, p := range ports {
		n := out.Nodes[p.slot]
		// A terminal joins two distinct carriageway mouths in one paved junction.
		terminal := spec.Type == "diamond" && strings.HasSuffix(p.slot, "_terminal")
		if n == nil || !terminal && n.Position.Sub(p.inner).Length() > 1e-4 {
			return fmt.Errorf("%s: inner boundary mismatch for %s", p.Way, p.slot)
		}
		if c.Intersections[p.seam] != nil {
			return fmt.Errorf("port collision %s", p.seam)
		}
		c.Intersections[p.seam] = &junction.IntersectionConfig{Position: p.Position, Interchange: id, Traffic: signals.TrafficControlConfig{Mode: "flow", GeneratedConnections: true}}
		w := &c.Ways[p.index]
		from, to := p.slot, p.seam
		a, b := p.inner, p.Position
		if p.input {
			w.To = p.seam
			from, to = p.seam, p.slot
			a, b = p.Position, p.inner
		} else {
			w.From = p.seam
		}
		speed := &model.SpeedTransition{Start: spec.SpeedLimit, End: w.SpeedLimit}
		if p.input {
			speed.Start, speed.End = speed.End, speed.Start
		}
		access := false
		bank := portBank(p.Direction, p.Up)
		adapter := model.WayConfig{WayAttributes: model.WayAttributes{From: from, To: to, Lanes: p.Lanes, LaneWidth: p.LaneWidth, SpeedLimit: spec.SpeedLimit}, ID: p.seam + "/adapt", Role: "adapter", SpeedTransition: speed, TripAccess: &access, Alignment: []geometry.Curve{{Controls: []maths.Vec3{a, b}, BankStart: bank, BankEnd: bank}}}
		if w.Lanes != p.Lanes || w.LaneWidth != p.LaneWidth {
			mid := a.Add(b).Mul(.5)
			node := p.seam + "/transition"
			if c.Intersections[node] != nil {
				return fmt.Errorf("node collision %s", node)
			}
			c.Intersections[node] = &junction.IntersectionConfig{Position: mid, Interchange: id, Traffic: signals.TrafficControlConfig{Mode: "flow", GeneratedConnections: true}}
			first := adapter
			first.ID += "/start"
			first.To = node
			adapter.From = node
			first.Alignment = []geometry.Curve{{Controls: []maths.Vec3{a, mid}, BankStart: bank, BankEnd: bank}}
			adapter.Alignment = []geometry.Curve{{Controls: []maths.Vec3{mid, b}, BankStart: bank, BankEnd: bank}}
			if p.input {
				first.Lanes, first.LaneWidth = w.Lanes, w.LaneWidth
			} else {
				adapter.Lanes, adapter.LaneWidth = w.Lanes, w.LaneWidth
			}
			middle := (speed.Start + speed.End) / 2
			first.SpeedTransition = &model.SpeedTransition{Start: speed.Start, End: middle}
			adapter.SpeedTransition = &model.SpeedTransition{Start: middle, End: speed.End}
			c.Ways = append(c.Ways, first)
		}
		c.Ways = append(c.Ways, adapter)
	}
	delete(c.Intersections, anchor)
	built := out.Interchange.InterchangeConfig
	built.Name = spec.Name
	built.Ports = spec.Ports
	c.Interchanges[id] = built
	return nil
}
