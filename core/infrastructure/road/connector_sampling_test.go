package model

import (
	"testing"
	"traffic/core/infrastructure/road/geometry"
)

func TestConnectorRuntimeEvaluatesCurve(t *testing.T) {
	curve := geometry.Quintic(Vec3{}, Vec3{X: 20, Y: 10}, Vec3{X: 20}, Vec3{Y: 20}, Vec3{}, Vec3{})
	path, err := CompilePath3D([]Curve3D{curve}, 5)
	if err != nil {
		t.Fatal(err)
	}
	path.Curves = []Curve3D{curve}
	a, b := path.Samples[1], path.Samples[2]
	p := path.Sample((a.S + b.S) / 2)
	expected, _, _ := curve.Eval((a.Parameter + b.Parameter) / 2)
	if p.Position.Sub(expected).Length() > 1e-9 {
		t.Fatal("runtime sampled a chord instead of the quintic")
	}
}
