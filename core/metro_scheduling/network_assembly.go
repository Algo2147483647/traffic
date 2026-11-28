package metroscheduling

import (
	"fmt"
	"math"
	track "traffic/core/infrastructure/metro"
	"traffic/core/utils/clone"
)

func NewNetwork(l *Layout, c Config) *Runtime {
	root := &Runtime{config: c, layout: l}
	gates := map[crossingSite]*crossingGate{}
	for _, original := range l.Lines {
		spec := clone.Value(original)
		if target, ok := c.LinePositions[fmt.Sprint(spec.ID)]; ok {
			translateSpec(&spec, target.Sub(spec.Route[0]))
		}
		local := c
		local.Demand = c.Demand / float64(len(l.Lines))
		local.Seed += int64(spec.ID) * 101
		r := newRuntime(spec.Stations, local, false)
		r.layout = l
		if floor, ok := c.LineLayers[fmt.Sprint(spec.ID)]; ok {
			spec.Layer = floor
		}
		copy := spec
		r.spec = &copy
		r.lineID = spec.ID
		if gates[siteOf(&spec, Point{})] == nil {
			gates[siteOf(&spec, Point{})] = &crossingGate{}
		}
		r.gate = gates[siteOf(&spec, Point{})]
		r.chain = track.Chain(spec.Route)
		if spec.Circular {
			r.initCircular()
		} else {
			r.initDirectional()
		}
		for i := range r.platforms {
			r.platforms[i] = [2]int{}
		}
		for _, t := range r.trains {
			r.platforms[t.Station][r.platform(t.Station, t.Direction)] = t.ID
			t.Length = float64(t.carCount) * l.CarLength
			t.routeDistance = spec.Stops[t.Station][directionIndex(t.Direction)]
			t.Position = r.directionPose(t.Direction, t.routeDistance).Position
		}
		root.lines = append(root.lines, r)
	}
	if err := root.configurePlacement(c); err != nil {
		panic(err)
	}
	root.initTransfers()
	plans, err := root.servicePlans(c)
	if err != nil {
		panic(err)
	}
	root.applyServicePlans(plans)
	return root
}
func directionIndex(d int) int {
	if d < 0 {
		return 1
	}
	return 0
}
func (r *Runtime) carLength() float64 {
	if r.layout != nil {
		return r.layout.CarLength
	}
	return 22.8
}

// A line without a crossing must never share a gate merely because its origin matches.
type crossingSite struct {
	Position     Point
	IsolatedLine int
}

func siteOf(spec *track.LineSpec, delta Point) crossingSite {
	if spec.CrossingStation < 0 {
		return crossingSite{IsolatedLine: spec.ID + 1}
	}
	return crossingSite{Position: spec.Stations[spec.CrossingStation].Add(delta)}
}
func (r *Runtime) floor() int {
	if r.spec != nil {
		return r.spec.Layer
	}
	return -1
}
func (r *Runtime) crossing() int {
	if r.spec != nil {
		return r.spec.CrossingStation
	}
	return 2
}
func (r *Runtime) pose(d float64) CarPose { return track.SamplePose(r.spec.Route, r.chain, d) }
func (r *Runtime) directionPose(direction int, d float64) CarPose {
	if r.circular() && direction < 0 {
		return track.SamplePose(r.spec.ReverseRoute, r.reverseChain, d)
	}
	return r.pose(d)
}
func (r *Runtime) turn(t *train, dt float64) {
	remaining := t.Authority - t.Distance
	target := math.Min(r.spec.LoopSpeed/3.6, math.Sqrt(dt*dt+2*math.Max(0, remaining))-dt)
	t.Speed = math.Max(0, math.Min(t.Speed+dt, math.Max(t.Speed-dt, target)))
	step := math.Min(remaining, t.Speed*dt)
	t.Distance += step
	t.routeDistance += step
	t.Position = r.directionPose(t.Direction, t.routeDistance).Position
	// Once the tail clears the arrival berth, an incoming train may use it.
	// The departure berth remains reserved for this entire terminal circuit.
	if t.Distance >= t.Length {
		p := r.platform(t.Station, -t.Direction)
		if r.platforms[t.Station][p] == t.ID {
			r.platforms[t.Station][p] = 0
		}
	}
	if t.Authority-t.Distance < 1e-5 {
		t.routeDistance = r.spec.Stops[t.Station][directionIndex(t.Direction)]
		t.Position = r.directionPose(t.Direction, t.routeDistance).Position
		t.State = "dwelling"
		t.needsLoop = false
		t.Speed = 0
		t.Authority = 0
		t.arrived = r.time
		t.scheduled = r.time
	}
}
func translateSpec(s *LineSpec, d Point) {
	for i := range s.Route {
		s.Route[i] = s.Route[i].Add(d)
	}
	for i := range s.ReverseRoute {
		s.ReverseRoute[i] = s.ReverseRoute[i].Add(d)
	}
	for i := range s.Stations {
		s.Stations[i] = s.Stations[i].Add(d)
	}
}
func (r *Runtime) configurePlacement(c Config) error {
	targets := map[int]Point{}
	gates := map[crossingSite]*crossingGate{}
	for _, line := range r.lines {
		d := Point{}
		if target, ok := c.LinePositions[fmt.Sprint(line.lineID)]; ok {
			d = target.Sub(line.spec.Route[0])
		}
		targets[line.lineID] = d
		site := siteOf(line.spec, d)
		if gates[site] == nil {
			gates[site] = &crossingGate{}
		}
		owner := line.gate.owner
		if owner != 0 && owner/100 == line.lineID {
			if gates[site].owner != 0 && gates[site].owner != owner {
				return fmt.Errorf("crossing occupied: cannot combine active track positions")
			}
			gates[site].owner = owner
		}
	}
	for _, line := range r.lines {
		d := targets[line.lineID]
		translateSpec(line.spec, d)
		for i := range line.stations {
			line.stations[i].Position = line.stations[i].Position.Add(d)
		}
		for _, t := range line.trains {
			t.Position = t.Position.Add(d)
		}
		if layer, ok := c.LineLayers[fmt.Sprint(line.lineID)]; ok {
			line.spec.Layer = layer
		}
		line.gate = gates[siteOf(line.spec, Point{})]
	}
	return nil
}
