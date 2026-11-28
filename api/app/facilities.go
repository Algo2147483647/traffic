package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	native "traffic/experiments/road"
)

type facilityEntry struct {
	fingerprint [32]byte
	config      road.CityConfig
	graph       *road.Graph
}

// FacilityLoader owns a session's immutable compiled presets. Load/Config do no
// repeated IO. Reload is the explicit parameter/file-change boundary; unchanged
// content retains the exact graph revision and all graph-owned derived caches.
type FacilityLoader struct {
	mu       sync.Mutex
	entries  map[string]facilityEntry
	readFile func(string) ([]byte, error)
}

func NewFacilityLoader() *FacilityLoader {
	return &FacilityLoader{entries: map[string]facilityEntry{}, readFile: os.ReadFile}
}
func facilityPath(path string) (string, error) {
	p, e := filepath.Abs(path)
	if e != nil {
		return "", e
	}
	return filepath.Clean(p), nil
}
func (l *FacilityLoader) Load(path string) (*road.Graph, error)   { return l.load(path, false) }
func (l *FacilityLoader) Reload(path string) (*road.Graph, error) { return l.load(path, true) }
func (l *FacilityLoader) Config(path string) (road.CityConfig, error) {
	path, e := facilityPath(path)
	if e != nil {
		return road.CityConfig{}, e
	}
	if _, e = l.Load(path); e != nil {
		return road.CityConfig{}, e
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.entries[path].config, nil
}
func (l *FacilityLoader) load(path string, refresh bool) (*road.Graph, error) {
	path, e := facilityPath(path)
	if e != nil {
		return nil, e
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	old, exists := l.entries[path]
	if exists && !refresh {
		return old.graph, nil
	}
	sources := map[string][]byte{}
	read := func(p string) ([]byte, error) {
		p = filepath.Clean(p)
		if b, ok := sources[p]; ok {
			return b, nil
		}
		b, e := l.readFile(p)
		if e == nil {
			sources[p] = b
		}
		return b, e
	}
	raw, e := read(path)
	if e != nil {
		return nil, e
	}
	var refs struct {
		Metro          string `json:"metro_file"`
		Communications string `json:"communications_file"`
	}
	if e = json.Unmarshal(raw, &refs); e != nil {
		return nil, e
	}
	for _, name := range []string{refs.Metro, refs.Communications} {
		if name == "" {
			continue
		}
		if filepath.IsAbs(name) || filepath.Base(name) != name || strings.Contains(name, "..") {
			return nil, fmt.Errorf("facility dependency must be local: %s", name)
		}
		if _, e = read(filepath.Join(filepath.Dir(path), name)); e != nil {
			return nil, e
		}
	}
	generation, e := read(filepath.Join(filepath.Dir(path), "generation.json"))
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	keys := []string{}
	for k := range sources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	hash := sha256.New()
	hash.Write([]byte(native.DesignVersion))
	for _, k := range keys {
		if !json.Valid(sources[k]) {
			return nil, fmt.Errorf("invalid JSON in %s", k)
		}
		decoder := json.NewDecoder(bytes.NewReader(sources[k]))
		decoder.UseNumber()
		var value any
		if e = decoder.Decode(&value); e != nil {
			return nil, e
		}
		canonical, e := json.Marshal(value)
		if e != nil {
			return nil, e
		}
		fmt.Fprintf(hash, "%s:%d:", k, len(canonical))
		hash.Write(canonical)
	}
	var fingerprint [32]byte
	copy(fingerprint[:], hash.Sum(nil))
	if exists && fingerprint == old.fingerprint {
		return old.graph, nil
	}
	city, e := roadapi.LoadConfigWithReader(path, read)
	if e != nil {
		return nil, e
	}
	generated, e := generateRoadDesign(context.Background(), generation, city, native.NewDesign())
	if e != nil {
		return nil, e
	}
	graph, e := roadapi.BuildGraph(generated)
	if e != nil {
		return nil, e
	}
	// Publish only after every dependency, generator and whole graph validates.
	l.entries[path] = facilityEntry{fingerprint: fingerprint, config: generated, graph: graph}
	return graph, nil
}
