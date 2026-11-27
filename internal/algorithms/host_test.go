package algorithms

import (
	"context"
	"testing"
)

func TestNativeCapabilityUsesDetachedStandardContract(t *testing.T) {
	id := "test.native"
	m := Manifest{ID: id, Capability: "route", AlgorithmVersion: "1", ContractVersion: 1, Timeout: 100}
	if err := RegisterNative(m, func(ctx context.Context, in Request) (Response, error) {
		in.Parameters["x"] = 2
		return Response{Version: in.Version, Algorithm: in.Algorithm, AlgorithmVersion: in.AlgorithmVersion, Capability: in.Capability, Stamp: in.Stamp, Request: in.Request, Tick: in.Tick, Payload: in.Payload}, nil
	}); err != nil {
		t.Fatal(err)
	}
	in := Request{Version: 1, Algorithm: id, AlgorithmVersion: "1", Capability: "route", Parameters: map[string]float64{"x": 1}, Payload: []byte(`{}`)}
	if _, err := Invoke(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if in.Parameters["x"] != 1 {
		t.Fatal("native mutated request")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Invoke(ctx, in); err == nil {
		t.Fatal("ignored cancellation")
	}
}
func TestBusinessManifestDiscovery(t *testing.T) {
	if err := LoadDirectory("../../experiments"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"python.route", "python.signal", "python.phases", "python.geometry", "python.demand", "python.supply", "python.motion", "python.metro"} {
		if _, ok := Lookup(id); !ok {
			t.Fatalf("missing %s", id)
		}
	}
	if _, ok := Lookup("experimental.wait_balanced"); ok {
		t.Fatal("loaded dispatch with wrong protocol")
	}
}
