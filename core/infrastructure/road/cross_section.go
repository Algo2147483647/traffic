package model

import (
	"fmt"
	"math"
	"sort"
)

// CrossSection uses reference arc station (metres), stable left-to-right lane
// slots and an offset from the road reference. Zero width births/ends a lane.
// Cubic smoothstep between stations gives zero transverse derivative at knots.
type CrossSection struct {
	S      float64   `json:"s"`
	Offset float64   `json:"offset"`
	Widths []float64 `json:"lane_widths"`
}
type SurfaceSection struct {
	S     float64 `json:"s"`
	Edges []Vec3  `json:"edges"`
}

func (w *Way) SectionAt(s float64) CrossSection {
	if len(w.CrossSections) == 0 {
		widths := make([]float64, w.Lanes)
		for i := range widths {
			widths[i] = w.LaneWidth
		}
		return CrossSection{S: s, Offset: w.CarriagewayOffset, Widths: widths}
	}
	i := sort.Search(len(w.CrossSections), func(i int) bool { return w.CrossSections[i].S >= s })
	if i == 0 {
		return w.CrossSections[0]
	}
	if i == len(w.CrossSections) {
		return w.CrossSections[i-1]
	}
	a, b := w.CrossSections[i-1], w.CrossSections[i]
	t := (s - a.S) / (b.S - a.S)
	t = t * t * (3 - 2*t)
	out := CrossSection{S: s, Offset: a.Offset + (b.Offset-a.Offset)*t, Widths: make([]float64, w.Lanes)}
	for j := range out.Widths {
		out.Widths[j] = a.Widths[j] + (b.Widths[j]-a.Widths[j])*t
	}
	return out
}
func (c CrossSection) Width() float64 {
	v := 0.
	for _, w := range c.Widths {
		v += w
	}
	return v
}
func (c CrossSection) LaneOffset(lane float64) float64 {
	lane = math.Max(0, math.Min(float64(len(c.Widths)-1), lane))
	lo := int(lane)
	hi := min(lo+1, len(c.Widths)-1)
	center := func(i int) float64 {
		v := c.Offset - c.Width()/2
		for j := 0; j < i; j++ {
			v += c.Widths[j]
		}
		return v + c.Widths[i]/2
	}
	return center(lo) + (center(hi)-center(lo))*(lane-float64(lo))
}
func (w *Way) LaneWidthAt(s float64, lane int) float64 {
	if lane < 0 || lane >= w.Lanes {
		return 0
	}
	return w.SectionAt(s).Widths[lane]
}
func (w *Way) LaneOpen(s float64, lane int) bool {
	return w.LaneWidthAt(s, lane) >= math.Min(2.5, w.LaneWidth*.8)
}
func (w *Way) LaneEnd(s float64, lane int) float64 {
	if !w.LaneOpen(s, lane) {
		return s
	}
	for _, c := range w.CrossSections {
		if c.S > s && !w.LaneOpen(c.S, lane) {
			lo, hi := s, c.S
			for j := 0; j < 32; j++ {
				mid := (lo + hi) / 2
				if w.LaneOpen(mid, lane) {
					lo = mid
				} else {
					hi = mid
				}
			}
			return lo
		}
	}
	return w.Length
}
func (w *Way) LanePoint(s, lane float64) Vec3 {
	if len(w.Surface) > 0 {
		i := sort.Search(len(w.Surface), func(i int) bool { return w.Surface[i].S >= s })
		lane = math.Max(0, math.Min(float64(w.Lanes-1), lane))
		lo := int(lane)
		hi := min(lo+1, w.Lanes-1)
		center := func(section SurfaceSection) Vec3 {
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
	return p.Position.Add(p.Lateral.Mul(w.SectionAt(s).LaneOffset(lane)))
}
func (w *Way) compileCrossSections() error {
	if len(w.CrossSections) == 0 {
		return nil
	}
	if len(w.CrossSections) < 2 {
		return fmt.Errorf("cross_sections requires at least two stations")
	}
	for i, c := range w.CrossSections {
		if math.IsNaN(c.S) || math.IsInf(c.S, 0) || math.IsNaN(c.Offset) || math.IsInf(c.Offset, 0) || len(c.Widths) != w.Lanes {
			return fmt.Errorf("invalid cross section %d", i)
		}
		if c.S < 0 || c.S > w.Length+1e-5 || (i > 0 && c.S <= w.CrossSections[i-1].S) {
			return fmt.Errorf("unordered cross section station %d", i)
		}
		for _, v := range c.Widths {
			if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 20 {
				return fmt.Errorf("invalid lane width")
			}
		}
		if c.Width() < 1 {
			return fmt.Errorf("empty road surface")
		}
	}
	if math.Abs(w.CrossSections[0].S) > 1e-6 || math.Abs(w.CrossSections[len(w.CrossSections)-1].S-w.Length) > 1e-4 {
		return fmt.Errorf("cross sections must cover full spatial length %.6f", w.Length)
	}
	constant := true
	for _, c := range w.CrossSections[1:] {
		if c.Offset != w.CrossSections[0].Offset {
			constant = false
		}
		for i, v := range c.Widths {
			if v != w.CrossSections[0].Widths[i] {
				constant = false
			}
		}
	}
	if constant {
		return nil
	}
	// Densify exactly straight reference paths too: tapered lanes have curved paths.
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
	return nil
}
func (w *Way) compileSurface() {
	w.Surface = nil
	for _, p := range w.Spatial.Samples {
		c := w.SectionAt(p.S)
		section := SurfaceSection{S: p.S}
		offset := c.Offset - c.Width()/2
		section.Edges = append(section.Edges, p.Position.Add(p.Lateral.Mul(offset)))
		for _, width := range c.Widths {
			offset += width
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
	c := w.SectionAt(s)
	v := 0.
	for l := lo; l <= hi; l++ {
		v += c.Widths[l]
	}
	return v
}
func (w *Way) LaneSpanPose(s float64, lanes []int) Pose3D {
	lo, hi := lanes[0], lanes[0]
	for _, l := range lanes {
		lo = min(lo, l)
		hi = max(hi, l)
	}
	center := func(s float64) Vec3 {
		p := w.Spatial.Sample(s)
		c := w.SectionAt(s)
		left := c.Offset - c.Width()/2
		for i := 0; i < lo; i++ {
			left += c.Widths[i]
		}
		width := 0.
		for i := lo; i <= hi; i++ {
			width += c.Widths[i]
		}
		return p.Position.Add(p.Lateral.Mul(left + width/2))
	}
	p := w.Spatial.Sample(s)
	p.Position = center(s)
	d := center(math.Min(w.Length, s+.25)).Sub(center(math.Max(0, s-.25)))
	if d.Length() > 1e-9 {
		p.Tangent = d.Unit()
	}
	return p
}
