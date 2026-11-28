package journey

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"sort"
	track "traffic/internal/infrastructure/metro"
	road "traffic/internal/infrastructure/road"
)

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}
type Request struct {
	Origin      Point `json:"origin"`
	Destination Point `json:"destination"`
}
type Leg struct {
	Mode    string  `json:"mode"`
	Label   string  `json:"label"`
	Seconds float64 `json:"seconds"`
	Points  []Point `json:"points"`
}
type Result struct {
	Seconds     float64  `json:"seconds"`
	Legs        []Leg    `json:"legs"`
	Assumptions []string `json:"assumptions"`
	Algorithm   string   `json:"algorithm"`
}
type edge struct {
	to  int
	leg Leg
}
type network struct {
	owned map[int]bool // non-nil for copy-on-write request overlays
	nodes []Point
	adj   [][]edge
}

func (n *network) node(p Point) int {
	n.nodes = append(n.nodes, p)
	n.adj = append(n.adj, nil)
	return len(n.nodes) - 1
}
func (n *network) link(a, b int, mode, label string, seconds float64, points []Point) {
	if n.owned != nil && !n.owned[a] {
		n.adj[a] = append([]edge(nil), n.adj[a]...)
		n.owned[a] = true
	}
	if points == nil {
		points = []Point{n.nodes[a], n.nodes[b]}
	}
	n.adj[a] = append(n.adj[a], edge{b, Leg{mode, label, math.Max(.001, seconds), points}})
}
func distance(a, b Point) float64 {
	return math.Sqrt(math.Pow(a.X-b.X, 2) + math.Pow(a.Y-b.Y, 2) + math.Pow(a.Z-b.Z, 2))
}
func sample(w *road.Way, d float64, lane int) Point {
	p, _ := w.Sample(d, lane)
	z := w.StartElevation + (w.EndElevation-w.StartElevation)*d/math.Max(1, w.Length)
	return Point{p.X, p.Y, z}
}

type laneKey struct {
	way  string
	lane int
}
type access struct {
	node  int
	board bool
}

// Plan performs a read-only static earliest-arrival query. It never advances a runtime.
// Road service is a taxi abstraction, not a private car carried onto a train.
func Plan(ctx context.Context, g *road.Graph, r Request) (Result, error) {
	for _, p := range []Point{r.Origin, r.Destination} {
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || p.Z != 0 {
			return Result{}, fmt.Errorf("endpoints must be finite ground coordinates")
		}
		if p.X < g.Bounds.MinX || p.X > g.Bounds.MaxX || p.Y < g.Bounds.MinY || p.Y > g.Bounds.MaxY {
			return Result{}, fmt.Errorf("endpoint outside map bounds")
		}
	}
	base, err := road.Derived(ctx, g, "static-journey-v1", func(ctx context.Context) (*prepared, error) { return prepare(ctx, g) })
	if err != nil {
		return Result{}, err
	}
	// Copy adjacency headers; link detaches only modified lists. Geometry stays shared
	// and read-only; result geometry is detached by shortest().
	n := network{nodes: append([]Point(nil), base.n.nodes...), adj: append([][]edge(nil), base.n.adj...), owned: map[int]bool{}}
	source, target := 0, 1
	n.nodes[source] = r.Origin
	n.nodes[target] = r.Destination
	connectAccess(&n, []int{source, target}, base.accesses)
	for _, a := range []int{source, target} {
		for _, b := range base.ground {
			d := distance(n.nodes[a], n.nodes[b])
			if d <= 1500 {
				n.link(a, b, "walk", "Estimated walking access", d/1.4, nil)
				n.link(b, a, "walk", "Estimated walking access", d/1.4, nil)
			}
		}
	}
	if d := distance(r.Origin, r.Destination); d <= 1500 {
		n.link(source, target, "walk", "Estimated walking access", d/1.4, nil)
		n.link(target, source, "walk", "Estimated walking access", d/1.4, nil)
	}
	result, err := n.shortest(ctx, source, target)
	if err != nil {
		return result, err
	}
	result.Algorithm = "static-multimodal-dijkstra-v1"
	result.Assumptions = []string{"Minimum estimated time on the bounded access graph; not live traffic or capacity routing.", "Road = taxi; 120 s pickup, free-flow speed, 15 s per signal; no taxi availability guarantee.", "Walking = straight-line estimate at 1.4 m/s; 1500 m access radius, nearest 8 road lane endpoints per direction.", "Metro = preset speed/headway; half-headway boarding wait, dwell and 1 m/s² acceleration; explicit station transfers."}
	return result, nil
}

