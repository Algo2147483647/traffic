package road

import (
	"context"
	"fmt"
	model "traffic/core/infrastructure/road"
)

// New returns the ordinary-road spatial authoring/migration capability. Existing
// native alignments are preserved. Unsupported legacy bends require explicit design.
func New() model.NetworkGenerator {
	return func(ctx context.Context, c model.CityConfig) (model.CityConfig, error) {
		c.Ways = append([]model.WayConfig(nil), c.Ways...)
		nodes := map[string]model.IntersectionConfig{}
		for _, n := range c.Intersections {
			nodes[n.ID] = n
		}
		for i := range c.Ways {
			if e := ctx.Err(); e != nil {
				return c, e
			}
			w := &c.Ways[i]
			if len(w.Alignment) > 0 {
				w.Points = nil
				continue
			}
			a, ok := nodes[w.From]
			b, ok2 := nodes[w.To]
			if !ok || !ok2 {
				return c, fmt.Errorf("%s: unknown endpoint", w.ID)
			}
			if len(w.Points) > 2 {
				return c, fmt.Errorf("%s: legacy bend needs a native curve generator", w.ID)
			}
			p, q := model.Vec3{X: a.Position.X, Y: a.Position.Y, Z: a.Position.Z}, model.Vec3{X: b.Position.X, Y: b.Position.Y, Z: b.Position.Z}
			if p.Z == q.Z {
				w.Alignment = []model.Curve3D{{Controls: []model.Vec3{p, q}}}
			} else {
				tangent := model.Vec3{X: q.X - p.X, Y: q.Y - p.Y}.Unit()
				w.Alignment = []model.Curve3D{model.QuinticHermite(p, q, tangent, tangent, p.Sub(q).Length()/5)}
			}
			w.Points = nil
		}
		pairs := map[string]bool{}
		for _, w := range c.Ways {
			pairs[w.From+"/"+w.To] = true
		}
		for i := range c.Ways {
			w := &c.Ways[i]
			if len(w.CrossSections) > 0 {
				continue
			}
			path, e := model.CompilePath3D(w.Alignment, 2)
			if e != nil {
				return c, e
			}
			offset := 0.
			if pairs[w.To+"/"+w.From] {
				offset = float64(w.Lanes)*w.LaneWidth/2 + 1.5
				if c.DrivingSide == model.DrivingSideLeft {
					offset = -offset
				}
			}
			widths := make([]float64, w.Lanes)
			for j := range widths {
				widths[j] = w.LaneWidth
			}
			w.CrossSections = []model.CrossSection{{S: 0, Offset: offset, Widths: widths}, {S: path.Length, Offset: offset, Widths: append([]float64(nil), widths...)}}
		}
		c.SchemaVersion = model.SpatialSchema
		return c, nil
	}
}
