package roadscheduling

import (
	"fmt"
	"traffic/core/foundation"
	model "traffic/core/infrastructure/road"
	"traffic/core/operations/demand"
	"traffic/core/operations/metro"
)

// Command is the sole public mutation contract. Graph is an immutable host input;
// remote callers switch validated presets through the existing control endpoint.
type Command struct {
	Metro      metro.Config    `json:"metro,omitempty"`
	Demand     demand.Config   `json:"demand,omitempty"`
	Algorithms AlgorithmConfig `json:"algorithms,omitempty"`
	Kind       string          `json:"kind"`
	Population int             `json:"population,omitempty"`
	MaxPeople  int             `json:"max_population,omitempty"`
	Value      float64         `json:"value,omitempty"`
	Mode       string          `json:"mode,omitempty"`
	Taxi       TaxiConfig      `json:"taxi,omitempty"`
	Graph      *model.Graph    `json:"-"`
}
type Arrival struct {
	Kind       string
	Way        string
	RouteIndex int
	Task       int
}

func (s *Simulation) bindJournal() { s.journal.Stamp = s.stamp; s.journal.Tick = s.clock.Tick }
func (s *Simulation) QueueCommand(e foundation.Envelope[Command]) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.commands.Len() >= 4096 {
		return 0, fmt.Errorf("command queue is full")
	}
	if !e.Valid(s.stamp) {
		return 0, fmt.Errorf("stale command revision")
	}
	if e.Payload.Kind == "step" {
		return 0, fmt.Errorf("step is only valid as an immediate command")
	}
	if e.Due < s.clock.Tick {
		return 0, fmt.Errorf("command is in the past")
	}
	if e.Due > s.clock.Tick+1000000 {
		return 0, fmt.Errorf("command horizon exceeded")
	}

	e.Payload = copyCommand(e.Payload)
	return s.commands.Push(e), nil
}
func copyCommand(c Command) Command {
	for _, choice := range []*AlgorithmChoice{&c.Algorithms.Route, &c.Algorithms.Signal} {
		if choice.Parameters != nil {
			p := map[string]float64{}
			for k, v := range choice.Parameters {
				p[k] = v
			}
			choice.Parameters = p
		}
	}
	if c.Taxi.Parameters != nil {
		p := map[string]float64{}
		for k, v := range c.Taxi.Parameters {
			p[k] = v
		}
		c.Taxi.Parameters = p
	}
	return c
}
func (s *Simulation) Execute(c Command) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	seq := s.commands.Push(foundation.Envelope[Command]{Stamp: s.stamp, Due: s.clock.Tick, Payload: copyCommand(c)})
	return s.drainCommandsLocked()[seq]
}
func (s *Simulation) drainCommandsLocked() map[uint64]error {
	results := map[uint64]error{}
	for _, e := range s.commands.Drain(s.clock.Tick) {
		var err error
		if !e.Valid(s.stamp) {
			err = fmt.Errorf("stale command revision")
		} else {
			err = s.applyCommandLocked(e.Payload)
		}
		results[e.Sequence] = err
		if err == nil && e.Payload.Kind != "step" {
			s.stamp.World++
		}
		s.bindJournal()
		state := fmt.Sprintf("%d:%s:applied", e.Sequence, e.Payload.Kind)
		if err != nil {
			state = fmt.Sprintf("%d:%s:rejected:%s", e.Sequence, e.Payload.Kind, err)
		}
		s.journal.Record(s.clock.Time, "command", int(e.Entity), state)
	}
	return results
}
func (s *Simulation) applyCommandLocked(c Command) error {
	switch c.Kind {
	case "set_metro":
		return s.metro.Configure(c.Metro)
	case "set_taxi_config":
		return s.setTaxiConfigLocked(c.Taxi)
	case "set_demand":
		return s.setDemand(c.Demand)
	case "set_algorithms":
		return s.setAlgorithms(c.Algorithms)
	case "pause":
		s.setPausedLocked(true)
	case "resume":
		s.setPausedLocked(false)
	case "step":
		s.stepLocked(c.Value)
	case "reset":
		s.resetLockedCommand(c.Population)
	case "set_walk_speed":
		s.walkSpeed = c.Value
	case "set_time_scale":
		s.setTimeScaleLocked(c.Value)
	case "set_spacing":
		s.setSpacingLocked(c.Value)
	case "set_load":
		s.setLoadLocked(c.Population, c.Value, c.MaxPeople)
	case "set_graph":
		if c.Graph == nil {
			return fmt.Errorf("missing graph")
		}
		s.replaceGraphLocked(c.Graph)
	case "set_mode":
		return s.setModeLocked(c.Mode, c.Taxi)
	case "set_taxi_load":
		return s.setTaxiLoadLocked(c.Taxi.Fleet, c.Taxi.Demand)
	}
	return nil
}
func (s *Simulation) queueArrival(p *personState, kind string) {
	task := 0
	if s.taxi != nil {
		for _, v := range s.taxi.vehicles {
			if v.ID == p.id {
				task = v.OrderID
				break
			}
		}
	}
	s.arrivalsQueue.Push(foundation.Envelope[Arrival]{Stamp: s.stamp, Due: s.clock.Tick, Entity: foundation.EntityID(p.id), Payload: Arrival{kind, p.wayID, p.routeIndex, task}})
}
func (s *Simulation) commitArrivalsLocked() {
	people := map[int]*personState{}
	for _, p := range s.people {
		people[p.id] = p
	}
	for _, e := range s.arrivalsQueue.Drain(s.clock.Tick) {
		p := people[int(e.Entity)]
		a := e.Payload
		if !e.Valid(s.stamp) || p == nil || p.wayID != a.Way || p.routeIndex != a.RouteIndex {
			continue
		}
		if s.taxi != nil {
			valid := a.Task == 0
			for _, v := range s.taxi.vehicles {
				if v.ID == p.id {
					valid = v.OrderID == a.Task
					break
				}
			}
			if !valid {
				continue
			}
		}
		s.journal.Record(s.clock.Time, "arrival", p.id, a.Kind)
		if a.Kind == "destination" {
			s.exitLane(p)
		} else {
			s.transition(p)
		}
	}
}

func (s *Simulation) ReplaceGraph(g *model.Graph) {
	_ = s.Execute(Command{Kind: "set_graph", Graph: g})
}
func (s *Simulation) Reset(n int)     { _ = s.Execute(Command{Kind: "reset", Population: n}) }
func (s *Simulation) Step(dt float64) { _ = s.Execute(Command{Kind: "step", Value: dt}) }
func (s *Simulation) SetPaused(p bool) {
	kind := "resume"
	if p {
		kind = "pause"
	}
	_ = s.Execute(Command{Kind: kind})
}
func (s *Simulation) SetTimeScale(v float64) {
	_ = s.Execute(Command{Kind: "set_time_scale", Value: v})
}
func (s *Simulation) SetSpacing(v float64) { _ = s.Execute(Command{Kind: "set_spacing", Value: v}) }
func (s *Simulation) SetLoad(n int, r float64, max int) {
	_ = s.Execute(Command{Kind: "set_load", Population: n, MaxPeople: max, Value: r})
}
func (s *Simulation) SetMode(m string, c TaxiConfig) error {
	return s.Execute(Command{Kind: "set_mode", Mode: m, Taxi: c})
}
func (s *Simulation) SetTaxiLoad(n int, r float64) error {
	return s.Execute(Command{Kind: "set_taxi_load", Taxi: TaxiConfig{Fleet: n, Demand: r}})
}