type prepared struct {
	n        network
	ground   []int
	accesses []access
}

func prepare(ctx context.Context, g *road.Graph) (*prepared, error) {
	n := network{}
	n.node(Point{})
	n.node(Point{}) // reserved request endpoint IDs
	starts, ends := map[laneKey]int{}, map[laneKey]int{}
	accesses := []access{}
	ways := g.SortedWays()
	for _, w := range ways {
		for lane := 0; lane < w.Lanes; lane++ {
			k := laneKey{w.ID, lane}
			starts[k] = n.node(sample(w, 0, lane))
			ends[k] = n.node(sample(w, w.Length, lane))
			if w.TripAccess && w.Structure == "ground" && w.StartElevation == 0 && w.EndElevation == 0 {
				accesses = append(accesses, access{starts[k], true}, access{ends[k], false})
			}
		}
	}
	for _, w := range ways {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for entry := 0; entry < w.Lanes; entry++ {
			for exit := 0; exit < w.Lanes; exit++ {
				if entry != exit && w.Length < 60*float64(abs(entry-exit)) {
					continue
				}
				pts := []Point{}
				for i := 0; i <= 12; i++ {
					d := w.Length * float64(i) / 12
					p := sample(w, d, entry)
					q := sample(w, d, exit)
					t := float64(i) / 12
					pts = append(pts, Point{p.X + (q.X-p.X)*t, p.Y + (q.Y-p.Y)*t, p.Z})
				}
				n.link(starts[laneKey{w.ID, entry}], ends[laneKey{w.ID, exit}], "road", w.ID, w.Length/math.Max(.1, w.SpeedLimit)+float64(abs(entry-exit))*2, pts)
			}
			for _, next := range g.Outgoing[w.To] {
				m, ok := g.Intersections[w.To].TrafficControl.Movement(w.ID, next.ID, entry)
				if !ok {
					continue
				}
				for _, c := range m.ConnectionsFrom(entry) {
					a, b := ends[laneKey{w.ID, entry}], starts[laneKey{next.ID, c.ToLane}]
					delay := 0.
					if g.Intersections[w.To].TrafficControl.Mode != "flow" {
						delay = 15
					}
					n.link(a, b, "road", "Junction "+w.To, distance(n.nodes[a], n.nodes[b])/8+delay, nil)
				}
			}
		}
	}
	// A bounded ground-access model; the bound and waiting assumptions are published.
	ground := []int{}
	if l := g.Metro; l != nil {
		platforms := map[[2]int]int{}
		grounds := map[[2]int]int{}
		for _, line := range l.Lines {
			for i, p := range line.Stations {
				z := line.Elevation
				if z == 0 {
					z = float64(line.Layer) * 5
				}
				k := [2]int{line.ID, i}
				platforms[k] = n.node(Point{p.X, p.Y, z})
				grounds[k] = n.node(Point{p.X, p.Y, 0})
				ground = append(ground, grounds[k])
				seconds := 60 + math.Abs(z)/.7
				n.link(grounds[k], platforms[k], "walk", "Station entrance", seconds, nil)
				n.link(platforms[k], grounds[k], "walk", "Station exit", seconds, nil)
			}
		}
		for _, line := range l.Lines {
			for _, dir := range []int{1, -1} {
				onboard := make([]int, len(line.Stations))
				for i := range onboard {
					k := [2]int{line.ID, i}
					onboard[i] = n.node(n.nodes[platforms[k]])
					n.link(platforms[k], onboard[i], "wait", fmt.Sprintf("Board %s (%+d)", line.Name, dir), l.Defaults.Headway/2, nil)
					n.link(onboard[i], platforms[k], "walk", "Alight "+line.Name, 5, nil)
				}
				route := line.Route
				if dir < 0 && line.Circular {
					route = line.ReverseRoute
				}
				chain := track.Chain(route)
				if len(chain) == 0 {
					continue
				}
				total := chain[len(chain)-1]
				di := 0
				if dir < 0 {
					di = 1
				}
				for i := range onboard {
					j := i + dir
					if j < 0 || j >= len(onboard) {
						if !line.Circular {
							continue
						}
						j = (j + len(onboard)) % len(onboard)
					}
					from, to := line.Stops[i][di], line.Stops[j][di]
					length := to - from
					if length < 0 {
						length += total
					}
					pts := []Point{}
					for s := 0; s <= 32; s++ {
						d := math.Mod(from+length*float64(s)/32, total)
						p := track.SamplePose(route, chain, d).Position
						pts = append(pts, Point{p.X, p.Y, n.nodes[onboard[i]].Z})
					}
					v := math.Max(1, l.Defaults.MaxSpeed/3.6)
					acc := 1.
					run := 2 * math.Sqrt(length/acc)
					if length > v*v/acc {
						run = length/v + v/acc
					}
					n.link(onboard[i], onboard[j], "metro", fmt.Sprintf("%s (%+d)", line.Name, dir), run+l.Defaults.Dwell, pts)
				}
			}
		}
		for _, t := range l.Transfers {
			a, ok := platforms[t.A]
			b, ok2 := platforms[t.B]
			if ok && ok2 {
				n.link(a, b, "transfer", t.Name, t.Seconds, nil)
				n.link(b, a, "transfer", t.Name, t.Seconds, nil)
			}
		}
	}
	connectAccess(&n, ground, accesses)
	// Walk links do not imply roads/rails crossing at the same coordinate connect.
	for i, a := range ground {
		for _, b := range ground[i+1:] {
			d := distance(n.nodes[a], n.nodes[b])
			if d <= 1500 {
				n.link(a, b, "walk", "Estimated walking access", d/1.4, nil)
				n.link(b, a, "walk", "Estimated walking access", d/1.4, nil)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &prepared{n: n, ground: ground, accesses: accesses}, nil
}
func connectAccess(n *network, ground []int, accesses []access) {
	for _, anchor := range ground {
		for _, board := range []bool{false, true} {
			candidates := []access{}
			for _, a := range accesses {
				if a.board == board && distance(n.nodes[anchor], n.nodes[a.node]) <= 1500 {
					candidates = append(candidates, a)
				}
			}
			sort.SliceStable(candidates, func(i, j int) bool {
				return distance(n.nodes[anchor], n.nodes[candidates[i].node]) < distance(n.nodes[anchor], n.nodes[candidates[j].node])
			})
			if len(candidates) > 8 {
				candidates = candidates[:8]
			}
			for _, a := range candidates {
				d := distance(n.nodes[anchor], n.nodes[a.node])
				if board {
					n.link(anchor, a.node, "walk", "Walk + taxi pickup (120 s)", d/1.4+120, nil)
				} else {
					n.link(a.node, anchor, "walk", "Taxi drop-off + walk", d/1.4, nil)
				}
			}
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type item struct {
	node int
	cost float64
}
type queue []item

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].cost == q[j].cost {
		return q[i].node < q[j].node
	}
	return q[i].cost < q[j].cost
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(item)) }
func (q *queue) Pop() any     { a := *q; x := a[len(a)-1]; *q = a[:len(a)-1]; return x }
func (n *network) shortest(ctx context.Context, s, t int) (Result, error) {
	dist := make([]float64, len(n.nodes))
	prev := make([]int, len(dist))
	edges := make([]edge, len(dist))
	for i := range dist {
		dist[i] = math.Inf(1)
		prev[i] = -1
	}
	dist[s] = 0
	q := &queue{{s, 0}}
	heap.Init(q)
	for q.Len() > 0 {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		cur := heap.Pop(q).(item)
		if cur.cost > dist[cur.node] {
			continue
		}
		if cur.node == t {
			break
		}
		for _, e := range n.adj[cur.node] {
			v := cur.cost + e.leg.Seconds
			if v < dist[e.to]-1e-9 {
				dist[e.to] = v
				prev[e.to] = cur.node
				edges[e.to] = e
				heap.Push(q, item{e.to, v})
			}
		}
	}
	if math.IsInf(dist[t], 1) {
		return Result{}, fmt.Errorf("no connected itinerary within the access model")
	}
	r := Result{Seconds: dist[t], Legs: []Leg{}}
	for at := t; at != s; at = prev[at] {
		leg := edges[at].leg
		leg.Points = append([]Point(nil), leg.Points...)
		r.Legs = append(r.Legs, leg)
	}
	for i, j := 0, len(r.Legs)-1; i < j; i, j = i+1, j-1 {
		r.Legs[i], r.Legs[j] = r.Legs[j], r.Legs[i]
	}
	return r, nil
}
