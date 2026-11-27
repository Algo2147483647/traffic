package algorithms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
	"traffic/internal/algorithms/executor"
	"traffic/internal/foundation"
)

type Manifest struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Capability       string   `json:"capability"`
	AlgorithmVersion string   `json:"algorithm_version"`
	ContractVersion  int      `json:"contract_version"`
	Command          []string `json:"command"`
	Directory        string   `json:"working_directory"`
	Timeout          int      `json:"wall_timeout_ms"`
}
type Request struct {
	Version          int                `json:"contract_version"`
	Algorithm        string             `json:"algorithm"`
	AlgorithmVersion string             `json:"algorithm_version"`
	Capability       string             `json:"capability"`
	Stamp            foundation.Stamp   `json:"stamp"`
	Request          uint64             `json:"request"`
	Tick             uint64             `json:"input_tick"`
	Seed             int64              `json:"seed"`
	Parameters       map[string]float64 `json:"parameters"`
	Payload          json.RawMessage    `json:"payload"`
}
type Response struct {
	Version          int              `json:"contract_version"`
	Algorithm        string           `json:"algorithm"`
	AlgorithmVersion string           `json:"algorithm_version"`
	Capability       string           `json:"capability"`
	Stamp            foundation.Stamp `json:"stamp"`
	Request          uint64           `json:"request"`
	Tick             uint64           `json:"input_tick"`
	Payload          json.RawMessage  `json:"payload"`
}

// Capability adapts a native Go closure to the same request/response contract
// used by executable workers. Native code must honor context cancellation.
type Capability func(context.Context, Request) (Response, error)

var registry = struct {
	sync.RWMutex
	items  map[string]Manifest
	native map[string]Capability
}{items: map[string]Manifest{}, native: map[string]Capability{}}

func Register(m Manifest) error { return register(m, nil) }
func RegisterNative(m Manifest, capability Capability) error {
	if capability == nil {
		return fmt.Errorf("missing native capability")
	}
	return register(m, capability)
}
func register(m Manifest, capability Capability) error {
	if m.ID == "" || m.AlgorithmVersion == "" || m.ContractVersion != 1 || !validCapability(m.Capability) || (len(m.Command) == 0 && capability == nil) || m.Timeout < 50 || m.Timeout > 10000 {
		return fmt.Errorf("invalid algorithm manifest")
	}
	registry.Lock()
	defer registry.Unlock()
	if _, ok := registry.items[m.ID]; ok {
		return fmt.Errorf("duplicate algorithm %s", m.ID)
	}
	m.Command = append([]string(nil), m.Command...)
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
func LoadDirectory(dir string) error {
	files := []string{}
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && path == dir {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if d.Name() == "dispatch" || d.Name() == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".json" {
			files = append(files, path)
		}
		return nil
	})
	if e != nil {
		return e
	}
	for _, f := range files {
		b, e := os.ReadFile(f)
		if e != nil {
			return e
		}
		var m Manifest
		if e = json.Unmarshal(b, &m); e != nil {
			return e
		}
		if m.Directory == "" {
			m.Directory = "."
		}
		if !filepath.IsAbs(m.Directory) {
			m.Directory = filepath.Join(filepath.Dir(f), m.Directory)
		}
		if e = Register(m); e != nil {
			return fmt.Errorf("%s: %w", f, e)
		}
	}
	return nil
}

func Decode(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var extra any
	if e := d.Decode(&extra); e != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	return nil
}
func Invoke(parent context.Context, in Request) (Response, error) {
	m, ok := Lookup(in.Algorithm)
	if !ok || m.Capability != in.Capability {
		return Response{}, fmt.Errorf("algorithm unavailable")
	}
	data, e := json.Marshal(in)
	if e != nil {
		return Response{}, e
	}
	registry.RLock()
	capability := registry.native[in.Algorithm]
	registry.RUnlock()
	var r Response
	if capability != nil {
		var detached Request
		if e = json.Unmarshal(data, &detached); e != nil {
			return r, e
		}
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
		output, err := executor.Run(parent, executor.Process{Command: m.Command, Directory: m.Directory, Timeout: time.Duration(m.Timeout) * time.Millisecond, OutputLimit: 4 << 20}, data)
		if err != nil {
			return r, err
		}
		if e = Decode(output, &r); e != nil {
			return r, e
		}
	}
	if r.Version != in.Version || r.Algorithm != in.Algorithm || r.AlgorithmVersion != in.AlgorithmVersion || r.Capability != in.Capability || r.Stamp != in.Stamp || r.Tick != in.Tick || r.Request != in.Request {
		return r, fmt.Errorf("mismatched result envelope")
	}
	return r, nil
}

func validCapability(c string) bool {
	switch c {
	case "route", "signal", "demand", "supply", "motion", "metro", "geometry", "phases":
		return true
	}
	return false
}
