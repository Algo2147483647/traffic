package interchange

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	processapi "traffic/api/algorithms/interchange"
	contract "traffic/core/infrastructure/road/interchange"
)

func TestCapabilityValidationAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := contract.Generate(ctx, New(), contract.Input{}); e == nil {
		t.Fatal("ignored cancellation")
	}
	if _, e := contract.Generate(context.Background(), New(), contract.Input{Type: "unknown"}); e == nil {
		t.Fatal("unknown type accepted")
	}
	if _, e := contract.Generate(context.Background(), New(), contract.Input{Type: "stack"}); e == nil {
		t.Fatal("missing parameters accepted")
	}
}
func TestPythonClosure(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	code := `import json,sys
x=json.load(sys.stdin)
print(json.dumps({"geometry_version":"python-spatial-1","nodes":[{"id":"a","interchange":x["id"]},{"id":"b","interchange":x["id"],"position":{"x":10,"y":0}}],"ways":[{"id":"ab","from":"a","to":"b","lanes":1,"lane_width":3.5,"reference_line":[{"controls":[{"x":0,"y":0,"z":0},{"x":10,"y":0,"z":0}]}]}],"interchange":{"id":x["id"],"type":x["type"],"routes":[{"way_ids":["ab"]}]}}))
`
	if err = os.WriteFile(filepath.Join(dir, "worker.py"), []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := []string{python, "worker.py"}
	generate, err := processapi.NewProcess(cmd, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cmd[0] = "invalid"
	if _, err = contract.Generate(context.Background(), generate, contract.Input{ID: "test", Type: "custom"}); err != nil {
		t.Fatal(err)
	}
	timeout, _ := processapi.NewProcess([]string{python, "-c", "import time; time.sleep(5)"}, dir, 50*time.Millisecond)
	if _, err = timeout(context.Background(), contract.Input{}); err == nil {
		t.Fatal("timeout ignored")
	}
	bad, _ := processapi.NewProcess([]string{python, "-c", "print('not-json')"}, dir, time.Second)
	if _, err = bad(context.Background(), contract.Input{}); err == nil || strings.TrimSpace(err.Error()) == "" {
		t.Fatal("invalid output accepted")
	}
}
