package maths

func Chain3(points []Vec3) []float64 {
	out := make([]float64, len(points))
	for i := 1; i < len(points); i++ {
		out[i] = out[i-1] + Distance3(points[i-1], points[i])
	}
	return out
}
func PolylineLength3(points []Vec3) float64 {
	d := 0.
	for i := 1; i < len(points); i++ {
		d += Distance3(points[i-1], points[i])
	}
	return d
}
