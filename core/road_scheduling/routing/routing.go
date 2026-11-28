package routing

import (
	"container/heap"
	"math"
	"sort"

	model "traffic/core/infrastructure/road"
)

// Step distinguishes the receiving connector from the lane needed at the next
// exit. A difference requires a physical lane change on this road, not a jump.
type Step struct {
	WayID     string `json:"way_id"`
	EntryLane int    `json:"entry_lane"`
	ExitLane  int    `json:"exit_lane"`
}

type Route struct {
	Steps []Step  `json:"steps"`
	Cost  float64 `json:"cost"`
}

func (r Route) Arrays() (ways []string, exits []int, entries []int) {
	for _, step := range r.Steps {
		ways = append(ways, step.WayID)
		exits = append(exits, step.ExitLane)
		entries = append(entries, step.EntryLane)
	}
	return
}

type Request struct {
	Start, Finish string
	StartLane     int // -1 permits any initial lane for a newly entering vehicle.
	BlockedFirst  string
	AllowDirect   bool
	Cost          func(*model.Way) float64
	// CanChange may authorize a lane change only when preparation distance is
	// available. The executor must still check gaps and perform the maneuver.
	CanChange func(way *model.Way, entry, exit int, initial bool) bool
}

type state struct {
	way      string
	lane     int
	departed bool // keeps a return to the initial road distinct from zero travel.
}
type edge struct {
	to   state
	exit int
}
type predecessor struct {
	from state
	edge edge
}

// Planner indexes traversable lane connections on the compiled road graph.
type Planner struct {
	g           *model.Graph
	connections map[state][]edge
}

func NewPlanner(g *model.Graph) *Planner {
	p := &Planner{g: g, connections: map[state][]edge{}}
	for _, w := range g.SortedWays() {
		n := g.Intersections[w.To]
		out := append([]*model.Way(nil), g.Outgoing[w.To]...)
		sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
		for lane := 0; lane < w.Lanes; lane++ {
			key := state{way: w.ID, lane: lane}
			for _, next := range out {
				m, ok := n.TrafficControl.Movement(w.ID, next.ID, lane)
				if !ok {
					continue
				}
				for _, c := range m.ConnectionsFrom(lane) {
					p.connections[key] = append(p.connections[key], edge{state{next.ID, c.ToLane, true}, lane})
				}
			}
		}
	}
	return p
}

type query struct {
	p     *Planner
	req   Request
	costs map[string]float64
}

func (p *Planner) Route(req Request) (Route, bool) {
	start, end := p.g.Ways[req.Start], p.g.Ways[req.Finish]
	if start == nil || end == nil || req.StartLane < -1 || req.StartLane >= start.Lanes {
		return Route{}, false
	}
	q := query{p: p, req: req, costs: map[string]float64{}}
	for _, w := range p.g.SortedWays() {
		cost := w.Length / math.Max(1, w.SpeedLimit)
		if req.Cost != nil {
			cost = req.Cost(w)
		}
		if cost <= 0 || math.IsNaN(cost) || math.IsInf(cost, 0) {
			return Route{}, false
		}
		q.costs[w.ID] = cost
	}
	dist := map[state]float64{}
	prev := map[state]predecessor{}
	queue := priorityQueue{}
	for lane := 0; lane < start.Lanes; lane++ {
		if req.StartLane >= 0 && lane != req.StartLane {
			continue
		}
		s := state{way: start.ID, lane: lane}
		dist[s] = 0
		heap.Push(&queue, item{s, 0})
	}
	settled := map[state]bool{}
	for queue.Len() > 0 {
		it := heap.Pop(&queue).(item)
		cur := it.s
		if settled[cur] || it.cost > dist[cur]+1e-9 {
			continue
		}
		settled[cur] = true
		if q.goal(cur) {
			var reversed []predecessor
			for cursor := cur; ; {
				v, ok := prev[cursor]
				if !ok {
					break
				}
				reversed = append(reversed, v)
				cursor = v.from
			}
			root := cur
			if len(reversed) > 0 {
				root = reversed[len(reversed)-1].from
			}
			r := Route{Cost: it.cost, Steps: []Step{{root.way, root.lane, root.lane}}}
			for i := len(reversed) - 1; i >= 0; i-- {
				e := reversed[i].edge
				r.Steps[len(r.Steps)-1].ExitLane = e.exit
				r.Steps = append(r.Steps, Step{e.to.way, e.to.lane, e.to.lane})
			}
			return r, true
		}
		for _, e := range q.neighbors(cur) {
			candidate := it.cost + q.costs[e.to.way]
			if old, ok := dist[e.to]; !settled[e.to] && (!ok || candidate < old-1e-9) {
				dist[e.to] = candidate
				prev[e.to] = predecessor{cur, e}
				heap.Push(&queue, item{e.to, candidate})
			}
		}
	}
	return Route{}, false
}

func (q *query) goal(s state) bool { return s.way == q.req.Finish && (s.departed || q.req.AllowDirect) }

func (q *query) neighbors(s state) []edge {
	w := q.p.g.Ways[s.way]
	var out []edge
	for exit := 0; exit < w.Lanes; exit++ {
		if exit != s.lane && (q.req.CanChange == nil || !q.req.CanChange(w, s.lane, exit, !s.departed)) {
			continue
		}
		for _, e := range q.p.connections[state{way: s.way, lane: exit}] {
			if !s.departed && e.to.way == q.req.BlockedFirst {
				continue
			}
			out = append(out, e)
		}
	}
	return out
}

type item struct {
	s    state
	cost float64
}
type priorityQueue []item

func (q priorityQueue) Len() int { return len(q) }
func (q priorityQueue) Less(i, j int) bool {
	if q[i].cost != q[j].cost {
		return q[i].cost < q[j].cost
	}
	a, b := q[i].s, q[j].s
	if a.way != b.way {
		return a.way < b.way
	}
	if a.lane != b.lane {
		return a.lane < b.lane
	}
	return !a.departed && b.departed
}
func (q priorityQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *priorityQueue) Push(v any)   { *q = append(*q, v.(item)) }
func (q *priorityQueue) Pop() any     { old := *q; v := old[len(old)-1]; *q = old[:len(old)-1]; return v }
