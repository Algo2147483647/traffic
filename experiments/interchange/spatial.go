package interchange

import (
	"fmt"

	road "traffic/core/infrastructure/road"
	"traffic/core/utils/maths"
)

const GeometryVersion = "interchange-layout-19"

// stackSpatial creates spatial Hermite alignments with horizontal, zero-curvature
// endpoint jets. Entry/exit ports lie on the receiving outer lane, not the road centre.
func (b *builder) stackSpatial() error {
	for i := range b.out.Ways {
		w := &b.out.Ways[i]
		a, c := b.nodes[w.From], b.nodes[w.To]
		ta := c.Position.Sub(a.Position).XY().Unit()
		tb := ta
		if directions, ok := b.spatialDirections[w.ID]; ok {
			ta, tb = directions[0], directions[1]
		}
		start, end := maths.Vec3{X: a.Position.X, Y: a.Position.Y, Z: a.Position.Z}, maths.Vec3{X: c.Position.X, Y: c.Position.Y, Z: c.Position.Z}
		for _, port := range b.in.Ports {
			if !port.Position.Finite() || port.Forward.Length() < .99 || port.Up.Length() < .99 {
				return fmt.Errorf("invalid spatial port %s", port.ID)
			}
			if port.ID == w.From {
				start = port.Position
				a.Position = start
				b.nodes[w.From] = a
				if !port.PositionOnly {
					ta = port.Forward.Unit()
				}
			}
			if port.ID == w.To {
				end = port.Position
				c.Position = end
				b.nodes[w.To] = c
				if !port.PositionOnly {
					tb = port.Forward.Unit()
				}
			}
		}
		ramp := w.Lanes == 1
		entry, exit := false, false
		for _, n := range []string{"S0_in", "S1_in", "S2_in", "S3_in", "S0_split", "S1_split", "S2_split", "S3_split"} {
			entry = entry || w.From == b.in.ID+"_"+n
		}
		for _, n := range []string{"S0_out", "S1_out", "S2_out", "S3_out", "S0_merge", "S1_merge", "S2_merge", "S3_merge"} {
			exit = exit || w.To == b.in.ID+"_"+n
		}
		if ramp && entry {
			start = start.Add(maths.Vec3{X: -ta.Y, Y: ta.X}.Mul((b.in.Parameters["mainline_lanes"] - 1) / 2 * w.LaneWidth))
		}
		if ramp && exit {
			end = end.Add(maths.Vec3{X: -tb.Y, Y: tb.X}.Mul((b.in.Parameters["mainline_lanes"] - 1) / 2 * w.LaneWidth))
		}
		appendCurve := func(a, c, ta, tb maths.Vec3) {
			w.Alignment = append(w.Alignment, road.QuinticHermite(a, c, ta, tb, a.Sub(c).Length()/5))
		}

		// Elevation and lateral movement share one spatial curve; there is no
		// fixed lead-in or separate level lateral shift.
		appendCurve(start, end, ta, tb)
	}
	for i := range b.out.Nodes {
		b.out.Nodes[i].Position = b.nodes[i].Position
	}
	return nil
}
