package road

import (
	"context"
	"fmt"
	"math"
	"sort"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

// NewRegion builds a single constrained contour in the approaches' local plane,
// then triangulates its XYZ boundary. Traffic phases are deliberately not inputs.
func NewRegion() junction.RegionGenerator {
	return func(ctx context.Context, r junction.RegionRequest) (junction.JunctionRegion, error) {
		out := junction.JunctionRegion{ID: r.ID, Kind: "junction", Trims: map[string]float64{}}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		ins, outs := 0, 0
		for _, p := range r.Ports {
			if p.Incoming {
				ins++
			} else {
				outs++
			}
			out.Trims[p.WayID] = 0
		}
		if ins == 0 || outs == 0 {
			out.Kind = "terminal"
			return out, nil
		}
		match := map[int]bool{}
		continuous := ins == outs
		axis := r.Ports[0].Path.Sample(r.Ports[0].Station(0)).Tangent
		for _, p := range r.Ports {
			if math.Abs(axis.Dot(p.Path.Sample(p.Station(0)).Tangent)) < 1-1e-8 {
				continuous = false
			}
		}
		for _, a := range r.Ports {
			if !a.Incoming {
				continue
			}
			found := false
			ae := a.Edges(a.Length)
			ap := a.Path.Sample(a.Length)
			for j, b := range r.Ports {
				if b.Incoming || match[j] {
					continue
				}
				be := b.Edges(0)
				bp := b.Path.Sample(0)
				if len(ae) != len(be) || ap.Tangent.Dot(bp.Tangent) < 1-1e-8 {
					continue
				}
				// A tangent-continuous arc/straight join is a pavement seam,
				// even when its curvature changes. Preserve both source curves
				// instead of cutting them back and inventing a junction connector.
				ka := a.Path.Sample(a.Length).Tangent.Sub(a.Path.Sample(math.Max(0, a.Length-.25)).Tangent).Mul(4)
				kb := b.Path.Sample(math.Min(.25, b.Length)).Tangent.Sub(b.Path.Sample(0).Tangent).Mul(4)
				same := ka.Sub(kb).Length() < 1e-4
				// Only exact, single-carriageway seams may bypass curvature
				// matching; lane-changing and multi-arm nodes retain their regions.
				exactSeam := ins == 1 && outs == 1 && ap.Tangent.Dot(bp.Tangent) > 1-1e-12
				for k := range ae {
					if ae[k].Sub(be[k]).Length() > 1e-6 {
						exactSeam = false
					}
				}
				same = same || exactSeam
				for k := range ae {
					if ae[k].Sub(be[k]).Length() > .05 {
						same = false
					}
				}
				if same {
					found = true
					match[j] = true
					break
				}
			}
			continuous = continuous && found
		}
		if continuous {
			out.Kind = "continuation"
			return out, nil
		}
		if ins == 1 && outs == 1 && r.Ports[0].Path.Sample(r.Ports[0].Station(0)).Tangent.Dot(r.Ports[1].Path.Sample(r.Ports[1].Station(0)).Tangent) > .95 {
			out.Kind = "transition"
		}
		if ins == 1 && outs > 1 {
			out.Kind = "diverge"
		}
		if ins > 1 && outs == 1 {
			out.Kind = "merge"
		}
		if r.ClassifyOnly {
			return out, nil
		}
		limit := func(p junction.RegionPort) float64 {
			if p.MaxTrim > 0 {
				return p.MaxTrim
			}
			return p.Length * .45
		}
		distance := math.Max(8, r.Radius)
		if out.Kind == "merge" || out.Kind == "diverge" {
			// Extend the region until branch envelopes separate. The limit is
			// allocated by the network's neighbouring region ownership pass.
			maximum := distance
			for _, p := range r.Ports {
				maximum = math.Max(maximum, limit(p))
			}
			for distance < maximum {
				separated := true
				for i, a := range r.Ports {
					for _, b := range r.Ports[i+1:] {
						if a.Incoming != b.Incoming {
							continue
						}
						sa, sb := a.Station(math.Min(distance, limit(a))), b.Station(math.Min(distance, limit(b)))
						ae, be := a.Edges(sa), b.Edges(sb)
						ac, bc := ae[0].Add(ae[len(ae)-1]).Mul(.5), be[0].Add(be[len(be)-1]).Mul(.5)
						direction := a.Path.Sample(sa).Tangent.Add(b.Path.Sample(sb).Tangent).Unit()
						side := maths.Vec3{Z: 1}.Cross(direction).Unit()
						gap := math.Abs(bc.Sub(ac).Dot(side)) - (ae[0].Sub(ae[len(ae)-1]).Length()+be[0].Sub(be[len(be)-1]).Length())/2
						if gap < .5 {
							separated = false
						}
					}
				}
				if separated {
					break
				}
				distance = math.Min(maximum, distance+math.Max(2, r.Radius/8))
			}
		}
		type point struct {
			v    maths.Vec3
			x, y float64
			dir  maths.Vec3
			port int
		}
		points := []point{}
		normal := maths.Vec3{}
		for _, p := range r.Ports {
			normal = normal.Add(p.Path.Sample(p.Station(0)).Normal)
		}
		normal = normal.Unit()
		u := maths.Vec3{X: 1}
		if math.Abs(normal.X) > .9 {
			u = maths.Vec3{Y: 1}
		}
		u = u.Sub(normal.Mul(u.Dot(normal))).Unit()
		v := normal.Cross(u).Unit()
		for index, p := range r.Ports {
			if err := ctx.Err(); err != nil {
				return out, err
			}
			trim := math.Min(distance, limit(p))
			// Only the branching side needs the distance required to separate its road envelopes.
			if out.Kind == "diverge" && p.Incoming || out.Kind == "merge" && !p.Incoming {
				trim = math.Min(trim, math.Max(8, r.Radius))
			}
			out.Trims[p.WayID] = trim
			s := p.Station(trim)
			edges := p.Edges(s)
			if len(edges) < 2 {
				return out, fmt.Errorf("region %s: missing port surface", r.ID)
			}
			before, after := p.Edges(math.Max(0, s-.25)), p.Edges(math.Min(p.Length, s+.25))
			for _, indexEdge := range []int{0, len(edges) - 1} {
				edge := edges[indexEdge]
				dir := after[indexEdge].Sub(before[indexEdge]).Unit()
				if p.Incoming {
					dir = dir.Mul(-1)
				}
				d := edge.Sub(r.Position)
				points = append(points, point{edge, d.Dot(u), d.Dot(v), dir, index})
			}
		}
		// Retain every approach mouth as a boundary constraint. A convex contour
		// would discard the inner edge of skewed/offset approaches.
		sort.Slice(points, func(i, j int) bool {
			ai, aj := math.Atan2(points[i].y, points[i].x), math.Atan2(points[j].y, points[j].x)
			if ai != aj {
				return ai < aj
			}
			return points[i].x*points[i].x+points[i].y*points[i].y < points[j].x*points[j].x+points[j].y*points[j].y
		})
		contour := []point{}
		for _, p := range points {
			if len(contour) == 0 || p.v.Sub(contour[len(contour)-1].v).Length() > 1e-7 {
				contour = append(contour, p)
			}
		}
		cross := func(a, b, c point) float64 { return (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x) }
		if len(contour) < 3 {
			out.Kind = "terminal"
			for k := range out.Trims {
				out.Trims[k] = 0
			}
			return out, nil
		}
		// Mouth edges remain exact. Curbs between approaches use shared spatial jets.
		for i, a := range contour {
			b := contour[(i+1)%len(contour)]
			mouth := a.port == b.port || a.dir.Dot(b.dir) > .97
			segment := junction.RegionBoundary{Mouth: mouth, Points: []maths.Vec3{a.v}}
			if !mouth {
				h := math.Min(a.v.Sub(b.v).Length()*.9, distance*1.5)
				// Bound each endpoint handle independently in the local chart. A long
				// merge must not pull the outside curb across through lanes.
				chord := b.v.Sub(a.v)
				limitHandle := func(tangent maths.Vec3) float64 {
					value := h
					for _, axis := range []maths.Vec3{u, v} {
						span, component := chord.Dot(axis), tangent.Dot(axis)
						if span*component > 1e-10 {
							value = math.Min(value, math.Abs(span/component)*2.0)
						}
					}
					return value
				}
				da, db := a.dir.Mul(-1), b.dir
				curve := geometry.Quintic(a.v, b.v, da.Mul(limitHandle(da)), db.Mul(limitHandle(db)), maths.Vec3{}, maths.Vec3{})
				count := int(math.Max(2, math.Ceil(a.v.Sub(b.v).Length()/1.5)))
				for j := 1; j < count; j++ {
					p, _, _ := curve.Eval(float64(j) / float64(count))
					segment.Points = append(segment.Points, p)
				}
			}
			segment.Points = append(segment.Points, b.v)
			out.Boundary = append(out.Boundary, segment)
			out.Vertices = append(out.Vertices, segment.Points[:len(segment.Points)-1]...)
		}
		// Ear clipping supports concave curbs without a guessed central fill point.
		vertices := make([]point, len(out.Vertices))
		indices := make([]int, len(vertices))
		for i, p := range out.Vertices {
			d := p.Sub(r.Position)
			vertices[i] = point{v: p, x: d.Dot(u), y: d.Dot(v)}
			indices[i] = i
		}
		inside := func(p, a, b, c point) bool {
			return cross(a, b, p) >= -1e-8 && cross(b, c, p) >= -1e-8 && cross(c, a, p) >= -1e-8
		}
		for len(indices) > 3 {
			found := false
			for k, b := range indices {
				a, c := indices[(k+len(indices)-1)%len(indices)], indices[(k+1)%len(indices)]
				if cross(vertices[a], vertices[b], vertices[c]) <= 1e-9 {
					continue
				}
				empty := true
				for _, q := range indices {
					if q != a && q != b && q != c && inside(vertices[q], vertices[a], vertices[b], vertices[c]) {
						empty = false
						break
					}
				}
				if !empty {
					continue
				}
				out.Triangles = append(out.Triangles, [3]int{a, b, c})
				indices = append(indices[:k], indices[k+1:]...)
				found = true
				break
			}
			if !found {
				return out, fmt.Errorf("region %s: non-simple contour", r.ID)
			}
		}
		out.Triangles = append(out.Triangles, [3]int{indices[0], indices[1], indices[2]})
		return out, nil
	}
}
