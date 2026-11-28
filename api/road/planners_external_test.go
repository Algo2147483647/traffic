package road

import (
	"os/exec"
	"path/filepath"
	"testing"
	algorithmapi "traffic/api/algorithms"
)

func TestExternalScenarioPlanners(t *testing.T) {
	python, e := exec.LookPath("python")
	if e != nil {
		t.Fatal(e)
	}
	dir, _ := filepath.Abs("../../../experiments")
	for _, cap := range []string{"geometry", "phases"} {
		t.Run(cap, func(t *testing.T) {
			c, e := LoadConfig("../../testdata/signal-network/road.json")
			if e != nil {
				t.Fatal(e)
			}
			var nodeID string
			for key := range c.Intersections {
				nodeID = key
				break
			}
			x := c.Intersections[nodeID].Position.X
			id := t.Name()
			if e = algorithmapi.RegisterProcess(algorithmapi.Manifest{ID: id, Capability: cap, AlgorithmVersion: "1", ContractVersion: 1, Command: []string{python, filepath.Join(workerFolder(cap), cap+".py")}, Directory: dir, Timeout: 1500}); e != nil {
				t.Fatal(e)
			}
			if cap == "geometry" {
				c.GeometryAlgorithm = id
			} else {
				c.PhaseAlgorithm = id
			}
			g, e := BuildGraph(c)
			if e != nil {
				t.Fatal(e)
			}
			if cap == "geometry" && g.Intersections[nodeID].Position.X == x {
				t.Fatal("geometry not applied")
			}
			if c.Intersections[nodeID].Position.X != x {
				t.Fatal("input mutated")
			}
		})
	}
}

func workerFolder(cap string) string {
	switch cap {
	case "phases":
		return "signals"
	case "supply":
		return "taxi/supply"
	default:
		return cap
	}
}
