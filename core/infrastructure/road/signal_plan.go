package model

import (
	"traffic/core/infrastructure/road/signals"
	"traffic/core/utils/maths"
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
			out = append(out, &signals.Way{ID: w.ID, From: w.From, To: w.To, Lanes: w.Lanes, Length: w.Length, StartTrim: w.StartTrim, EndTrim: w.EndTrim, Demand: w.Demand, LaneWidth: w.LaneWidth, Sample: w.Sample, LaneOpen: w.LaneOpen,
				PathTo: func(id string, fromLane, toLane int, radius float64) []maths.Vec3 {
					a, b := *w, *ways[id]
					p := ConnectorPath3D(&a, &b, float64(fromLane), float64(toLane), b.StartTrim)
					out := make([]maths.Vec3, 33)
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
