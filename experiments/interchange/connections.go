package interchange

import (
	"context"
	"encoding/json"
	road "traffic/internal/infrastructure/road"
)

// NewConnections supplies the same lane-continuity algorithm to offline city
// assemblers, after all external approach roads have been attached.
func NewConnections() func(context.Context, road.CityConfig) ([]road.IntersectionConfig, error) {
	return func(ctx context.Context, city road.CityConfig) ([]road.IntersectionConfig, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		raw, err := json.Marshal(city)
		if err != nil {
			return nil, err
		}
		var copy road.CityConfig
		if err = json.Unmarshal(raw, &copy); err != nil {
			return nil, err
		}
		compileFlow(&copy)
		return copy.Intersections, ctx.Err()
	}
}

// Lane continuity is assembled with external approach ways present.
func compileFlow(c *road.CityConfig) {
	ramp := func(role string) bool {
		switch role {
		case "loop_ramp", "right_ramp", "semi_direct_ramp", "cd_transition", "exit_ramp", "entry_ramp":
			return true
		}
		return false
	}
	for ni := range c.Intersections {
		n := &c.Intersections[ni]
		if n.Interchange == "" || n.Traffic.Mode != "flow" {
			continue
		}
		ins, outs := []road.WayConfig{}, []road.WayConfig{}
		for _, w := range c.Ways {
			if w.To == n.ID {
				ins = append(ins, w)
			}
			if w.From == n.ID {
				outs = append(outs, w)
			}
		}
		n.Traffic.Connections = nil
		for _, a := range ins {
			for _, b := range outs {
				if a.From == b.To {
					continue
				}
				m := road.TrafficMovementConfig{FromWayID: a.ID, ToWayID: b.ID}
				add := func(x, y int) {
					m.LaneConnections = append(m.LaneConnections, road.LaneConnectionConfig{FromLane: x, ToLane: y})
					has := func(vs []int, v int) bool {
						for _, x := range vs {
							if x == v {
								return true
							}
						}
						return false
					}
					if !has(m.FromLanes, x) {
						m.FromLanes = append(m.FromLanes, x)
					}
					if !has(m.ToLanes, y) {
						m.ToLanes = append(m.ToLanes, y)
					}
				}
				if len(outs) > 1 && ramp(b.Role) {
					add(a.Lanes-1, b.Lanes-1)
				} else if len(ins) > 1 && ramp(a.Role) {
					for j := 0; j < a.Lanes; j++ {
						add(j, b.Lanes-1)
					}
				} else if len(outs) > 1 && a.Role == "branch" && b.Role == "branch" {
					add(0, 0)
				} else {
					for j := 0; j < a.Lanes; j++ {
						k := j
						if k >= b.Lanes {
							k = b.Lanes - 1
						}
						add(j, k)
					}
				}
				n.Traffic.Connections = append(n.Traffic.Connections, m)
			}
		}
	}
}
