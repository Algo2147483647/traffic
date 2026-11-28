// Package compile translates a city configuration into a validated road graph.
package compile

import (
	"maps"
	"slices"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/infrastructure/road/signals"
)

// Parser accepts optional hooks for callers that supply or validate traffic controls.
// A parse owns its candidate graph. Only a successfully finalized graph is returned.
type Parser struct {
	g               *road.Graph
	cfg             road.CityConfig
	err             error
	PrepareTraffic  func(*road.Graph, *road.CityConfig) error
	ValidateTraffic func(*road.Graph) error
}

func BuildGraph(cfg road.CityConfig) (*road.Graph, error) {
	return (Parser{}).Parse(cfg, cfg.Intersections.NewIntersections())
}

func (p Parser) Parse(cfg road.CityConfig, nodes map[string]*junction.Intersection) (*road.Graph, error) {
	p.cfg, p.g = cfg, newGraph(cfg, nodes)
	p.compileGraphWays().
		compileRegions().parseTraffic()
	return p.g, p.err
}

func newGraph(cfg road.CityConfig, nodes map[string]*junction.Intersection) *road.Graph {
	groups := make([]road.Interchange, 0, len(cfg.Interchanges))
	for _, id := range slices.Sorted(maps.Keys(cfg.Interchanges)) {
		groups = append(groups, road.Interchange{ID: id, InterchangeConfig: cfg.Interchanges[id]})
	}
	return &road.Graph{
		WorldUnitsPerKM: cfg.WorldUnitsPerKM,
		Interchanges:    groups,
		Name:            cfg.Name,
		Description:     cfg.Description,
		DrivingSide:     cfg.DrivingSide,
		MovementRules:   cfg.MovementRules,
		Bounds:          cfg.Bounds,
		Simulation:      cfg.Simulation,
		Intersections:   nodes,
		Ways:            make(map[string]*road.Way, len(cfg.Ways)),
		Outgoing:        make(map[string][]*road.Way),
		Incoming:        make(map[string][]*road.Way),
	}
}

func (parser *Parser) parseTraffic() *Parser {
	if parser.err != nil {
		return parser
	}
	inputs := map[string]signals.TrafficControlConfig{}
	for id, n := range parser.cfg.Intersections {
		inputs[id] = n.Traffic
	}
	parser.err = compileGraphTraffic(parser.g, inputs)
	return parser
}
