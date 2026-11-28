package model

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

// AuditRegionClearance checks actual triangles, including the interior of the
// junction, against trimmed road decks and other independently owned regions.
func AuditRegionClearance(g *Graph, clearance, thickness float64) error {
	type facet struct {
		p     [3]maths.Vec3
		owner string
	}
	facets := []facet{}
	bins := map[[2]int][]int{}
	cells := func(p [3]maths.Vec3, visit func([2]int)) {
		minX, maxX, minY, maxY := p[0].X, p[0].X, p[0].Y, p[0].Y
		for _, v := range p[1:] {
			minX = math.Min(minX, v.X)
			maxX = math.Max(maxX, v.X)
			minY = math.Min(minY, v.Y)
			maxY = math.Max(maxY, v.Y)
		}
		for x := int(math.Floor(minX / 50)); x <= int(math.Floor(maxX/50)); x++ {
			for y := int(math.Floor(minY / 50)); y <= int(math.Floor(maxY/50)); y++ {
				visit([2]int{x, y})
			}
		}
	}
	check := func(p [3]maths.Vec3, owner string, skip func(string) bool) error {
		checked := map[int]bool{}
		var failure error
		cells(p, func(key [2]int) {
			for _, i := range bins[key] {
				if checked[i] || failure != nil {
					continue
				}
				checked[i] = true
				other := facets[i]
				if skip(other.owner) {
					continue
				}
				overlap := maths.ClipSurfaceTriangles(p, other.p)
				area := 0.
				for j, a := range overlap {
					b := overlap[(j+1)%len(overlap)]
					area += a.X*b.Y - a.Y*b.X
				}
				if math.Abs(area) < 1e-5 {
					continue
				}
				lo, hi := math.Inf(1), math.Inf(-1)
				for _, v := range overlap {
					d := maths.TriangleHeight(p, v) - maths.TriangleHeight(other.p, v)
					lo = math.Min(lo, d)
					hi = math.Max(hi, d)
				}
				gap := math.Min(math.Abs(lo), math.Abs(hi))
				if lo <= 0 && hi >= 0 {
					gap = 0
				}
				if gap-thickness < clearance {
					failure = fmt.Errorf("physical region clearance %.2fm < %.2fm: %s / %s", gap-thickness, clearance, owner, other.owner)
				}
			}
		})
		return failure
	}
	for _, n := range g.SortedIntersections() {
		if n.Region == nil {
			continue
		}
		for _, indices := range n.Region.Triangles {
			p := [3]maths.Vec3{n.Region.Vertices[indices[0]], n.Region.Vertices[indices[1]], n.Region.Vertices[indices[2]]}
			if e := check(p, n.ID, func(id string) bool { return id == n.ID }); e != nil {
				return e
			}
			index := len(facets)
			facets = append(facets, facet{p, n.ID})
			cells(p, func(k [2]int) { bins[k] = append(bins[k], index) })
		}
	}
	for _, w := range g.SortedWays() {
		from, to := w.StartTrim, w.Length-w.EndTrim
		if to <= from {
			continue
		}
		stations := []float64{from}
		for _, s := range w.Surface {
			if s.S > from && s.S < to {
				stations = append(stations, s.S)
			}
		}
		stations = append(stations, to)
		port := junction.RegionPort{Surface: w.Surface}
		for i := 1; i < len(stations); i++ {
			a, b := port.Edges(stations[i-1]), port.Edges(stations[i])
			if len(a) < 2 || len(b) < 2 {
				continue
			}
			for _, p := range [][3]maths.Vec3{{a[0], b[0], b[len(b)-1]}, {a[0], b[len(b)-1], a[len(a)-1]}} {
				if e := check(p, w.ID, func(id string) bool { return id == w.From || id == w.To }); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
