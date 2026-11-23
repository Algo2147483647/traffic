package communicationscheduling

import (
	"math"
	"sort"
	"traffic/internal/foundation"
	infra "traffic/internal/infrastructure/communications"
)

type queue struct {
	bits, offered, delivered, dropped, sinr float64
	estimated                               bool
}
type emitter struct {
	site   infra.Site
	sector infra.Sector
}

// Runtime is advanced only at committed simulation ticks. Published views are immutable.
type Runtime struct {
	layout                               *infra.Layout
	users                                map[string]*queue
	cells                                map[string]emitter
	view                                 *View
	last                                 float64
	activeTime                           float64
	offered, delivered, dropped, retired float64
}

func New(l *infra.Layout) *Runtime {
	if l == nil {
		return nil
	}
	r := &Runtime{layout: l, users: map[string]*queue{}, cells: map[string]emitter{}}
	for _, s := range l.Sites {
		for _, c := range s.Sectors {
			r.cells[c.ID] = emitter{s, c}
		}
	}
	return r
}
func (r *Runtime) Due(t float64) bool {
	return r.layout.Traffic != nil && t-r.last+1e-8 >= r.layout.Traffic.Interval
}
func (r *Runtime) Snapshot(st foundation.Stamp, t float64, p []Pose) *View {
	if r.view != nil && r.view.Stamp.Run == st.Run && r.view.Stamp.Topology == st.Topology {
		return r.view
	}
	return Observe(r.layout, st, t, p)
}
func (r *Runtime) efficiency(db float64) float64 {
	p := r.layout.Traffic
	return math.Min(p.MaxEfficiency, p.Efficiency*math.Log2(1+math.Pow(10, db/10)/p.Gap))
}

// fairBandwidth water-fills demand caps; unused shares return to the common pool.
func fairBandwidth(needs []float64, budget float64) []float64 {
	out := make([]float64, len(needs))
	ids := make([]int, len(needs))
	for i := range ids {
		ids[i] = i
	}
	sort.SliceStable(ids, func(i, j int) bool { return needs[ids[i]] < needs[ids[j]] })
	for j, i := range ids {
		out[i] = math.Min(needs[i], math.Max(0, budget)/float64(len(ids)-j))
		budget -= out[i]
	}
	return out
}
func (r *Runtime) Advance(st foundation.Stamp, t float64, poses []Pose) {
	if !r.Due(t) {
		return
	}
	dt := t - r.last
	r.activeTime += dt
	r.last = t
	p := r.layout.Traffic
	v := Observe(r.layout, st, t, poses)
	v.Interval = dt
	v.ActiveTime = r.activeTime
	v.Fidelity = "outdoor-fluid-downlink"
	v.Version = "2"
	seen := map[string]bool{}
	groups := map[string][]int{}
	for i := range v.Terminals {
		u := &v.Terminals[i]
		seen[u.ID] = true
		q, exists := r.users[u.ID]
		if !exists {
			q = &queue{}
			r.users[u.ID] = q
		} else {
			offered := p.OfferedRate * dt
			q.offered += offered
			r.offered += offered
			overflow := math.Max(0, q.bits+offered-p.QueueLimit)
			q.bits = math.Min(p.QueueLimit, q.bits+offered)
			q.dropped += overflow
			r.dropped += overflow
		}
		if u.Serving != "" && q.bits > 0 {
			groups[u.Serving] = append(groups[u.Serving], i)
		}
	}
	for id, q := range r.users {
		if !seen[id] {
			r.retired += q.bits
			delete(r.users, id)
		}
	}
	active := []string{}
	for id := range groups {
		active = append(active, id)
	}
	sort.Strings(active)
	for _, id := range active {
		ids := groups[id]
		c := r.cells[id].sector
		needs := make([]float64, len(ids))
		for j, i := range ids {
			u := v.Terminals[i]
			q := r.users[u.ID]
			db := u.Neighbours[0].SNR
			if q.estimated {
				db = q.sinr
			}
			needs[j] = q.bits / dt / math.Max(1e-12, r.efficiency(db))
		}
		allocated := fairBandwidth(needs, c.Bandwidth)
		start := c.Frequency - c.Bandwidth/2
		for j, i := range ids {
			v.Terminals[i].Allocated = allocated[j]
			v.Terminals[i].BandStart = start
			start += allocated[j]
		}
	}
	cellIndex := map[string]int{}
	for i, c := range v.Cells {
		cellIndex[c.ID] = i
	}
	intervalBits := 0.0
	for i := range v.Terminals {
		u := &v.Terminals[i]
		q := r.users[u.ID]
		if u.Allocated > 0 {
			own := r.cells[u.Serving]
			link, _ := Propagation(r.layout.Profile, own.site, own.sector, u.Pose)
			signal := link.Received * u.Allocated / own.sector.Bandwidth
			noise := link.Noise * u.Allocated / own.sector.Bandwidth
			for _, id := range active {
				if id == u.Serving {
					continue
				}
				other := r.cells[id]
				overlap := 0.0
				for _, j := range groups[id] {
					a := v.Terminals[j]
					overlap += math.Max(0, math.Min(u.BandStart+u.Allocated, a.BandStart+a.Allocated)-math.Max(u.BandStart, a.BandStart))
				}
				if overlap > 0 {
					l, ok := Propagation(r.layout.Profile, other.site, other.sector, u.Pose)
					if ok {
						u.Interference += l.Received * overlap / other.sector.Bandwidth
					}
				}
			}
			db := 10 * math.Log10(signal/(noise+u.Interference))
			u.SINR = &db
			q.sinr = db
			q.estimated = true
			bits := math.Min(q.bits, u.Allocated*r.efficiency(db)*dt)
			q.bits -= bits
			q.delivered += bits
			r.delivered += bits
			intervalBits += bits
			u.Throughput = bits / dt
			c := &v.Cells[cellIndex[u.Serving]]
			c.Allocated += u.Allocated
			c.Throughput += u.Throughput
			c.Delivered += bits
		}
		u.Queued = q.bits
		u.Offered = q.offered
		u.Delivered = q.delivered
		u.Dropped = q.dropped
		v.Queued += q.bits
	}
	totalBW, used := 0.0, 0.0
	for i := range v.Cells {
		c := &v.Cells[i]
		c.Utilization = c.Allocated / c.Bandwidth
		totalBW += c.Bandwidth
		used += c.Allocated
	}
	if totalBW > 0 {
		v.Utilization = used / totalBW
	}
	v.Throughput = intervalBits / dt
	v.Offered = r.offered
	v.Delivered = r.delivered
	v.Dropped = r.dropped
	v.Retired = r.retired
	v.AverageThroughput = r.delivered / r.activeTime
	v.Conserved = math.Abs(v.Offered-v.Delivered-v.Dropped-v.Retired-v.Queued) <= math.Max(1e-5, v.Offered*1e-10)
	r.view = v
}

// Skip is O(1): no poses, association, queues, spectrum or statistics are evaluated.
// Advancing the time anchor prevents catch-up traffic after a suspended interval.
func (r *Runtime) Skip(t float64) { r.last = t }
