package model

import (
	"math"
	"sort"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/utils/maths"
)

type CrossSection struct {
	S      float64 `json:"s"`
	Offset float64 `json:"offset"`
}

func (w *Way) OffsetAt(s float64) float64 {
	sections := w.CrossSections
	if len(sections) == 0 {
		return 0
	}
	i := sort.Search(len(sections), func(i int) bool { return sections[i].S >= s })
	if i == 0 {
		return sections[0].Offset
	}
	if i == len(sections) {
		return sections[i-1].Offset
	}
	a, b := sections[i-1], sections[i]
	t := (s - a.S) / (b.S - a.S)
	return a.Offset + (b.Offset-a.Offset)*t*t*(3-2*t)
}

func (w *Way) sampleOffsets() {
	if len(w.CrossSections) < 2 {
		return
	}
	varying := false
	for _, v := range w.CrossSections[1:] {
		if v.Offset != w.CrossSections[0].Offset {
			varying = true
			break
		}
	}
	if !varying {
		return
	}
	old := w.Spatial
	stations := []float64{0, w.Length}
	for s := 2.; s < w.Length; s += 2 {
		stations = append(stations, s)
	}
	for _, p := range old.Samples {
		stations = append(stations, p.S)
	}
	for _, c := range w.CrossSections {
		stations = append(stations, c.S)
	}
	sort.Float64s(stations)
	w.Spatial.Samples = nil
	last := -1.
	for _, s := range stations {
		if s-last < 1e-7 {
			continue
		}
		w.Spatial.Samples = append(w.Spatial.Samples, old.Sample(s))
		last = s
	}
	return
}
func (w *Way) Width() float64 { return float64(w.Lanes) * w.LaneWidth }
func (w *Way) laneOffset(lane float64) float64 {
	lane = math.Max(0, math.Min(float64(w.Lanes-1), lane))
	return (lane - float64(w.Lanes-1)/2) * w.LaneWidth
}
func (w *Way) LaneWidthAt(_ float64, lane int) float64 {
	if !w.LaneOpen(0, lane) {
		return 0
	}
	return w.LaneWidth
}
func (w *Way) LaneOpen(_ float64, lane int) bool { return lane >= 0 && lane < w.Lanes }
func (w *Way) LaneEnd(s float64, lane int) float64 {
	if !w.LaneOpen(s, lane) {
		return s
	}
	return w.Length
}
func (w *Way) LanePoint(s, lane float64) maths.Vec3 {
	if len(w.Surface) > 0 {
		i := sort.Search(len(w.Surface), func(i int) bool { return w.Surface[i].S >= s })
		lane = math.Max(0, math.Min(float64(w.Lanes-1), lane))
		lo := int(lane)
		hi := min(lo+1, w.Lanes-1)
		center := func(section geometry.SurfaceSection) maths.Vec3 {
			a := section.Edges[lo].Add(section.Edges[lo+1]).Mul(.5)
			b := section.Edges[hi].Add(section.Edges[hi+1]).Mul(.5)
			return a.Mul(1 - (lane - float64(lo))).Add(b.Mul(lane - float64(lo)))
		}
		if i == 0 {
			return center(w.Surface[0])
		}
		if i == len(w.Surface) {
			return center(w.Surface[i-1])
		}
		a, b := w.Surface[i-1], w.Surface[i]
		u := (s - a.S) / (b.S - a.S)
		return center(a).Mul(1 - u).Add(center(b).Mul(u))
	}
	p := w.Spatial.Sample(s)
	return p.Position.Add(p.Lateral.Mul(w.OffsetAt(s) + w.laneOffset(lane)))
}
func (w *Way) compileSurface() {
	w.Surface = nil
	for _, p := range w.Spatial.Samples {

		section := geometry.SurfaceSection{S: p.S}
		offset := w.OffsetAt(p.S) - w.Width()/2
		section.Edges = append(section.Edges, p.Position.Add(p.Lateral.Mul(offset)))
		for range w.Lanes {
			offset += w.LaneWidth
			section.Edges = append(section.Edges, p.Position.Add(p.Lateral.Mul(offset)))
		}
		w.Surface = append(w.Surface, section)
	}
}

func (w *Way) LaneSpanWidth(s float64, lanes []int) float64 {
	lo, hi := lanes[0], lanes[0]
	for _, l := range lanes {
		lo = min(lo, l)
		hi = max(hi, l)
	}
	return float64(hi-lo+1) * w.LaneWidth
}
func (w *Way) LaneSpanPose(s float64, lanes []int) geometry.Pose3D {
	lo, hi := lanes[0], lanes[0]
	for _, l := range lanes {
		lo = min(lo, l)
		hi = max(hi, l)
	}
	center := func(s float64) maths.Vec3 {
		p := w.Spatial.Sample(s)
		return p.Position.Add(p.Lateral.Mul(w.OffsetAt(s) + w.laneOffset(float64(lo+hi)/2)))
	}
	p := w.Spatial.Sample(s)
	p.Position = center(s)
	d := center(math.Min(w.Length, s+.25)).Sub(center(math.Max(0, s-.25)))
	if d.Length() > 1e-9 {
		p.Tangent = d.Unit()
	}
	return p
}
