package compile

import (
	"context"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

func (parser *Parser) compileRegions() *Parser {
	if parser.err != nil {
		return parser
	}
	generate := parser.cfg.RegionGenerator
	requests := map[string]junction.RegionRequest{}
	regions := map[string]junction.JunctionRegion{}

	for _, n := range parser.g.SortedIntersections() {
		r := junction.RegionRequest{ClassifyOnly: true, ID: n.ID, Position: maths.Vec3{X: n.Position.X, Y: n.Position.Y, Z: n.Position.Z}, Radius: parser.g.Simulation.Intersection}
		for _, w := range parser.g.Incoming[n.ID] {
			r.Ports = append(r.Ports, junction.RegionPort{WayID: w.ID, Incoming: true, Length: w.Length, Path: w.Spatial, Surface: w.Surface})
		}
		for _, w := range parser.g.Outgoing[n.ID] {
			r.Ports = append(r.Ports, junction.RegionPort{WayID: w.ID, Length: w.Length, Path: w.Spatial, Surface: w.Surface})
		}

		region, err := generate(context.Background(), r)
		if err != nil {
			parser.err = err
			return parser
		}

		requests[n.ID], regions[n.ID] = r, region
	}

	// Resolve shared road ownership before cutting. A continuous neighbouring
	// node needs no pavement region, so a short ramp can be consumed beyond its
	// midpoint without leaving overlapping independently owned regions.
	for _, n := range parser.g.SortedIntersections() {
		r, region := requests[n.ID], regions[n.ID]
		r.ClassifyOnly = false
		for i := range r.Ports {
			p := &r.Ports[i]
			w := parser.g.Ways[p.WayID]
			other := w.To
			if p.Incoming {
				other = w.From
			}
			p.MaxTrim = p.Length * .45
			if regions[other].Kind == "continuation" || regions[other].Kind == "terminal" {
				p.MaxTrim = p.Length * .95
			}
		}
		{
			var err error
			region, err = generate(context.Background(), r)
			if err != nil {
				parser.err = err
				return parser
			}
		}
		junction.CompileRegionSurface(r, &region)
		n.Kind = region.Kind
		n.Region = &region
		for _, p := range r.Ports {
			w := parser.g.Ways[p.WayID]
			if p.Incoming {
				w.SetExitRegion(region.Trims[p.WayID], n.Region)
			} else {
				w.StartTrim = region.Trims[p.WayID]
			}
		}
	}
	return parser
}
