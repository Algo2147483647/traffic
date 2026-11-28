package algorithms

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	core "traffic/core/algorithms"
	"traffic/core/operations/demand"
	metro "traffic/core/operations/metro"
	routing "traffic/core/road_scheduling/routing"
)

func payload(value any, out any) error {
	if reader, ok := value.(core.ResultReader); ok {
		return reader.Read(out)
	}
	b, e := json.Marshal(value)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, out)
}
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func validatePayload(in core.Request, response core.Response) error {
	bad := func() error { return fmt.Errorf("invalid %s result payload", in.Capability) }
	switch in.Capability {
	case "route":
		var input struct {
			Tasks []struct {
				Entity  int             `json:"entity"`
				Options []routing.Route `json:"options"`
			} `json:"tasks"`
		}
		var out struct {
			Routes []struct {
				Entity int            `json:"entity"`
				Steps  []routing.Step `json:"steps"`
			} `json:"routes"`
		}
		if e := payload(in.Payload, &input); e != nil {
			return e
		}
		if e := payload(response.Payload, &out); e != nil {
			return e
		}
		tasks := map[int][]routing.Route{}
		for _, t := range input.Tasks {
			tasks[t.Entity] = t.Options
		}
		if len(out.Routes) != len(tasks) {
			return bad()
		}
		for _, r := range out.Routes {
			options, ok := tasks[r.Entity]
			if !ok {
				return bad()
			}
			match := false
			for _, o := range options {
				match = match || reflect.DeepEqual(o.Steps, r.Steps)
			}
			if !match {
				return bad()
			}
			delete(tasks, r.Entity)
		}
	case "signal":
		type phase struct {
			Index int     `json:"index"`
			Min   float64 `json:"min_green_s"`
			Max   float64 `json:"max_green_s"`
		}
		var input struct {
			Tasks []struct {
				ID     string  `json:"intersection"`
				Phases []phase `json:"phases"`
			} `json:"tasks"`
		}
		var out struct {
			Signals []struct {
				ID    string  `json:"intersection"`
				Phase int     `json:"phase"`
				Green float64 `json:"green_s"`
			} `json:"signals"`
		}
		if e := payload(in.Payload, &input); e != nil {
			return e
		}
		if e := payload(response.Payload, &out); e != nil {
			return e
		}
		tasks := map[string][]phase{}
		for _, t := range input.Tasks {
			tasks[t.ID] = t.Phases
		}
		if len(out.Signals) != len(tasks) {
			return bad()
		}
		for _, r := range out.Signals {
			phases, ok := tasks[r.ID]
			if !ok || r.Phase < 0 || r.Phase >= len(phases) || !finite(r.Green) {
				return bad()
			}
			p := phases[r.Phase]
			if r.Green < p.Min || r.Green > p.Max {
				return bad()
			}
			delete(tasks, r.ID)
		}
	case "demand":
		var input struct {
			Time  float64           `json:"time"`
			Tasks []demand.Journey  `json:"tasks"`
			Stops []json.RawMessage `json:"stops"`
			Pairs [][2]int          `json:"metro_pairs"`
		}
		var out struct {
			Journeys []demand.Journey `json:"journeys"`
		}
		if e := payload(in.Payload, &input); e != nil {
			return e
		}
		if e := payload(response.Payload, &out); e != nil {
			return e
		}
		tasks := map[int]demand.Journey{}
		for _, t := range input.Tasks {
			tasks[t.ID] = t
		}
		if len(out.Journeys) != len(tasks) {
			return bad()
		}
		for _, r := range out.Journeys {
			src, ok := tasks[r.ID]
			if !ok || !finite(r.DepartAt) || r.DepartAt < src.DepartAt || r.DepartAt > input.Time+5 || r.Mode != src.Mode || r.State != "queued" || r.Entity != 0 || r.Origin == r.Destination {
				return bad()
			}
			valid := r.Origin >= 0 && r.Destination >= 0 && r.Origin < len(input.Stops) && r.Destination < len(input.Stops)
			if r.Mode == "metro" {
				valid = false
				for _, p := range input.Pairs {
					valid = valid || p == [2]int{r.Origin, r.Destination}
				}
			}
			if !valid {
				return bad()
			}
			delete(tasks, r.ID)
		}
	case "motion":
		type task struct {
			Entity   int     `json:"entity"`
			Speed    float64 `json:"speed_mps"`
			Lane     int     `json:"lane"`
			Priority float64 `json:"merge_priority,omitempty"`
		}
		var input struct {
			Tasks    []task `json:"tasks"`
			Vehicles []struct {
				Entity int    `json:"entity"`
				Way    string `json:"way"`
			} `json:"vehicles"`
			Ways []struct {
				ID    string `json:"id"`
				Lanes int    `json:"lanes"`
			} `json:"ways"`
		}
		var out struct {
			Motions []task `json:"motions"`
		}
		if e := payload(in.Payload, &input); e != nil {
			return e
		}
		if e := payload(response.Payload, &out); e != nil {
			return e
		}
		tasks := map[int]task{}
		for _, t := range input.Tasks {
			tasks[t.Entity] = t
		}
		ways := map[string]int{}
		for _, w := range input.Ways {
			ways[w.ID] = w.Lanes
		}
		lanes := map[int]int{}
		for _, v := range input.Vehicles {
			lanes[v.Entity] = ways[v.Way]
		}
		for _, r := range out.Motions {
			t, ok := tasks[r.Entity]
			if !ok || !finite(r.Speed) || r.Speed < 0 || r.Speed > t.Speed || !finite(r.Priority) || math.Abs(r.Priority) > 1 || r.Lane < 0 || r.Lane >= lanes[r.Entity] || math.Abs(float64(r.Lane-t.Lane)) > 1 {
				return bad()
			}
			delete(tasks, r.Entity)
		}
	case "supply":
		var input struct {
			Vehicles []int `json:"vehicles"`
			Stops    []struct {
				ID string `json:"id"`
			} `json:"stops"`
		}
		var out struct {
			Targets []struct {
				Vehicle int    `json:"vehicle"`
				Stop    string `json:"stop"`
			} `json:"targets"`
		}
		if e := payload(in.Payload, &input); e != nil {
			return e
		}
		if e := payload(response.Payload, &out); e != nil {
			return e
		}
		cars := map[int]bool{}
		stops := map[string]bool{}
		for _, id := range input.Vehicles {
			cars[id] = true
		}
		for _, s := range input.Stops {
			stops[s.ID] = true
		}
		for _, r := range out.Targets {
			if !cars[r.Vehicle] || !stops[r.Stop] {
				return bad()
			}
			delete(cars, r.Vehicle)
		}
	case "metro":
		var input metro.View
		var out struct {
			Trains []metro.Control `json:"trains"`
		}
		if e := payload(in.Payload, &input); e != nil {
			return e
		}
		if e := payload(response.Payload, &out); e != nil {
			return e
		}
		trains := map[int]bool{}
		for _, t := range input.Trains {
			trains[t.ID] = true
		}
		for _, r := range out.Trains {
			if !trains[r.Train] || !finite(r.Speed) || r.Speed < 0 || r.Speed > input.Config.MaxSpeed/3.6 || !finite(r.DepartAfter) || r.DepartAfter < input.Time || r.DepartAfter > input.Time+5 {
				return bad()
			}
			delete(trains, r.Train)
		}
	}
	return nil
}
