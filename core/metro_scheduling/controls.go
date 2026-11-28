package metroscheduling

import (
	"fmt"
)

// Control proposes a short-lived speed ceiling and earliest departure time.
// Movement authority, interlocking, braking, dwell and capacity stay host-owned.
func (r *Runtime) ApplyControls(controls []Control) error {
	owners := map[int]*Runtime{}
	trains := map[int]*train{}
	if len(r.lines) > 0 {
		for _, line := range r.lines {
			for _, t := range line.trains {
				id := line.lineID*100 + t.ID
				owners[id] = line
				trains[id] = t
			}
		}
	} else {
		for _, t := range r.trains {
			owners[t.ID] = r
			trains[t.ID] = t
		}
	}
	for _, v := range controls {
		owner := owners[v.Train]
		if owner == nil || v.DepartAfter < r.time {
			return fmt.Errorf("train control state changed")
		}
	}
	for _, v := range controls {
		t := trains[v.Train]
		t.control = v
		t.controlUntil = owners[v.Train].time + 5
	}
	return nil
}

func (r *Runtime) ClearControls() {
	if r == nil {
		return
	}
	for _, line := range r.lines {
		line.ClearControls()
	}
	for _, t := range r.trains {
		t.controlUntil = 0
	}
}
