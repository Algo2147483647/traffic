package algorithms

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	core "traffic/core/algorithms"
)

func TestProcessHelper(t *testing.T) {
	if os.Getenv("TRAFFIC_API_HELPER") != "1" {
		return
	}
	var q map[string]any
	if e := json.NewDecoder(os.Stdin).Decode(&q); e != nil {
		os.Exit(2)
	}
	q["payload"] = map[string]any{"routes": []any{}}
	delete(q, "seed")
	delete(q, "parameters")
	json.NewEncoder(os.Stdout).Encode(q)
	os.Exit(0)
}
func TestProcessCapabilityBoundary(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	t.Setenv("TRAFFIC_API_HELPER", "1")
	m := Manifest{ID: "test.api.process", Capability: "route", AlgorithmVersion: "1", ContractVersion: 1, Timeout: 2000, Command: []string{exe, "-test.run=^TestProcessHelper$"}}
	if e = RegisterProcess(m); e != nil {
		t.Fatal(e)
	}
	r, e := core.Invoke(context.Background(), core.Request{Version: 1, Algorithm: m.ID, AlgorithmVersion: "1", Capability: "route", Request: 9, Payload: map[string]any{"tasks": []any{}}})
	if e != nil {
		t.Fatal(e)
	}
	var result struct {
		Routes []any `json:"routes"`
	}
	if e = core.Read(r.Payload, &result); e != nil || len(result.Routes) != 0 {
		t.Fatal(e, result)
	}
}
