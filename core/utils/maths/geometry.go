package maths

import "math"

func Bezier3(p []Vec3, t float64) Vec3 {
	var local [8]Vec3
	q := local[:]
	if len(p) > len(local) {
		q = make([]Vec3, len(p))
	}
	q = q[:len(p)]
	copy(q, p)
	for n := len(q) - 1; n > 0; n-- {
		for i := 0; i < n; i++ {
			q[i] = q[i].Mul(1 - t).Add(q[i+1].Mul(t))
		}
	}
	return q[0]
}
func SegmentDistanceSquaredXY(a0, a1, b0, b1 Vec3) float64 {
	if SegmentsIntersectXY(a0, a1, b0, b1) {
		return 0
	}
	return math.Min(
		math.Min(PointSegmentDistanceSquaredXY(a0, b0, b1), PointSegmentDistanceSquaredXY(a1, b0, b1)),
		math.Min(PointSegmentDistanceSquaredXY(b0, a0, a1), PointSegmentDistanceSquaredXY(b1, a0, a1)),
	)
}

func PointSegmentDistanceSquaredXY(point, start, end Vec3) float64 {
	line := end.Sub(start)
	lengthSquared := line.X*line.X + line.Y*line.Y
	if lengthSquared == 0 {
		delta := point.Sub(start)
		return delta.X*delta.X + delta.Y*delta.Y
	}
	t := ((point.X-start.X)*line.X + (point.Y-start.Y)*line.Y) / lengthSquared
	t = math.Max(0, math.Min(1, t))
	delta := point.Sub(start.Add(line.Mul(t)))
	return delta.X*delta.X + delta.Y*delta.Y
}

func SegmentsIntersectXY(a0, a1, b0, b1 Vec3) bool {
	const epsilon = 1e-8
	orient := func(a, b, c Vec3) float64 {
		ab, ac := b.Sub(a), c.Sub(a)
		return ab.X*ac.Y - ab.Y*ac.X
	}
	onSegment := func(a, b, point Vec3) bool {
		return point.X >= math.Min(a.X, b.X)-epsilon && point.X <= math.Max(a.X, b.X)+epsilon &&
			point.Y >= math.Min(a.Y, b.Y)-epsilon && point.Y <= math.Max(a.Y, b.Y)+epsilon
	}
	o1, o2, o3, o4 := orient(a0, a1, b0), orient(a0, a1, b1), orient(b0, b1, a0), orient(b0, b1, a1)
	if ((o1 > epsilon && o2 < -epsilon) || (o1 < -epsilon && o2 > epsilon)) &&
		((o3 > epsilon && o4 < -epsilon) || (o3 < -epsilon && o4 > epsilon)) {
		return true
	}
	return (math.Abs(o1) <= epsilon && onSegment(a0, a1, b0)) ||
		(math.Abs(o2) <= epsilon && onSegment(a0, a1, b1)) ||
		(math.Abs(o3) <= epsilon && onSegment(b0, b1, a0)) ||
		(math.Abs(o4) <= epsilon && onSegment(b0, b1, a1))
}

func ClosestXY(a, b, c, d Vec3) (float64, float64, float64) {
	u, v := b.XY().Sub(a.XY()), d.XY().Sub(c.XY())
	w := c.XY().Sub(a.XY())
	cross := func(a, b Vec3) float64 { return a.X*b.Y - a.Y*b.X }
	den := cross(u, v)
	if math.Abs(den) > 1e-12 {
		t, s := cross(w, v)/den, cross(w, u)/den
		if t >= 0 && t <= 1 && s >= 0 && s <= 1 {
			return t, s, 0
		}
	}
	best, bt, bs := math.Inf(1), 0., 0.
	project := func(p, a, b Vec3) float64 {
		v := b.Sub(a)
		return math.Max(0, math.Min(1, (p.X-a.X)*v.X/math.Max(1e-12, v.X*v.X+v.Y*v.Y)+(p.Y-a.Y)*v.Y/math.Max(1e-12, v.X*v.X+v.Y*v.Y)))
	}
	for _, t := range []float64{0, 1} {
		p := a.XY().Add(u.Mul(t))
		s := project(p, c.XY(), d.XY())
		dist := p.Sub(c.XY().Add(v.Mul(s))).Length()
		if dist < best {
			best, bt, bs = dist, t, s
		}
	}
	for _, s := range []float64{0, 1} {
		p := c.XY().Add(v.Mul(s))
		t := project(p, a.XY(), b.XY())
		dist := p.Sub(a.XY().Add(u.Mul(t))).Length()
		if dist < best {
			best, bt, bs = dist, t, s
		}
	}
	return bt, bs, best
}

func TriangleHeight(t [3]Vec3, p Vec3) float64 {
	a, b, c := t[0], t[1], t[2]
	d := (b.Y-c.Y)*(a.X-c.X) + (c.X-b.X)*(a.Y-c.Y)
	if math.Abs(d) < 1e-12 {
		return a.Z
	}
	u := ((b.Y-c.Y)*(p.X-c.X) + (c.X-b.X)*(p.Y-c.Y)) / d
	v := ((c.Y-a.Y)*(p.X-c.X) + (a.X-c.X)*(p.Y-c.Y)) / d
	return u*a.Z + v*b.Z + (1-u-v)*c.Z
}
func ClipSurfaceTriangles(subject, clip [3]Vec3) []Vec3 {
	cross := func(a, b, c Vec3) float64 { return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X) }
	sign := 1.
	if cross(clip[0], clip[1], clip[2]) < 0 {
		sign = -1
	}
	polygon := append([]Vec3(nil), subject[:]...)
	for i, a := range clip {
		b := clip[(i+1)%3]
		next := []Vec3{}
		for j, p := range polygon {
			q := polygon[(j+1)%len(polygon)]
			dp, dq := sign*cross(a, b, p), sign*cross(a, b, q)
			if dp >= 0 {
				next = append(next, p)
			}
			if (dp >= 0) != (dq >= 0) {
				u := dp / (dp - dq)
				next = append(next, p.Mul(1-u).Add(q.Mul(u)))
			}
		}
		polygon = next
	}
	return polygon
}
