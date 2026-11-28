// Package compile translates a city configuration into a validated road graph.
package compile

import (
	"maps"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/junction"
)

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
		compileRegions().
		parseTraffic()
	if p.err != nil {
		return nil, p.err
	}
	p.g.MarkFinalized()
	return p.g, nil
}

func newGraph(cfg road.CityConfig, nodes map[string]*junction.Intersection) *road.Graph {
	return &road.Graph{
		WorldUnitsPerKM: 1000,
		Interchanges:    maps.Clone(cfg.Interchanges),
		CityInfo:        cfg.CityInfo, RoadPolicy: cfg.RoadPolicy,
		Simulation:    cfg.Simulation,
		Intersections: nodes,
		Ways:          make(map[string]*road.Way, len(cfg.Ways)),
		Outgoing:      make(map[string][]*road.Way),
		Incoming:      make(map[string][]*road.Way),
	}
}

func (p *Parser) compileGraphWays() *Parser {
	if p.err == nil {
		p.err = p.g.BuildWays(p.cfg)
	}
	return p
}

func (p *Parser) compileRegions() *Parser {
	if p.err == nil {
		p.err = p.g.BuildRegions(p.cfg.RegionGenerator)
	}
	return p
}

func (parser *Parser) parseTraffic() *Parser {
	if parser.err != nil {
		return parser
	}
	if parser.PrepareTraffic != nil {
		parser.err = parser.PrepareTraffic(parser.g, &parser.cfg)
		if parser.err != nil {
			return parser
		}
	}
	parser.err = road.BuildJunctionTraffic(parser.g, parser.cfg.Intersections)
	if parser.err == nil && parser.ValidateTraffic != nil {
		parser.err = parser.ValidateTraffic(parser.g)
	}
	return parser
}
