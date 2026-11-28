package config

import (
	"fmt"
	"strings"
)

type WaySettings struct {
	ID, RoadClass, Structure      string
	LaneWidth, Demand, SpeedLimit float64
}

func NormalizeWay(input *WaySettings) error {
	if input.LaneWidth <= 0 {
		input.LaneWidth = 3.5
	}
	input.RoadClass = strings.ToLower(strings.TrimSpace(input.RoadClass))
	if input.RoadClass == "" {
		input.RoadClass = "local"
	} else if input.RoadClass != "local" && input.RoadClass != "collector" && input.RoadClass != "ramp" && input.RoadClass != "arterial" {
		return fmt.Errorf("way %q has unsupported road_class %q", input.ID, input.RoadClass)
	}
	if input.Demand <= 0 {
		input.Demand = defaultDemand(input.RoadClass)
	}
	if input.SpeedLimit <= 0 {
		input.SpeedLimit = defaultSpeed(input.RoadClass)
	}

	if input.Structure == "" {
		input.Structure = "ground"
	} else if input.Structure != "ground" && input.Structure != "bridge" && input.Structure != "ramp" && input.Structure != "tunnel" {
		return fmt.Errorf("way %s has invalid structure", input.ID)
	}

	return nil
}
func defaultDemand(roadClass string) float64 {
	switch roadClass {
	case "arterial":
		return 1.8
	case "collector":
		return 1.2
	case "ramp":
		return 1
	default:
		return .65
	}
}

func defaultSpeed(roadClass string) float64 {
	switch roadClass {
	case "arterial":
		return 115 / 3.6
	case "collector":
		return 82 / 3.6
	case "ramp":
		return 92 / 3.6
	default:
		return 58 / 3.6
	}
}
