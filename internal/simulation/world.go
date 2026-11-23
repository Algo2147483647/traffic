package simulation

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
	radio "traffic/internal/communications_scheduling"
	"traffic/internal/foundation"
	model "traffic/internal/infrastructure/road"
	rail "traffic/internal/metro_scheduling"
	"traffic/internal/operations/demand"
	road "traffic/internal/road_scheduling"
)

// Simulation owns the shared physical clock and the lifetime of both executors.
// The embedded road API retains the existing wire/command contract.
type Simulation struct {
	executionMu      sync.Mutex
	executionChanged chan struct{}
	radioDisabled    atomic.Bool
	preview          atomic.Bool
	*road.Simulation
	clock  *foundation.Clock
	metro  *rail.Runtime
	ledger *demand.Context
	radio  *radio.Runtime
}

func newWorld(g *model.Graph, adaptive bool) *Simulation {
	w := &Simulation{executionChanged: make(chan struct{}), clock: &foundation.Clock{Rate: 1}, ledger: &demand.Context{}}
	w.Simulation = road.NewRuntime(g, adaptive, w.clock, w.resetMetro, w.advanceSubstep, w.ledger)
	return w
}
func (w *Simulation) resetMetro(g *model.Graph) road.MetroPort {
	w.radio = radio.New(g.Communications)
	c := rail.DefaultConfig()
	if w.metro != nil {
		c = w.metro.Snapshot().Config
	} else if g.Metro != nil {
		c = g.Metro.Defaults
	}
	if g.Metro != nil {
		w.metro = rail.NewNetwork(g.Metro, c)
	} else {
		w.metro = rail.New(nil, c)
	}
	return w.metro
}
func New(g *model.Graph) *Simulation          { return newWorld(g, true) }
func NewFixedTime(g *model.Graph) *Simulation { return newWorld(g, false) }
func NewWithPolicy(g *model.Graph, id string, p map[string]float64) (*Simulation, error) {
	w := New(g)
	if err := w.ConfigurePolicy(id, p); err != nil {
		w.Close()
		return nil, err
	}
	return w, nil
}

type Command = road.Command

type AlgorithmConfig = road.AlgorithmConfig
type TaxiConfig = road.TaxiConfig
type TaxiView = road.TaxiView

var DefaultTaxiConfig = road.DefaultTaxiConfig
var PolicyCatalog = road.PolicyCatalog

type CityView = road.CityView

func (w *Simulation) IsPreview() bool { return w.preview.Load() }
func (w *Simulation) executionSignal() <-chan struct{} {
	w.executionMu.Lock()
	defer w.executionMu.Unlock()
	return w.executionChanged
}
func (w *Simulation) wakeExecution() {
	w.executionMu.Lock()
	close(w.executionChanged)
	w.executionChanged = make(chan struct{})
	w.executionMu.Unlock()
}

// Preview blocks the driver itself: no periodic Tick/command/snapshot work.
func (w *Simulation) Run(ctx context.Context) {
	dt := time.Duration(w.City().Simulation.TickMS) * time.Millisecond
	timer := time.NewTicker(dt)
	defer timer.Stop()
	for {
		changed := w.executionSignal()
		var ticks <-chan time.Time
		if !w.IsPreview() {
			ticks = timer.C
		}
		select {
		case <-ctx.Done():
			return
		case <-changed:
			continue
		case <-ticks:
			if !w.IsPreview() {
				w.Tick(dt.Seconds())
			}
		}
	}
}
