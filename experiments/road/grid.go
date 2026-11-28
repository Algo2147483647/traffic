package road

import (
	"context"
	"fmt"
	"maps"
	"math"
	"traffic/core/algorithms"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/network"
	"traffic/core/utils/maths"
)

func NewGrid() network.Capability {
	return func(ctx context.Context, c road.CityConfig, raw any) (road.CityConfig, error) {
		var p network.Grid
		if err := algorithms.Read(raw, &p); err != nil {
			return c, err
		}
		if p.Prefix == "" || p.Columns < 2 || p.Rows < 2 || p.Columns > 10000 || p.Rows > 10000 || p.Columns*p.Rows > 10000 || p.SpacingX <= 0 || p.SpacingY <= 0 || p.Lanes < 1 || p.LaneWidth <= 0 || p.SpeedLimit <= 0 {
			return c, fmt.Errorf("invalid grid dimensions or road profile")
		}
		if !p.Origin.Finite() || !p.AxisX.Finite() || !p.AxisY.Finite() || math.Abs(p.AxisX.Length()-1) > 1e-6 || math.Abs(p.AxisY.Length()-1) > 1e-6 || math.Abs(p.AxisX.Dot(p.AxisY)) > 1e-6 {
			return c, fmt.Errorf("grid needs an orthonormal spatial frame")
		}
		c.Intersections = maps.Clone(c.Intersections)
		if c.Intersections == nil {
			c.Intersections = make(junction.IntersectionConfigs)
		}
		id := func(x, y int) string { return fmt.Sprintf("%s:%d:%d", p.Prefix, x, y) }
		point := func(x, y int) maths.Vec3 {
			return p.Origin.Add(p.AxisX.Mul(float64(x) * p.SpacingX)).Add(p.AxisY.Mul(float64(y) * p.SpacingY))
		}
		for y := 0; y < p.Rows; y++ {
			for x := 0; x < p.Columns; x++ {
				if err := ctx.Err(); err != nil {
					return c, err
				}
				name := id(x, y)
				if c.Intersections[name] != nil {
					return c, fmt.Errorf("grid node collision %s", name)
				}
				v := point(x, y)
				c.Intersections[name] = &junction.IntersectionConfig{Name: name, Position: v}
				for _, d := range [][2]int{{1, 0}, {0, 1}} {
					xx, yy := x+d[0], y+d[1]
					if xx >= p.Columns || yy >= p.Rows {
						continue
					}
					q := point(xx, yy)
					for _, reverse := range []bool{false, true} {
						a, b, u, vv := name, id(xx, yy), v, q
						if reverse {
							a, b, u, vv = b, a, vv, u
						}
						offset := float64(p.Lanes)*p.LaneWidth/2 + 1.5
						if c.DrivingSide == road.DrivingSideLeft {
							offset = -offset
						}
						c.Ways = append(c.Ways, road.WayConfig{WayAttributes: road.WayAttributes{From: a, To: b, Lanes: p.Lanes, LaneWidth: p.LaneWidth, SpeedLimit: p.SpeedLimit}, ID: a + "__" + b, CrossSections: []road.CrossSection{{S: 0, Offset: offset}, {S: vv.Sub(u).Length(), Offset: offset}}, Alignment: []geometry.Curve{{Controls: []maths.Vec3{u, vv}}}})
					}
				}
			}
		}
		return c, nil
	}
}
