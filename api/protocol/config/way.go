package config

type WaySettings struct {
	ID                            string
	LaneWidth, Demand, SpeedLimit float64
}

func NormalizeWay(input *WaySettings) error {
	if input.LaneWidth <= 0 {
		input.LaneWidth = 3.5
	}
	if input.Demand <= 0 {
		input.Demand = .65
	}
	if input.SpeedLimit <= 0 {
		input.SpeedLimit = 58 / 3.6
	}

	return nil
}
