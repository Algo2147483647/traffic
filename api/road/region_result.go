package road

import (
	"context"
	"fmt"
	"math"
	"traffic/core/infrastructure/road/junction"
)

func GuardRegions(generate junction.RegionGenerator) junction.RegionGenerator {
	if generate == nil {
		return nil
	}
	return func(ctx context.Context, in junction.RegionRequest) (junction.JunctionRegion, error) {
		out, e := generate(ctx, in)
		if e != nil {
			return out, e
		}
		if in.ClassifyOnly {
			if out.ID != in.ID {
				return out, fmt.Errorf("region identity mismatch")
			}
			return out, nil
		}
		return out, validateRegion(in, out)
	}
}
func validateRegion(r junction.RegionRequest, region junction.JunctionRegion) error {
	fail := func(reason string) error { return fmt.Errorf("region %s: %s", r.ID, reason) }
	if region.ID != r.ID {
		return fail("identity mismatch")
	}
	for _, v := range region.Vertices {
		if !v.Finite() {
			return fail("nonfinite surface vertex")
		}
	}
	for _, t := range region.Triangles {
		for _, i := range t {
			if i < 0 || i >= len(region.Vertices) {
				return fail("invalid triangle index")
			}
		}
		a, b, c := region.Vertices[t[0]], region.Vertices[t[1]], region.Vertices[t[2]]
		if b.Sub(a).Cross(c.Sub(a)).Length() < 1e-9 {
			return fail("degenerate surface triangle")
		}
	}
	for _, p := range r.Ports {
		trim, ok := region.Trims[p.WayID]
		if !ok || math.IsNaN(trim) || math.IsInf(trim, 0) || trim < 0 || trim > p.MaxTrim+1e-6 {
			return fail("invalid approach ownership")
		}
		if len(region.Triangles) == 0 {
			if trim != 0 {
				return fail("trim without a surface")
			}
			continue
		}
		edges := p.Edges(p.Station(trim))
		for i := 0; i+1 < len(edges); i++ {
			for j := 0; j <= 4; j++ {
				u := float64(j) / 4
				v := edges[i].Mul(1 - u).Add(edges[i+1].Mul(u))
				z, inside := region.HeightAt(v)
				if !inside || math.Abs(z-v.Z) > 1e-7 {
					return fail(fmt.Sprintf("way %s: mouth at %v outside surface or height mismatch (inside=%t, z=%g)", p.WayID, v, inside, z))
				}
			}
		}
	}
	return nil
}
