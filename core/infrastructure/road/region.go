package model

import (
	"traffic/core/infrastructure/road/junction"
)

func (w *Way) SetExitRegion(trim float64, r *junction.JunctionRegion) {
	w.EndTrim = trim
	w.exitRegion = r
}
