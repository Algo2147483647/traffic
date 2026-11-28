package geometry

import "traffic/core/utils/maths"

type Curve struct {
	Surface   *Surface     `json:"-"`
	Controls  []maths.Vec3 `json:"controls"`
	BankStart float64      `json:"bank_start"`
	BankEnd   float64      `json:"bank_end"`
}

func (c Curve) Eval(t float64) (maths.Vec3, maths.Vec3, maths.Vec3) {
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
