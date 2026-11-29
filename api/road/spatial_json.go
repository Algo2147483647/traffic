package road

import (
	"encoding/json"
	"fmt"
	domain "traffic/core/infrastructure/road"
)

type CityDocument domain.CityConfig

func (c *CityDocument) UnmarshalJSON(data []byte) error {
	var raw domain.CityConfig
	if e := json.Unmarshal(data, &raw); e != nil {
		return e
	}
	*c = CityDocument(raw)

	var doc struct {
		Interchanges  spatialFields
		Intersections spatialFields
		Ways          []struct {
			Points json.RawMessage `json:"points"`
		}
	}
	if e := json.Unmarshal(data, &doc); e != nil {
		return e
	}
	for id, g := range doc.Interchanges {
		if g.Center == nil {
			return fmt.Errorf("interchange %s: missing center", id)
		}
	}
	for id, n := range doc.Intersections {
		if n.Elevation != nil {
			return fmt.Errorf("node %s: separate elevation is forbidden in spatial JSON", id)
		}
		if n.Position == nil {
			return fmt.Errorf("node %s: missing position", id)
		}
	}

	for i, w := range c.Ways {
		if doc.Ways[i].Points != nil || len(w.Alignment) == 0 {
			return fmt.Errorf("way %s: spatial schema requires reference_line and forbids points", w.ID)
		}
	}
	return nil
}

type spatialField struct {
	Center, Position json.RawMessage
	Elevation        *float64
}

type spatialFields map[string]spatialField
