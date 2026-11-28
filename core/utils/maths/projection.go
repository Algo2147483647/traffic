package maths

// Matrix3 is a row-major homogeneous 2D transform. It maps local coordinates
// into world coordinates.
type Matrix3 [3][3]float64

func Transform(position, tangent Vec3) Matrix3 {
	t := tangent.XY().Normalize()
	return Matrix3{
		{t.X, -t.Y, position.X},
		{t.Y, t.X, position.Y},
		{0, 0, 1},
	}
}

func Translation(position Vec3) Matrix3 {
	return Matrix3{{1, 0, position.X}, {0, 1, position.Y}, {0, 0, 1}}
}

func RelativeTo(origin Vec3, world Matrix3) Matrix3 {
	world[0][2] -= origin.X
	world[1][2] -= origin.Y
	return world
}
