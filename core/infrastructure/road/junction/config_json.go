package junction

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// IntersectionConfigs stores road document nodes by ID in JSON.
type IntersectionConfigs []IntersectionConfig

type documentNode struct {
	IntersectionConfig
	ID string `json:"id,omitempty"`
}

func (nodes IntersectionConfigs) MarshalJSON() ([]byte, error) {
	byID := make(map[string]documentNode, len(nodes))
	for _, n := range nodes {
		if _, exists := byID[n.ID]; exists {
			return nil, fmt.Errorf("duplicate intersection %q", n.ID)
		}
		byID[n.ID] = documentNode{IntersectionConfig: n}
	}
	return json.Marshal(byID)
}

func (nodes *IntersectionConfigs) UnmarshalJSON(data []byte) error {
	var byID map[string]documentNode
	if err := json.Unmarshal(data, &byID); err != nil {
		return err
	}
	result := make(IntersectionConfigs, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		n := byID[id].IntersectionConfig
		n.ID = id
		result = append(result, n)
	}
	*nodes = result
	return nil
}

func (nodes IntersectionConfigs) NewIntersections() map[string]*Intersection {
	result := make(map[string]*Intersection, len(nodes))
	for _, node := range nodes {
		result[node.ID] = &Intersection{IntersectionConfig: node}
	}
	return result
}
