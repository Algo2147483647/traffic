package network

import (
	"encoding/json"
	"fmt"
	protocol "traffic/api/protocol"
	domain "traffic/core/infrastructure/road/network"
)

func DecodePlan(data []byte) (domain.Plan, error) {
	var wire struct {
		Schema string `json:"schema"`

		Steps []struct {
			ID         string          `json:"id"`
			Capability string          `json:"capability"`
			Input      json.RawMessage `json:"input"`
		} `json:"steps"`
	}
	var out domain.Plan
	if e := protocol.DecodeBytes(data, &wire); e != nil {
		return out, e
	}
	if wire.Schema != domain.Schema {
		return out, fmt.Errorf("unsupported design schema %q", wire.Schema)
	}
	out.Schema = wire.Schema
	for _, s := range wire.Steps {
		var v any
		switch s.Capability {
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
