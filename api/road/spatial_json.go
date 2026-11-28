package road

import (
	"encoding/json"
	"fmt"
	domain "traffic/core/infrastructure/road"
)

type CityDocument domain.CityConfig
type cityJSON CityDocument

func (c *CityDocument) UnmarshalJSON(data []byte) error {
	var raw cityJSON
	if e := json.Unmarshal(data, &raw); e != nil {
		return e
	}
	*c = CityDocument(raw)
	if c.SchemaVersion == "" {
		return nil
	} // Explicit legacy importer/test compatibility.
	if c.SchemaVersion != domain.SpatialSchema {
		return fmt.Errorf("unsupported road schema %q", c.SchemaVersion)
	}
	var doc struct {
		Interchanges []struct {
			Center map[string]*float64 `json:"center"`
		} `json:"interchanges"`
		Intersections []struct {
			Position  map[string]*float64 `json:"position"`
			Elevation *float64            `json:"elevation"`
		}
		Ways []struct {
			Alignment []struct {
				Controls []map[string]*float64 `json:"controls"`
			} `json:"alignment_3d"`
		}
	}
	if e := json.Unmarshal(data, &doc); e != nil {
		return e
	}
	for i, g := range doc.Interchanges {
		for _, k := range []string{"x", "y", "z"} {
			if g.Center[k] == nil {
				return fmt.Errorf("interchange %s: missing center.%s", c.Interchanges[i].ID, k)
			}
		}
	}
	for i, n := range doc.Intersections {
		if n.Elevation != nil {
			return fmt.Errorf("node %s: separate elevation is forbidden in spatial JSON", c.Intersections[i].ID)
		}
		for _, k := range []string{"x", "y", "z"} {
			if n.Position[k] == nil {
				return fmt.Errorf("node %s: missing position.%s", c.Intersections[i].ID, k)
			}
		}

	}
	for i, w := range doc.Ways {
		for _, curve := range w.Alignment {
			for _, p := range curve.Controls {
				for _, k := range []string{"x", "y", "z"} {
					if p[k] == nil {
						return fmt.Errorf("way %s: missing control.%s", c.Ways[i].ID, k)
					}
				}
			}
		}
	}
	for _, w := range c.Ways {
		if len(w.Points) > 0 || len(w.Alignment) == 0 {
			return fmt.Errorf("way %s: spatial schema requires alignment_3d and forbids points", w.ID)
		}
	}
	return nil
}
