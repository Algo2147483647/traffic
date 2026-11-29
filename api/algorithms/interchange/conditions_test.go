package interchange

import (
	"testing"
	protocol "traffic/api/protocol"
	contract "traffic/core/infrastructure/road/interchange"
)

func TestDesignRejectsGeometryControls(t *testing.T) {
	var in contract.Input
	if e := protocol.DecodeBytes([]byte(`{"id":"x","type":"stack","parameters":{"portal":850}}`), &in); e == nil {
		t.Fatal("geometric control protocol accepted")
	}
	in.Conditions = &contract.DesignConditions{ApproachReach: 900, CarriagewayOffset: 9, LaneWidth: 3.5, SpeedLimit: 60 / 3.6, MainlineLanes: 4}
	if e := NormalizeDesign(&in); e != nil {
		t.Fatal(e)
	}
	if in.Constraints.MaxGrade <= 0 || in.Constraints.MinRadius <= 0 {
		t.Fatal("missing boundary defaults")
	}
}
