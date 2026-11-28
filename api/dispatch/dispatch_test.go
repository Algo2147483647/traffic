package dispatch

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
	. "traffic/core/operations/taxi/dispatch"
)

func fixture() Input {
	return Input{Version: 1, Epoch: 2, Request: 3, Vehicles: []Vehicle{{ID: 1}, {ID: 2}}, Orders: []Order{{ID: 10}, {ID: 20}}, Candidates: []Candidate{{1, 10, 1, 10}, {2, 10, 2, 20}, {1, 20, 2, 20}, {2, 20, 100, 1000}}}
}
func TestWorkerHelper(t *testing.T) {
	if os.Getenv("DISPATCH_TEST_HELPER") == "" {
		return
	}
	if os.Getenv("DISPATCH_TEST_HELPER") == "sleep" {
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	var in Input
	_ = json.NewDecoder(os.Stdin).Decode(&in)
	_ = json.NewEncoder(os.Stdout).Encode(Empty(in))
	os.Exit(0)
}
func TestWorkerProtocolAndTimeout(t *testing.T) {
	exe, _ := os.Executable()
	t.Setenv("DISPATCH_TEST_HELPER", "echo")
	w := worker{Manifest{Command: []string{exe, "-test.run=^TestWorkerHelper$"}, Timeout: 2000}}
	if _, e := w.Decide(context.Background(), fixture()); e != nil {
		t.Fatal(e)
	}
	t.Setenv("DISPATCH_TEST_HELPER", "sleep")
	w.m.Timeout = 100
	start := time.Now()
	if _, e := w.Decide(context.Background(), fixture()); e == nil {
		t.Fatal("timeout not enforced")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("worker did not terminate")
	}
}
