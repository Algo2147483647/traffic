package geometry

import "traffic/core/utils/maths"

type Point = maths.Vec3
type Pose struct {
	Position Point   `json:"position"`
	Heading  float64 `json:"heading"`
}
