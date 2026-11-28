package interchange

import (
	"fmt"
	"math"
	road "traffic/core/infrastructure/road"
)

const GeometryVersion = "interchange-spatial-4"

// stackSpatial creates spatial Hermite alignments with horizontal, zero-curvature
// endpoint jets. Entry/exit ports lie on the receiving outer lane, not the road centre.
func (b *builder) stackSpatial() error {
	for i := range b.out.Ways {
		w := &b.out.Ways[i]
		a, c := b.nodes[w.From], b.nodes[w.To]
		points := w.Points
		if len(points) < 2 {
			points = []road.Vec3{a.Position, c.Position}
		}
		cardinal := func(v road.Vec3) road.Vec3 {
			if math.Abs(v.X) > math.Abs(v.Y) {
				return road.Vec3{X: math.Copysign(1, v.X)}
			}
			return road.Vec3{Y: math.Copysign(1, v.Y)}
		}
		ta, tb := cardinal(points[1].Sub(points[0])), cardinal(points[len(points)-1].Sub(points[len(points)-2]))
		if directions, ok := b.spatialDirections[w.ID]; ok {
			ta, tb = directions[0], directions[1]
		}
		start, end := road.Vec3{X: a.Position.X, Y: a.Position.Y, Z: a.Position.Z}, road.Vec3{X: c.Position.X, Y: c.Position.Y, Z: c.Position.Z}
		for _, port := range b.in.Ports {
			if !port.Position.Finite() || port.Forward.Length() < .99 || port.Up.Length() < .99 {
				return fmt.Errorf("invalid spatial port %s", port.ID)
			}
			if port.ID == w.From {
				start = port.Position
				ta = port.Forward.Unit()
			}
			if port.ID == w.To {
				end = port.Position
				tb = port.Forward.Unit()
			}
		}
		ramp := w.Lanes == 1
		entry, exit := false, false
		for _, n := range []string{"S0_in", "S1_in", "S2_in", "S3_in"} {
			entry = entry || w.From == n
		}
		for _, n := range []string{"S0_out", "S1_out", "S2_out", "S3_out"} {
			exit = exit || w.To == n
		}
		if ramp && entry {
			start = start.Add(road.Vec3{X: -ta.Y, Y: ta.X}.Mul(1.5 * w.LaneWidth))
		}
		if ramp && exit {
			end = end.Add(road.Vec3{X: -tb.Y, Y: tb.X}.Mul(1.5 * w.LaneWidth))
		}
		appendCurve := func(a, c, ta, tb road.Vec3) {
			w.Alignment = append(w.Alignment, road.QuinticHermite(a, c, ta, tb, a.Sub(c).Length()/5))
		}

		if ramp && entry {
			q := start.Add(ta.Mul(60))
			normal := road.Vec3{X: -ta.Y, Y: ta.X}
			p := start.Add(ta.Mul(200)).Add(normal.Mul(end.Sub(start).Dot(normal)))
			appendCurve(start, q, ta, ta)
			appendCurve(q, p, ta, ta)
			start = p
		}
		tail := end
		if ramp && exit {
			normal := road.Vec3{X: -tb.Y, Y: tb.X}
			end = tail.Sub(tb.Mul(200)).Add(normal.Mul(start.Sub(tail).Dot(normal)))
		}
		appendCurve(start, end, ta, tb)
		if ramp && exit {
			q := tail.Sub(tb.Mul(60))
			appendCurve(end, q, tb, tb)
			appendCurve(q, tail, tb, tb)
		}

	}
	return nil
}
