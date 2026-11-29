package interchange

import (
	"encoding/json"
	"testing"
	protocol "traffic/api/protocol"
	contract "traffic/core/infrastructure/road/interchange"
)

func TestInterchangeWireUnits(t *testing.T) {
	var in contract.Input
	old := []byte(`{"center":{"x":0,"y":-6000,"z":0},"conditions":{"lane_width_m":3.75,"speed_limit_kmh":72}}`)
	if err := protocol.DecodeBytes(old, &in); err != nil {
		t.Fatal(err)
	}
	if in.Conditions.SpeedLimit != 20 || in.Conditions.LaneWidth != 3.75 {
		t.Fatal(in.Conditions)
	}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["center"]) != "[0,-6000,0]" {
		t.Fatal(string(fields["center"]))
	}
	var conditions map[string]float64
	if err = json.Unmarshal(fields["conditions"], &conditions); err != nil {
		t.Fatal(err)
	}
	if conditions["speed_limit"] != 20 || conditions["lane_width"] != 3.75 {
		t.Fatal(conditions)
	}
	for _, bad := range []string{`{"center":[0,1]}`, `{"center":[1,2,3,4]}`, `{"center":[1,null,3]}`, `{"conditions":{"speed_limit":20,"speed_limit_kmh":72}}`} {
		if err = protocol.DecodeBytes([]byte(bad), &in); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}
