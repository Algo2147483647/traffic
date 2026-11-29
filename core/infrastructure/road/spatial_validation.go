package model

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

type SpatialConstraints struct {
	MaxGrade      float64 `json:"max_grade"`
	MinRadius     float64 `json:"min_radius" legacy:"min_radius_m,1"`
	MinClearance  float64 `json:"min_clearance" legacy:"min_clearance_m,1"`
	DeckThickness float64 `json:"deck_thickness" legacy:"deck_thickness_m,1"`
}
type SpatialAudit struct {
	Ways         int     `json:"ways"`
	Crossings    int     `json:"crossings"`
	MinClearance float64 `json:"min_clearance" legacy:"min_clearance_m,1"`
	MaxGrade     float64 `json:"max_grade"`
	MinRadius    float64 `json:"min_radius" legacy:"min_radius_m,1"`
}

// AuditSpatial checks road envelopes, not just the coincidence of XY centre lines.
// Region-owned intervals are audited by AuditRegionClearance instead.
func AuditSpatial(g *Graph, minClearance, deckThickness float64) (SpatialAudit, error) {
	report := SpatialAudit{MinClearance: math.Inf(1), MinRadius: math.Inf(1)}
	type segment struct {
		w     *Way
		a, b  geometry.Pose3D
		index int
		width float64
	}
	bins := map[[2]int][]segment{}
	count := 0
	for _, w := range g.Ways {

		report.Ways++
		for _, p := range w.Spatial.Samples {
			report.MaxGrade = math.Max(report.MaxGrade, math.Abs(p.Grade))
			if p.Curvature > 1e-9 {
				report.MinRadius = math.Min(report.MinRadius, 1/p.Curvature)
			}
		}
		for i := 1; i < len(w.Spatial.Samples); i++ {
			a, b := w.Spatial.Samples[i-1], w.Spatial.Samples[i]
			if b.S <= w.StartTrim || a.S >= w.Length-w.EndTrim {
				continue
			}
			if a.S < w.StartTrim {
				a = w.Spatial.Sample(w.StartTrim)
			}
			if b.S > w.Length-w.EndTrim {
				b = w.Spatial.Sample(w.Length - w.EndTrim)
			}
			a.Position = a.Position.Add(a.Lateral.Mul(w.OffsetAt(a.S)))
			b.Position = b.Position.Add(b.Lateral.Mul(w.OffsetAt(b.S)))
			width := w.Width()
			s := segment{w, a, b, count, width}
			count++
			pad := width/2 + .5
			checked := map[int]bool{}
			for x := int(math.Floor((math.Min(a.Position.X, b.Position.X) - pad) / 25)); x <= int(math.Floor((math.Max(a.Position.X, b.Position.X)+pad)/25)); x++ {
				for y := int(math.Floor((math.Min(a.Position.Y, b.Position.Y) - pad) / 25)); y <= int(math.Floor((math.Max(a.Position.Y, b.Position.Y)+pad)/25)); y++ {
					key := [2]int{x, y}
					for _, other := range bins[key] {
						if checked[other.index] || (other.w == w && math.Abs(a.S-other.a.S) < 2*float64(w.Lanes)*w.LaneWidth+5) {
							continue
						}
						checked[other.index] = true
						u, v, d := maths.ClosestXY(a.Position, b.Position, other.a.Position, other.b.Position)
						if d > (width+other.width)/2 {
							continue
						}
						sa, sb := a.S+u*(b.S-a.S), other.a.S+v*(other.b.S-other.a.S)
						// Sampling density may differ across a straight/curved join.
						// Compare the closest stations, not segment start stations.
						if other.w == w && math.Abs(sa-sb) < width+other.width+5 {
							continue
						}
						connected := false
						for _, n := range []string{w.From, w.To} {
							if other.w == w || (n != other.w.From && n != other.w.To) {
								continue
							}
							da, db := sa, sb
							if n == w.To {
								da = w.Length - sa
							}
							if n == other.w.To {
								db = other.w.Length - sb
							}
							limitA, limitB := w.StartTrim, other.w.StartTrim
							if n == w.To {
								limitA = w.EndTrim
							}
							if n == other.w.To {
								limitB = other.w.EndTrim
							}
							mouthPad := (width + other.width) / 2
							if da <= limitA+mouthPad && db <= limitB+mouthPad {
								connected = true
							}
						}
						if connected {
							continue
						}
						za, zb := a.Position.Z+u*(b.Position.Z-a.Position.Z), other.a.Position.Z+v*(other.b.Position.Z-other.a.Position.Z)
						clear := math.Abs(za-zb) - deckThickness - w.Width()/2*math.Abs(w.Spatial.Sample(sa).Lateral.Z) - other.w.Width()/2*math.Abs(other.w.Spatial.Sample(sb).Lateral.Z)
						report.Crossings++
						report.MinClearance = math.Min(report.MinClearance, clear)
						if clear < minClearance {
							return report, fmt.Errorf("spatial clearance %.2fm < %.2fm: %s at %.1fm / %s at %.1fm", clear, minClearance, w.ID, sa, other.w.ID, sb)
						}
					}
					bins[key] = append(bins[key], s)
				}
			}
		}
	}
	if math.IsInf(report.MinClearance, 1) {
		report.MinClearance = 0
	}
	if math.IsInf(report.MinRadius, 1) {
		report.MinRadius = 0
	}
	return report, nil
}
