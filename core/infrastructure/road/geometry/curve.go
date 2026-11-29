package geometry

import "traffic/core/utils/maths"

type ArcElevation struct {
	Start, End float64
	From, Span float64
}
type Curve struct {
	ArcElevation *ArcElevation `json:"arc_elevation,omitempty"`
	Surface      *Surface      `json:"-"`
	Weights      []float64     `json:"weights,omitempty"`
	Controls     []maths.Vec3  `json:"controls"`
	BankStart    float64       `json:"bank_start"`
	BankEnd      float64       `json:"bank_end"`
}

func (c Curve) Eval(t float64) (maths.Vec3, maths.Vec3, maths.Vec3) {
	if len(c.Weights) > 0 {
		return c.evalRational(t)
	}
	n := len(c.Controls) - 1
	var dBuffer, ddBuffer [8]maths.Vec3
	d := dBuffer[:]
	if n > len(d) {
		d = make([]maths.Vec3, n)
	}
	d = d[:n]
	for i := range d {
		d[i] = c.Controls[i+1].Sub(c.Controls[i]).Mul(float64(n))
	}
	dd := ddBuffer[:]
	if n-1 > len(dd) {
		dd = make([]maths.Vec3, n-1)
	}
	dd = dd[:n-1]
	for i := range dd {
		dd[i] = d[i+1].Sub(d[i]).Mul(float64(n - 1))
	}
	a := maths.Vec3{}
	if len(dd) > 0 {
		a = maths.Bezier3(dd, t)
	}
	p, v := maths.Bezier3(c.Controls, t), maths.Bezier3(d, t)
	if c.Surface != nil {
		return c.Surface.Compose(p, v, a)
	}
	return p, v, a
}

// Quintic interpolates positions, first and second parameter derivatives exactly.
func Quintic(a, b, da, db, dda, ddb maths.Vec3) Curve {
	return Curve{Controls: []maths.Vec3{a, a.Add(da.Mul(.2)), a.Add(da.Mul(.4)).Add(dda.Mul(.05)), b.Sub(db.Mul(.4)).Add(ddb.Mul(.05)), b.Sub(db.Mul(.2)), b}}
}
func Curvature(d, dd maths.Vec3) maths.Vec3 {
	v2 := d.Dot(d)
	return dd.Sub(d.Mul(dd.Dot(d) / v2)).Mul(1 / v2)
}

// evalRational evaluates a rational Bezier curve and its exact derivatives.
func (c Curve) evalRational(t float64) (maths.Vec3, maths.Vec3, maths.Vec3) {
	n := len(c.Controls) - 1
	weighted := make([]maths.Vec3, n+1)
	for i, p := range c.Controls {
		weighted[i] = p.Mul(c.Weights[i])
	}
	derivative := func(points []maths.Vec3) []maths.Vec3 {
		out := make([]maths.Vec3, len(points)-1)
		for i := range out {
			out[i] = points[i+1].Sub(points[i]).Mul(float64(len(out)))
		}
		return out
	}
	weights := make([]maths.Vec3, n+1)
	for i, w := range c.Weights {
		weights[i] = maths.Vec3{X: w}
	}
	d, wd := derivative(weighted), derivative(weights)
	h := maths.Bezier3(weighted, t)
	w := maths.Bezier3(weights, t).X
	dw := maths.Bezier3(wd, t).X
	ddw := maths.Bezier3(derivative(wd), t).X
	p := h.Mul(1 / w)
	v := maths.Bezier3(d, t).Sub(p.Mul(dw)).Mul(1 / w)
	a := maths.Bezier3(derivative(d), t).Sub(v.Mul(2 * dw)).Sub(p.Mul(ddw)).Mul(1 / w)
	if e := c.ArcElevation; e != nil {
		u := e.From + e.Span*t
		h := u * u * u * (10 + u*(-15+6*u))
		dh := 30 * u * u * (1 - u) * (1 - u)
		ddh := 60 * u * (1 - u) * (1 - 2*u)
		p.Z = e.Start + (e.End-e.Start)*h
		v.Z = (e.End - e.Start) * dh * e.Span
		a.Z = (e.End - e.Start) * ddh * e.Span * e.Span
	}
	if c.Surface != nil {
		return c.Surface.Compose(p, v, a)
	}
	return p, v, a
}
