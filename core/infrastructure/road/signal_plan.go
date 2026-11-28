package model

import (
	"traffic/core/infrastructure/road/signals"
)

// signalViews exposes only the topology, demand and geometry queries needed by
// the phase compiler. The signal package cannot mutate a road or build geometry.
func SignalViews(incoming, outgoing []*Way) ([]*signals.Way, []*signals.Way) {
	ways := map[string]*Way{}
	for _, w := range append(append([]*Way{}, incoming...), outgoing...) {
		ways[w.ID] = w
	}
	convert := func(list []*Way) []*signals.Way {
		out := make([]*signals.Way, 0, len(list))
		for _, w := range list {
			w := w
			out = append(out, &signals.Way{ID: w.ID, From: w.From, To: w.To, RoadClass: w.RoadClass, Lanes: w.Lanes, Length: w.Length, StartTrim: w.StartTrim, EndTrim: w.EndTrim, Demand: w.Demand, LaneWidth: w.LaneWidth, Sample: w.Sample, LaneOpen: w.LaneOpen,
				PathTo: func(id string, fromLane, toLane int, radius float64) []Vec3 {
					a, b := *w, *ways[id]
					p := ConnectorPath3D(&a, &b, float64(fromLane), float64(toLane), b.StartTrim)
					out := make([]Vec3, 33)
					for i := range out {
						out[i] = p.Sample(p.Length * float64(i) / 32).Position
					}
					return out
				}})
		}
		return out
	}
	return convert(incoming), convert(outgoing)
}
func planTrafficControl(n *Intersection, input TrafficControlConfig, incoming, outgoing []*Way, rules MovementRulesConfig, side string, radius float64) (TrafficControl, error) {
	in, out := SignalViews(incoming, outgoing)
	return signals.Plan(&signals.Intersection{ID: n.ID, Kind: n.Kind}, input, in, out, rules, side, radius)
}

func signalViews(in, out []*Way) ([]*signals.Way, []*signals.Way) { return SignalViews(in, out) }
