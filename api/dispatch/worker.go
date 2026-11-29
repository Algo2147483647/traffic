package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"traffic/api/algorithms/executor"
	protocol "traffic/api/protocol"
	. "traffic/core/operations/taxi/dispatch"
)

type Manifest struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Version   int      `json:"contract_version"`
	Command   []string `json:"command"`
	Directory string   `json:"working_directory"`
	Timeout   float64  `json:"wall_timeout_s" legacy:"wall_timeout_ms,1000"`
}
type worker struct{ m Manifest }

func LoadDirectory(dir string) error {
	files, e := filepath.Glob(filepath.Join(dir, "*.json"))
	if e != nil {
		return e
	}
	for _, file := range files {
		data, e := os.ReadFile(file)
		if e != nil {
			return e
		}
		var m Manifest
		if e = protocol.DecodeBytes(data, &m); e != nil {
			return e
		}
		if m.Version != Version || len(m.Command) == 0 || m.Timeout < .05 || m.Timeout > 10 {
			return fmt.Errorf("invalid worker manifest %s", file)
		}
		if m.Directory == "" {
			m.Directory = "."
		}
		if !filepath.IsAbs(m.Directory) {
			m.Directory = filepath.Join(filepath.Dir(file), m.Directory)
		}
		if m.Name == "" {
			m.Name = m.ID
		}
		if e = Register(Metadata{ID: m.ID, Name: m.Name, Kind: "process"}, func() Policy { return &worker{m} }); e != nil {
			return e
		}
	}
	return nil
}

func (w *worker) Decide(parent context.Context, in Input) (Proposal, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return Proposal{}, err
	}
	output, err := executor.Run(parent, executor.Process{Command: w.m.Command, Directory: w.m.Directory, Timeout: time.Duration(w.m.Timeout * float64(time.Second)), OutputLimit: 1 << 20}, body)
	if err != nil {
		return Proposal{}, err
	}
	var p Proposal
	if err = protocol.DecodeBytes(output, &p); err != nil {
		return p, err
	}
	return p, Validate(in, p)
}
