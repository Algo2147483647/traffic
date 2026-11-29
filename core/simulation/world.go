package simulation

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
	radio "traffic/core/communications_scheduling"
	"traffic/core/config"
	"traffic/core/foundation"
	radioinfra "traffic/core/infrastructure/communications"
	metroinfra "traffic/core/infrastructure/metro"
	model "traffic/core/infrastructure/road"
	rail "traffic/core/metro_scheduling"
	"traffic/core/operations/demand"
	road "traffic/core/road_scheduling"
)

// Simulation owns the shared physical clock and the lifetime of both executors.
// The embedded road API retains the existing wire/command contract.
type Facilities struct {
	Metro          *metroinfra.Layout
	Communications *radioinfra.Layout
	MetroDefaults  config.MetroConfig
}

type Simulation struct {
	facilities       map[*model.Graph]Facilities
	active           Facilities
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

func newWorld(g *model.Graph, adaptive bool, facilities map[*model.Graph]Facilities) *Simulation {
	w := &Simulation{facilities: facilities, executionChanged: make(chan struct{}), clock: &foundation.Clock{Rate: 1}, ledger: &demand.Context{}}
	w.Simulation = road.NewRuntime(g, adaptive, w.clock, w.resetMetro, w.advanceSubstep, w.ledger)
	return w
}
func (w *Simulation) resetMetro(g *model.Graph) road.MetroPort {
	w.active = w.facilities[g]
	w.radio = radio.New(w.active.Communications)
	c := w.active.MetroDefaults
	if w.metro != nil {
		c = w.metro.Snapshot().Config
	} else if w.active.Metro != nil {
		c = w.active.Metro.Defaults
	}
	if w.active.Metro != nil {
		w.metro = rail.NewNetwork(w.active.Metro, c)
	} else {
		w.metro = rail.New(nil, c)
	}
	return w.metro
}
func New(g *model.Graph) *Simulation          { return newWorld(g, true, nil) }
func NewFixedTime(g *model.Graph) *Simulation { return newWorld(g, false, nil) }
func NewWithPolicy(g *model.Graph, id string, p map[string]float64, facilities ...map[*model.Graph]Facilities) (*Simulation, error) {
	var owned map[*model.Graph]Facilities
	if len(facilities) > 0 {
		owned = facilities[0]
	}
	w := newWorld(g, true, owned)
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

var PolicyCatalog = road.PolicyCatalog

type CityView struct {
	road.CityView
	Communications *radioinfra.Layout `json:"communications,omitempty"`
}

func (w *Simulation) City() CityView {
	g, c := w.Simulation.Infrastructure()
	return CityView{CityView: c, Communications: w.facilities[g].Communications}
}
func (w *Simulation) TrafficInfrastructure() map[string]any {
	g, c := w.Simulation.Infrastructure()
	return map[string]any{"road": c, "metro": w.facilities[g].Metro}
}
func (w *Simulation) PlanningInputs() (*model.Graph, *metroinfra.Layout) {
	g := w.PlanningGraph()
	return g, w.facilities[g].Metro
}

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
	dt := time.Duration(w.City().Simulation.TickInterval * float64(time.Second))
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
