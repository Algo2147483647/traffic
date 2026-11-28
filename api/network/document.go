package network

import (
	"encoding/json"
	"fmt"
	interchangeapi "traffic/api/algorithms/interchange"
	protocol "traffic/api/protocol"
	domain "traffic/core/infrastructure/road/network"
)

func DecodePlan(data []byte) (domain.Plan, error) {
	var wire struct {
		Schema      string          `json:"schema"`
		Constraints json.RawMessage `json:"constraints"`
		Steps       []struct {
			ID         string          `json:"id"`
			Capability string          `json:"capability"`
			Input      json.RawMessage `json:"input"`
		} `json:"steps"`
		CrossSections json.RawMessage `json:"cross_sections"`
	}
	var out domain.Plan
	if e := protocol.DecodeBytes(data, &wire); e != nil {
		return out, e
	}
	if wire.Schema != domain.Schema {
		return out, fmt.Errorf("unsupported design schema %q", wire.Schema)
	}
	out.Schema = wire.Schema
	if len(wire.Constraints) > 0 {
		if e := protocol.DecodeBytes(wire.Constraints, &out.Constraints); e != nil {
			return out, e
		}
	}
	if len(wire.CrossSections) > 0 {
		if e := protocol.DecodeBytes(wire.CrossSections, &out.CrossSections); e != nil {
			return out, e
		}
	}
	for _, s := range wire.Steps {
		var v any
		switch s.Capability {
		case "interchange":
			v = &domain.Facility{}
		case "rectangular-grid":
			v = &domain.Grid{}
		case "road-links":
			v = &domain.Links{}
		case "lane-connectivity", "spatial-roads":
			v = &struct{}{}
		default:
			return out, fmt.Errorf("unknown capability %q", s.Capability)
		}
		if e := protocol.DecodeBytes(s.Input, v); e != nil {
			return out, fmt.Errorf("step %s: %w", s.ID, e)
		}
		switch p := v.(type) {
		case *domain.Facility:
			normalized := p.Design
			if p.Selection != nil && normalized.Type == "" {
				matches := 0
				for _, choice := range p.Selection.Choices {
					if choice.ApproachCount == len(p.Selection.Approaches) {
						normalized.Type = choice.Type
						normalized.Conditions = choice.Conditions
						matches++
					}
				}
				if matches != 1 {
					return out, fmt.Errorf("step %s: ambiguous facility selection", s.ID)
				}
			}
			if err := interchangeapi.NormalizeDesign(&normalized); err != nil {
				return out, fmt.Errorf("step %s: %w", s.ID, err)
			}
			p.Design.Conditions = normalized.Conditions
			p.Design.Constraints = normalized.Constraints
			v = *p
		case *domain.Grid:
			v = *p
		case *domain.Links:
			v = *p
		case *struct{}:
			v = *p
		}
		out.Steps = append(out.Steps, domain.Step{ID: s.ID, Capability: s.Capability, Input: v})
	}
	return out, nil
}
