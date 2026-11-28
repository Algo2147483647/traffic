package algorithms

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"sync"
	"time"
	external "traffic/core/algorithms/contract"
	"traffic/core/utils/clone"
)

type Manifest = external.Manifest
type Request = external.Request
type Response = external.Response

// Capability adapts a native Go closure to the same request/response contract
// used by executable workers. Native code must honor context cancellation.
type Capability func(context.Context, Request) (Response, error)

var registry = struct {
	sync.RWMutex
	items  map[string]Manifest
	native map[string]Capability
}{items: map[string]Manifest{}, native: map[string]Capability{}}

func RegisterNative(m Manifest, capability Capability) error {
	if capability == nil {
		return fmt.Errorf("missing native capability")
	}
	return register(m, capability)
}
func register(m Manifest, capability Capability) error {
	if m.ID == "" || capability == nil || m.Timeout <= 0 {
		return fmt.Errorf("invalid capability registration")
	}

	registry.Lock()
	defer registry.Unlock()
	if _, ok := registry.items[m.ID]; ok {
		return fmt.Errorf("duplicate algorithm %s", m.ID)
	}
	registry.items[m.ID] = m
	if capability != nil {
		registry.native[m.ID] = capability
	}
	return nil
}
func Lookup(id string) (Manifest, bool) {
	registry.RLock()
	defer registry.RUnlock()
	m, ok := registry.items[id]
	return m, ok
}
func List() []Manifest {
	registry.RLock()
	defer registry.RUnlock()
	out := []Manifest{}
	for _, m := range registry.items {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ResultReader is supplied by the outer adapter; the runtime does not parse wire data.
type ResultReader interface{ Read(any) error }

func Read(value any, out any) error {
	if r, ok := value.(ResultReader); ok {
		return r.Read(out)
	}
	dst := reflect.ValueOf(out)
	src := reflect.ValueOf(value)
	if dst.Kind() != reflect.Pointer || !src.IsValid() || !src.Type().AssignableTo(dst.Elem().Type()) {
		return fmt.Errorf("incompatible capability result")
	}
	dst.Elem().Set(reflect.ValueOf(clone.Value(src.Interface())))
	return nil
}
func Invoke(parent context.Context, in Request) (Response, error) {
	m, ok := Lookup(in.Algorithm)
	if !ok || m.Capability != in.Capability {
		return Response{}, fmt.Errorf("algorithm unavailable")
	}
	var e error
	registry.RLock()
	capability := registry.native[in.Algorithm]
	registry.RUnlock()
	var r Response
	if capability != nil {
		detached := clone.Value(in)
		ctx, cancel := context.WithTimeout(parent, time.Duration(m.Timeout)*time.Millisecond)
		defer cancel()
		if e = ctx.Err(); e != nil {
			return r, e
		}
		r, e = capability(ctx, detached)
		if e != nil {
			return r, e
		}
		if e = ctx.Err(); e != nil {
			return r, e
		}
	} else {
		return r, fmt.Errorf("missing capability")
	}

	if e := external.ValidateResponse(in, r); e != nil {
		return r, e
	}

	return r, nil
}
