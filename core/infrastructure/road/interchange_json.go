package model

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// InterchangeConfigs stores road document interchanges by ID in JSON.
type InterchangeConfigs []Interchange

type documentInterchange struct {
	Interchange
	ID string `json:"id,omitempty"`
}

func (groups InterchangeConfigs) MarshalJSON() ([]byte, error) {
	byID := make(map[string]documentInterchange, len(groups))
	for _, n := range groups {
		if _, exists := byID[n.ID]; exists {
			return nil, fmt.Errorf("duplicate interchange %q", n.ID)
		}
		byID[n.ID] = documentInterchange{Interchange: n}
	}
	return json.Marshal(byID)
}

func (groups *InterchangeConfigs) UnmarshalJSON(data []byte) error {
	var byID map[string]documentInterchange
	if err := json.Unmarshal(data, &byID); err != nil {
		return err
	}
	result := make(InterchangeConfigs, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		n := byID[id].Interchange
		n.ID = id
		result = append(result, n)
	}
	*groups = result
	return nil
}
