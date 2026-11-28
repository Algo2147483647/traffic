package communications

import (
	"bytes"
	"fmt"
	"math"
	"os"
	api "traffic/api/protocol"
	domain "traffic/core/infrastructure/communications"
	"traffic/core/utils/maths"
)

type Layout = domain.Layout

func Load(path string) (*Layout, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	return DecodeLayout(b)
}
func DecodeLayout(b []byte) (*Layout, error) {
	var l Layout
	if e := api.Decode(bytes.NewReader(b), &l); e != nil {
		return nil, e
	}
	if l.Schema != 1 || l.CoordinateSystem != "local-meters-x-east-y-south-z-up" {
		return nil, fmt.Errorf("unsupported radio schema or coordinate system")
	}
	if e := ValidateLayout(&l); e != nil {
		return nil, e
	}
	return &l, nil
}

func ValidateLayout(l *Layout) error {
	if t := l.Traffic; t != nil {
		for _, v := range []float64{t.Interval, t.QueueLimit, t.Efficiency, t.MaxEfficiency, t.Gap} {
			if !maths.Finite(v) || v <= 0 {
				return fmt.Errorf("invalid radio traffic parameter")
			}
		}
		if !maths.Finite(t.OfferedRate) || t.OfferedRate < 0 || t.Interval < .05 || math.Abs(t.Interval/.05-math.Round(t.Interval/.05)) > 1e-7 || t.Efficiency > 1 || t.Gap < 1 {
			return fmt.Errorf("invalid traffic rate, slot interval or efficiency")
		}
	}
	p := l.Profile
	if p.Model != "log-distance" || p.Version != "1" {
		return fmt.Errorf("unsupported radio model/version")
	}
	for _, v := range []float64{p.ReferenceDistance, p.PathLossExponent, p.ReceiverHeight, p.Sensitivity, p.Temperature} {
		if !maths.Finite(v) || v <= 0 {
			return fmt.Errorf("radio physical parameters must be finite and positive")
		}
	}
	for _, v := range []float64{p.ReceiverGain, p.VehicleLoss, p.NoiseFigure} {
		if !maths.Finite(v) {
			return fmt.Errorf("nonfinite radio gain/loss")
		}
	}
	if p.VehicleLoss < 0 || p.NoiseFigure < 0 {
		return fmt.Errorf("radio losses cannot be negative")
	}
	if d := l.Deployment; d != nil {
		if (d.Pattern != "hex-pointy" && d.Pattern != "circle-close-packed") || !maths.Finite(d.Radius) || d.Radius <= 0 || d.MaxX <= d.MinX || d.MaxY <= d.MinY {
			return fmt.Errorf("invalid hex deployment")
		}
		for _, v := range []float64{d.Origin.X, d.Origin.Y, d.Origin.Z, d.MinX, d.MinY, d.MaxX, d.MaxY} {
			if !maths.Finite(v) {
				return fmt.Errorf("nonfinite deployment bounds")
			}
		}
	}
	sites, cells := map[string]bool{}, map[string]bool{}
	for _, s := range l.Sites {
		if s.ID == "" || sites[s.ID] || len(s.Sectors) == 0 {
			return fmt.Errorf("invalid or duplicate site %q", s.ID)
		}
		sites[s.ID] = true
		if d := l.Deployment; d != nil {
			rowPitch, spacing := 1.5*d.Radius, math.Sqrt(3)*d.Radius
			if d.Pattern == "circle-close-packed" {
				rowPitch, spacing = math.Sqrt(3)*d.Radius, 2*d.Radius
			}
			row := (s.Position.Y - d.Origin.Y) / rowPitch
			col := (s.Position.X-d.Origin.X)/spacing - row/2
			if math.Abs(s.CoverageRadius-d.Radius) > 1e-6 || math.Abs(row-math.Round(row)) > 1e-6 || math.Abs(col-math.Round(col)) > 1e-6 {
				return fmt.Errorf("site %s is outside the declared hex lattice", s.ID)
			}
		}
		for _, v := range []float64{s.Position.X, s.Position.Y, s.Position.Z, s.MastHeight, s.CoverageRadius} {
			if !maths.Finite(v) {
				return fmt.Errorf("nonfinite site geometry")
			}
		}
		if s.MastHeight < 0 || s.CoverageRadius <= 0 {
			return fmt.Errorf("invalid mast or display radius")
		}
		for _, c := range s.Sectors {
			if c.ID == "" || cells[c.ID] {
				return fmt.Errorf("duplicate or empty cell ID")
			}
			cells[c.ID] = true
			for _, v := range []float64{c.Frequency, c.Bandwidth, c.Power, c.HorizontalWidth, c.VerticalWidth} {
				if !maths.Finite(v) || v <= 0 {
					return fmt.Errorf("invalid carrier or beamwidth")
				}
			}
			for _, v := range []float64{c.Azimuth, c.Tilt, c.Gain, c.Attenuation} {
				if !maths.Finite(v) {
					return fmt.Errorf("nonfinite antenna pattern")
				}
			}
			if c.HorizontalWidth > 360 || c.VerticalWidth > 180 || c.Attenuation < 0 || c.Bandwidth > c.Frequency || p.ReferenceDistance < 10*299792458/c.Frequency {
				return fmt.Errorf("invalid antenna pattern or reference distance")
			}
		}
	}
	return nil
}
