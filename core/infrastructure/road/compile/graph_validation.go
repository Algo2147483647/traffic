package compile

import (
	"fmt"
	"sort"
	road "traffic/core/infrastructure/road"
)

func (parser *Parser) finishGraph() *Parser {
	if parser.err != nil {
		return parser
	}
	sort.Slice(parser.g.Edges, func(i, j int) bool { return parser.g.Edges[i].WayID < parser.g.Edges[j].WayID })
	if e := compileSpatialConnections(parser.g); e != nil {
		parser.err = e
		return parser
	}
	for _, w := range parser.g.Ways {
		w.SealGeometry()
	}
	if e := auditGraphGeometry(parser.g, parser.cfg.SpatialConstraints); e != nil {
		parser.err = e
		return parser
	}
	parser.g.MarkFinalized()
	return parser
}

func auditGraphGeometry(graph *road.Graph, constraints road.SpatialConstraints) error {
	audit, e := road.AuditSpatial(graph, constraints.MinClearance, constraints.DeckThickness)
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
	if e := road.AuditRegionClearance(graph, constraints.MinClearance, constraints.DeckThickness); e != nil {
		return e
	}

	return nil
}
