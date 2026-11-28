package road

import (
	"context"
	"fmt"
	"traffic/core/algorithms"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/network"
)

func NewLinks() network.Capability {
	return func(ctx context.Context, c road.CityConfig, raw any) (road.CityConfig, error) {
		var p network.Links
		if err := algorithms.Read(raw, &p); err != nil {
			return c, err
		}
		ids := map[string]bool{}
		for _, w := range c.Ways {
			ids[w.ID] = true
		}
		removed := map[string]bool{}
		for _, id := range p.Replace {
			if !ids[id] || removed[id] {
				return c, fmt.Errorf("invalid replaced link %s", id)
			}
			removed[id] = true
		}
		next := c
		next.Ways = nil
		for _, w := range c.Ways {
			if !removed[w.ID] {
				next.Ways = append(next.Ways, w)
			}
		}
		added := map[string]bool{}
		for _, w := range p.Ways {
			if w.ID == "" || added[w.ID] || (ids[w.ID] && !removed[w.ID]) {
				return c, fmt.Errorf("link collision %s", w.ID)
			}
			added[w.ID] = true
			next.Ways = append(next.Ways, w)
		}
		return New()(ctx, next)
	}
}
