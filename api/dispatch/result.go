package dispatch

import (
	"fmt"
	. "traffic/core/operations/taxi/dispatch"
)

func Validate(in Input, p Proposal) error {
	if p.Version != Version || p.Epoch != in.Epoch || p.Request != in.Request {
		return fmt.Errorf("stale or incompatible proposal")
	}
	allowed := map[Pair]bool{}
	for _, c := range in.Candidates {
		allowed[Pair{c.VehicleID, c.OrderID}] = true
	}
	vs, os := map[int]bool{}, map[int]bool{}
	for _, a := range p.Assignments {
		if !allowed[a] || vs[a.VehicleID] || os[a.OrderID] {
			return fmt.Errorf("duplicate or forbidden assignment")
		}
		vs[a.VehicleID] = true
		os[a.OrderID] = true
	}
	return nil
}
