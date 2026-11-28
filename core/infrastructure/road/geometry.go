package model

import (
	"math"
	"traffic/core/utils/maths"
)

type Projection struct {
	Position maths.Vec3
	Distance float64
	Along    float64
	Tangent  maths.Vec3
	Segment  int
}

// Project returns the closest point on the directed way.
func (way *Way) Project(point maths.Vec3) Projection {
	best := Projection{Distance: math.Inf(1), Tangent: maths.Vec3{X: 1}}
	for i := 0; i < len(way.Spatial.Samples)-1; i++ {
		start, end := way.Spatial.Samples[i].Position, way.Spatial.Samples[i+1].Position
		line := end.Sub(start)
		lengthSquared := line.Dot(line)
		t := point.Sub(start).Dot(line) / lengthSquared
		t = math.Max(0, math.Min(1, t))
		projected := start.Add(line.Mul(t))
		d := maths.Distance3(point, projected)
		if d < best.Distance {
			best = Projection{
				Position: projected, Distance: d,
				Along:   way.cumulative[i] + (way.cumulative[i+1]-way.cumulative[i])*t,
				Tangent: line.Normalize(), Segment: i,
			}
		}
	}
	return best
}

// Sample returns the lane-center position and tangent at a distance along a way.
func (way *Way) Sample(along float64, lane int) (maths.Vec3, maths.Vec3) {
	return way.SampleLane(along, float64(lane))
}

// SampleLane accepts a fractional lane index so simulations can render a
// continuous lateral transition between discrete lane centers.
func (way *Way) SampleLane(along, lane float64) (maths.Vec3, maths.Vec3) {
	p := way.Sample3D(along, lane)
	return p.Position, p.Tangent
}
