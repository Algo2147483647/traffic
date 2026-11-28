package road

import (
	"context"
	"fmt"
	model "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

// New returns the ordinary-road spatial authoring/migration capability. Existing
// native alignments are preserved. Unsupported legacy bends require explicit design.
func New() model.NetworkGenerator {
	return func(ctx context.Context, c model.CityConfig) (model.CityConfig, error) {
		c.Ways = append([]model.WayConfig(nil), c.Ways...)
		nodes := c.Intersections
		for i := range c.Ways {
			if e := ctx.Err(); e != nil {
				return c, e
			}
			w := &c.Ways[i]
			if len(w.Alignment) > 0 {
				continue
			}
			a, ok := nodes[w.From]
			b, ok2 := nodes[w.To]
			if !ok || !ok2 {
				return c, fmt.Errorf("%s: unknown endpoint", w.ID)
			}
			p, q := maths.Vec3{X: a.Position.X, Y: a.Position.Y, Z: a.Position.Z}, maths.Vec3{X: b.Position.X, Y: b.Position.Y, Z: b.Position.Z}
			if p.Z == q.Z {
				w.Alignment = []geometry.Curve{{Controls: []maths.Vec3{p, q}}}
			} else {
				tangent := maths.Vec3{X: q.X - p.X, Y: q.Y - p.Y}.Unit()
				w.Alignment = []geometry.Curve{model.QuinticHermite(p, q, tangent, tangent, p.Sub(q).Length()/5)}
			}
		}
		return c, nil
	}
}
