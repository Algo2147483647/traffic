package dispatch

import (
	"testing"
	. "traffic/core/operations/taxi/dispatch"
)

func TestRejectBadProposals(t *testing.T) {
	in := Input{Version: 1, Epoch: 2, Request: 3, Candidates: []Candidate{{1, 10, 1, 10}, {1, 20, 2, 20}}}
	for _, p := range []Proposal{{Version: 1, Epoch: 2, Request: 4}, {Version: 1, Epoch: 2, Request: 3, Assignments: []Pair{{1, 10}, {1, 20}}}, {Version: 1, Epoch: 2, Request: 3, Assignments: []Pair{{99, 10}}}} {
		if Validate(in, p) == nil {
			t.Fatal("bad proposal accepted")
		}
	}
}
