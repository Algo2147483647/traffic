package simulation

import road "traffic/core/road_scheduling"

// World owns cross-mode order. Signals advance before road motion; rail completion
// is committed to the same demand ledger before publishing a boundary snapshot.
func (w *Simulation) advanceSubstep(dt float64, p road.TickPhases) {
	if w.preview.Load() {
		return
	}
	if !p.Prepare() {
		return
	}
	p.DemandAndSignals()
	w.clock.Time += dt
	p.MotionAndArrivals()
	w.metro.Advance(dt)
	for _, id := range w.metro.DrainCompletedJourneys() {
		p.CompleteJourney(id)
	}
	w.clock.Tick++
	p.Commit()
	if w.radio != nil && w.radioDisabled.Load() {
		w.radio.Skip(w.clock.Time)
	} else if w.radio != nil && w.radio.Due(w.clock.Time) {
		s := p.Observe()
		w.radio.Advance(s.Kernel, s.Time, mobility(s, w.active.Communications))
	}
}
