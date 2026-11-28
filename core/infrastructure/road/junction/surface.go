package junction

import (
	"math"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

// CompileRegionSurface derives a smooth chart from road mouths, then tessellates it.
// Lane curves and rendering retain the same evaluator; neither reads mesh heights.
func CompileRegionSurface(request RegionRequest, r *JunctionRegion) {
	if len(r.Triangles) == 0 {
		return
	}
	normal := maths.Vec3{}
	for _, p := range request.Ports {
		normal = normal.Add(p.Path.Sample(p.Station(r.Trims[p.WayID])).Normal)
	}
	normal = normal.Unit()
	u := maths.Vec3{X: 1}
	if math.Abs(normal.X) > .9 {
		u = maths.Vec3{Y: 1}
	}
	u = u.Sub(normal.Mul(u.Dot(normal))).Unit()
	surface := &geometry.Surface{Origin: request.Position, U: u, V: normal.Cross(u), N: normal}
	for _, port := range request.Ports {
		station := port.Station(r.Trims[port.WayID])
		pose := port.Path.Sample(station)
		edges := port.Edges(station)
		a, b := edges[0], edges[len(edges)-1]
		center := a.Add(b).Mul(.5)
		lateral := b.Sub(a).Unit()
		n := pose.Tangent.Cross(lateral).Unit()
		if n.Dot(normal) < 0 {
			n = n.Mul(-1)
		}
		gradient := maths.Vec3{X: -n.Dot(surface.U) / n.Dot(normal), Y: -n.Dot(surface.V) / n.Dot(normal)}
		lo, hi := math.Max(0, station-.25), math.Min(port.Length, station+.25)
		p, q := port.Path.Sample(lo), port.Path.Sample(hi)
		k := q.Tangent.Sub(p.Tangent).Mul(1 / q.Position.Sub(p.Position).Length())
		tx, ty := pose.Tangent.Dot(surface.U), pose.Tangent.Dot(surface.V)
		v2 := tx*tx + ty*ty
		alpha := (k.Dot(normal) - gradient.X*k.Dot(surface.U) - gradient.Y*k.Dot(surface.V)) / (v2 * v2)
		surface.Mouths = append(surface.Mouths, geometry.MouthJet{A: surface.Coordinates(a), B: surface.Coordinates(b), Origin: surface.Coordinates(center), Gradient: gradient, XX: alpha * tx * tx, XY: alpha * tx * ty, YY: alpha * ty * ty})
	}
	r.Surface = surface
	// Boundary samples and interior vertices are all evaluations of the same chart.
	lift := func(p maths.Vec3) maths.Vec3 { q := surface.Coordinates(p); return surface.Point(q.X, q.Y) }
	for i, p := range r.Vertices {
		r.Vertices[i] = lift(p)
	}
	for i := range r.Boundary {
		for j, p := range r.Boundary[i].Points {
			r.Boundary[i].Points[j] = lift(p)
		}
	}
	r.footprintVertices = make([]maths.Vec3, len(r.Vertices))
	for i, p := range r.Vertices {
		r.footprintVertices[i] = surface.Coordinates(p)
	}
	r.footprintTriangles = append([][3]int(nil), r.Triangles...)
	// A planar chart is represented exactly by its original triangulation.
	planar := true
	first := surface.Mouths[0]
	for _, m := range surface.Mouths {
		expected := first.Origin.Z + first.Gradient.X*(m.Origin.X-first.Origin.X) + first.Gradient.Y*(m.Origin.Y-first.Origin.Y)
		if math.Abs(m.Origin.Z-expected) > 1e-10 || m.Gradient.Sub(first.Gradient).Length() > 1e-10 || math.Abs(m.XX)+math.Abs(m.XY)+math.Abs(m.YY) > 1e-10 {
			planar = false
			break
		}
	}
	if planar {
		return
	}
	// Split the longest edges with conforming two/three/four triangle templates.
	for pass := 0; pass < 10; pass++ {
		mids := map[[2]int]int{}
		key := func(a, b int) [2]int {
			if a > b {
				a, b = b, a
			}
			return [2]int{a, b}
		}
		for _, t := range r.Triangles {
			for k := 0; k < 3; k++ {
				a, b := t[k], t[(k+1)%3]
				edge := key(a, b)
				if _, ok := mids[edge]; !ok && r.Vertices[a].Sub(r.Vertices[b]).Length() > 12 {
					mids[edge] = len(r.Vertices)
					r.Vertices = append(r.Vertices, lift(r.Vertices[a].Add(r.Vertices[b]).Mul(.5)))
				}
			}
		}
		if len(mids) == 0 {
			break
		}
		triangles := make([][3]int, 0, len(r.Triangles)*2)
		for _, t := range r.Triangles {
			a, b, c := t[0], t[1], t[2]
			ab, x := mids[key(a, b)]
			bc, y := mids[key(b, c)]
			ca, z := mids[key(c, a)]
			count := 0
			for _, v := range []bool{x, y, z} {
				if v {
					count++
				}
			}
			if count == 0 {
				triangles = append(triangles, t)
			} else if count == 3 {
				triangles = append(triangles, [3]int{a, ab, ca}, [3]int{ab, b, bc}, [3]int{ca, bc, c}, [3]int{ab, bc, ca})
			} else {
				// Rotate the triangle so edge a-b is the isolated split (one), or unsplit (two).
				if count == 1 {
					if y {
						a, b, c, ab = b, c, a, bc
					} else if z {
						a, b, c, ab = c, a, b, ca
					}
					triangles = append(triangles, [3]int{a, ab, c}, [3]int{ab, b, c})
				} else {
					if !x {
					} else if !y {
						a, b, c, bc, ca = b, c, a, ca, ab
					} else {
						a, b, c, bc, ca = c, a, b, ab, bc
					}
					triangles = append(triangles, [3]int{a, b, bc}, [3]int{a, bc, ca}, [3]int{ca, bc, c})
				}
			}
		}
		r.Triangles = triangles
	}
}
