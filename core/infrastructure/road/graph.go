package model

import (
	"context"
	"sort"
	"traffic/core/infrastructure/road/junction"
)

func (g *Graph) MarkFinalized() { g.finalized = true }
func (g *Graph) SortedWays() []*Way {
	if !g.finalized {
		return g.sortedWays()
	}
	ways, _ := Derived(context.Background(), g, "sorted-ways", func(context.Context) ([]*Way, error) { return g.sortedWays(), nil })
	return append([]*Way(nil), ways...)
}
func (g *Graph) sortedWays() []*Way {
	ways := make([]*Way, 0, len(g.Ways))
	for _, way := range g.Ways {
		ways = append(ways, way)
	}
	sort.Slice(ways, func(i, j int) bool { return ways[i].ID < ways[j].ID })
	return ways
}

func (g *Graph) SortedIntersections() []*junction.Intersection {
	if !g.finalized {
		return g.sortedIntersections()
	}
	items, _ := Derived(context.Background(), g, "sorted-intersections", func(context.Context) ([]*junction.Intersection, error) { return g.sortedIntersections(), nil })
	return append([]*junction.Intersection(nil), items...)
}
func (g *Graph) sortedIntersections() []*junction.Intersection {
	items := make([]*junction.Intersection, 0, len(g.Intersections))
	for _, intersection := range g.Intersections {
		items = append(items, intersection)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}
