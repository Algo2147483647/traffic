package model

import (
	"fmt"
)

func auditGraphGeometry(graph *Graph, constraints SpatialConstraints) error {
	audit, e := AuditSpatial(graph, constraints.MinClearance, constraints.DeckThickness)
	if e != nil {
		return e
	}
	graph.SpatialAudit = audit
	if constraints.MaxGrade > 0 && audit.MaxGrade > constraints.MaxGrade {
		return fmt.Errorf("network grade %.4f exceeds %.4f", audit.MaxGrade, constraints.MaxGrade)
	}
	if constraints.MinRadius > 0 && audit.MinRadius > 0 && audit.MinRadius < constraints.MinRadius {
		return fmt.Errorf("network radius %.2fm below %.2fm", audit.MinRadius, constraints.MinRadius)
	}
	if e := AuditRegionClearance(graph, constraints.MinClearance, constraints.DeckThickness); e != nil {
		return e
	}

	return nil
}
