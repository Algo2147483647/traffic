package model

func continuousNode(n *Intersection) bool {
	return n.Kind == "continuation" || n.Kind == "grade_transition"
}
