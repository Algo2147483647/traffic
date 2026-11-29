package road

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	protocol "traffic/api/protocol"

	model "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/geometry"
	"traffic/core/infrastructure/road/junction"
	"traffic/core/utils/maths"
)

// Scene input uses XYZ triples. Runtime views retain their own representation.
type sceneVector []*float64

func (v sceneVector) vector() (maths.Vec3, error) {
	if len(v) != 3 || v[0] == nil || v[1] == nil || v[2] == nil {
		return maths.Vec3{}, fmt.Errorf("expected three coordinates")
	}
	return maths.Vec3{X: *v[0], Y: *v[1], Z: *v[2]}, nil
}

type scenePort struct {
	Way                     string
	Position, Direction, Up sceneVector
	Reach                   float64 `json:"approach_reach"`
	Lanes                   int
	Width                   float64 `json:"lane_width"`
}
type sceneFacility struct {
	Name, Type string
	Speed      float64 `json:"speed_limit"`
	Ports      []scenePort
	Params     map[string]json.RawMessage `json:"geometry_params"`
}
type sceneWay struct {
	model.WayAttributes
	Demand float64 `json:"demand_weight,omitempty"`
	Access *bool   `json:"trip_access,omitempty"`
	Curves []struct {
		Weights  []float64
		Type     string
		Controls []sceneVector
	} `json:"curvilinear_geometry"`
}
type sceneFile struct {
	model.CityInfo
	Settings      model.RoadSettings
	Intersections map[string]struct {
		Name, Interchanges string
		Position           sceneVector
	}
	Interchanges map[string]sceneFacility
	Ways         map[string]sceneWay
}

func decodeScene(data []byte) (CityConfig, error) {
	var file sceneFile
	if err := protocol.DecodeBytes(data, &file); err != nil {
		return CityConfig{}, err
	}
	c := CityConfig{CityInfo: file.CityInfo, RoadSettings: file.Settings,
		Intersections: make(junction.IntersectionConfigs), Interchanges: make(map[string]model.InterchangeConfig)}
	for id, n := range file.Intersections {
		pos, err := n.Position.vector()
		if err != nil {
			return c, fmt.Errorf("intersection %s: %w", id, err)
		}
		c.Intersections[id] = &junction.IntersectionConfig{Name: n.Name, Position: pos, Interchange: n.Interchanges}
	}
	for id, f := range file.Interchanges {
		for _, key := range []string{"right_turn_mainline_station", "right_turn_branch_station"} {
			if old, ok := f.Params[key+"_m"]; ok {
				if _, duplicate := f.Params[key]; duplicate {
					return c, fmt.Errorf("%s: conflicting %s values", id, key)
				}
				f.Params[key] = old
				delete(f.Params, key+"_m")
			}
		}
		group := model.InterchangeConfig{Name: f.Name, Type: f.Type, SpeedLimit: f.Speed, GeometryParams: f.Params}
		for _, spec := range f.Ports {
			p, err := spec.Position.vector()
			if err != nil {
				return c, fmt.Errorf("%s/%s position: %w", id, spec.Way, err)
			}
			dir, err := spec.Direction.vector()
			if err != nil {
				return c, fmt.Errorf("%s/%s direction: %w", id, spec.Way, err)
			}
			up, err := spec.Up.vector()
			if err != nil {
				return c, fmt.Errorf("%s/%s up: %w", id, spec.Way, err)
			}
			group.Ports = append(group.Ports, model.PortConfig{Way: spec.Way, Position: p, Direction: dir, Up: up, ApproachReach: spec.Reach, Lanes: spec.Lanes, LaneWidth: spec.Width})
		}
		c.Interchanges[id] = group
	}
	for _, id := range slices.Sorted(maps.Keys(file.Ways)) {
		spec := file.Ways[id]
		if spec.Lanes < 1 || spec.LaneWidth <= 0 || spec.SpeedLimit <= 0 {
			return c, fmt.Errorf("way %s requires positive lanes, lane_width and speed_limit", id)
		}
		w := model.WayConfig{ID: id, WayAttributes: spec.WayAttributes, Demand: spec.Demand, TripAccess: spec.Access}
		for _, segment := range spec.Curves {
			if segment.Type != "line" && segment.Type != "bezier" && segment.Type != "arc" || segment.Type == "line" && len(segment.Controls) != 2 || len(segment.Controls) < 2 {
				return c, fmt.Errorf("way %s: invalid %s segment", id, segment.Type)
			}
			if segment.Type == "arc" && len(segment.Weights) != len(segment.Controls) {
				return c, fmt.Errorf("way %s: arc requires rational weights", id)
			}
			curve := geometry.Curve{Weights: segment.Weights}
			for _, control := range segment.Controls {
				v, err := control.vector()
				if err != nil {
					return c, fmt.Errorf("way %s: %w", id, err)
				}
				curve.Controls = append(curve.Controls, v)
			}
			if n := len(w.Alignment); n > 0 {
				previous := w.Alignment[n-1].Controls
				if previous[len(previous)-1].Sub(curve.Controls[0]).Length() > 1e-5 {
					return c, fmt.Errorf("way %s: discontinuous segment %d", id, n)
				}
			}
			w.Alignment = append(w.Alignment, curve)
		}
		c.Ways = append(c.Ways, w)
	}
	return c, nil
}
