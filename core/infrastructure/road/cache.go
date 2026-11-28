package model

import (
	"context"
	"sync/atomic"
)

var nextTopology atomic.Uint64

// TopologyVersion identifies this immutable compiled revision for its lifetime.
func (g *Graph) TopologyVersion() uint64 { return g.version }

type derivedKey[T any] struct{ name string }
type derivedValue[T any] struct {
	ready chan struct{}
	value T
	err   error
}

// Derived shares one static computation per graph revision. Failed/cancelled
// computations are evicted; waiters can cancel without poisoning the cache.
// Results are immutable. Request-specific overlays must never mutate them.
func Derived[T any](ctx context.Context, g *Graph, name string, build func(context.Context) (T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	key := derivedKey[T]{name}
	fresh := &derivedValue[T]{ready: make(chan struct{})}
	actual, loaded := g.derived.LoadOrStore(key, fresh)
	entry := actual.(*derivedValue[T])
	if !loaded {
		entry.value, entry.err = build(ctx)
		if entry.err != nil {
			g.derived.Delete(key)
		}
		close(entry.ready)
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-entry.ready:
		return entry.value, entry.err
	}
}
