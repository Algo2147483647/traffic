package model

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestDerivedConcurrentReuseAndRetry(t *testing.T) {
	g := &Graph{}
	var builds atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := Derived(context.Background(), g, "test", func(context.Context) (int, error) { builds.Add(1); return 7, nil })
			if e != nil || v != 7 {
				t.Error(v, e)
			}
		}()
	}
	wg.Wait()
	if builds.Load() != 1 {
		t.Fatal("duplicate build")
	}
	if _, e := Derived(context.Background(), g, "retry", func(context.Context) (int, error) { return 0, errors.New("failed") }); e == nil {
		t.Fatal("error hidden")
	}
	v, e := Derived(context.Background(), g, "retry", func(context.Context) (int, error) { return 9, nil })
	if e != nil || v != 9 {
		t.Fatal("failed cache poisoned retry")
	}
	other := &Graph{}
	v, e = Derived(context.Background(), other, "test", func(context.Context) (int, error) { return 10, nil })
	if e != nil || v != 10 {
		t.Fatal("revision cache leaked")
	}
}
