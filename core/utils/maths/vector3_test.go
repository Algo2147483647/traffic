package maths

import (
	"math"
	"testing"
)

func TestUnitRejectsInvalidDirection(t *testing.T) {
	for _, v := range []Vec3{{}, {X: math.Inf(1)}, {Z: math.NaN()}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid direction silently accepted")
				}
			}()
			v.Unit()
		}()
	}
}
