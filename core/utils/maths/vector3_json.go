package maths

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func (v Vec3) MarshalJSON() ([]byte, error) {
	return json.Marshal([3]float64{v.X, v.Y, v.Z})
}

func (v *Vec3) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	var xyz []*float64
	if len(data) > 0 && data[0] == '{' {
		// Older maps and saved sessions used named components.
		var old struct{ X, Y, Z *float64 }
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&old); err != nil {
			return err
		}
		xyz = []*float64{old.X, old.Y, old.Z}
	} else if err := json.Unmarshal(data, &xyz); err != nil {
		return err
	}
	if len(xyz) != 3 || xyz[0] == nil || xyz[1] == nil || xyz[2] == nil {
		return fmt.Errorf("expected three numeric coordinates [x,y,z]")
	}
	*v = Vec3{X: *xyz[0], Y: *xyz[1], Z: *xyz[2]}
	return nil
}
