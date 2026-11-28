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
	radioapi "traffic/api/communications"
	metroapi "traffic/api/metro"
	defaults "traffic/api/protocol/config"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	sim "traffic/core/simulation"
	native "traffic/experiments/road"
)

type facilityEntry struct {
	facilities      sim.Facilities
	roadFingerprint [32]byte
	fingerprint     [32]byte
	config          road.CityConfig
	graph           *road.Graph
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
	_, e = read(path)
	if e != nil {
		return nil, e
	}
	var refs struct {
		Metro          string `json:"metro"`
		Communications string `json:"communications"`
	}
	manifest, manifestErr := read(filepath.Join(filepath.Dir(path), "preset.json"))
	if manifestErr != nil && !os.IsNotExist(manifestErr) {
		return nil, manifestErr
	}
	if len(manifest) == 0 {
		manifest = []byte("{}")
	}
	if e = json.Unmarshal(manifest, &refs); e != nil {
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
	if _, err := read(filepath.Join(filepath.Dir(path), "simulation.json")); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	keys := []string{}
	for k := range sources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	hash := sha256.New()
	roadHash := sha256.New()
	roadHash.Write([]byte(native.DesignVersion))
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
		if k == path || filepath.Base(k) == "generation.json" || filepath.Base(k) == "simulation.json" {
			fmt.Fprintf(roadHash, "%s:", k)
			roadHash.Write(canonical)
		}
	}
	var fingerprint [32]byte
	copy(fingerprint[:], hash.Sum(nil))
	if exists && fingerprint == old.fingerprint {
		return old.graph, nil
	}
	var roadFingerprint [32]byte
	copy(roadFingerprint[:], roadHash.Sum(nil))
	generated, graph := old.config, old.graph
	if !exists || roadFingerprint != old.roadFingerprint {
		city, e := roadapi.LoadConfigWithReader(path, read)
		if e != nil {
			return nil, e
		}
		generated, e = generateRoadDesign(context.Background(), generation, city, native.NewDesignWith(cachedInterchanges()))
		if e != nil {
			return nil, e
		}
		graph, e = roadapi.BuildGraph(generated)
		if e != nil {
			return nil, e
		}
	}
	facilities := sim.Facilities{MetroDefaults: defaults.DefaultMetroConfig()}
	if refs.Metro != "" {
		data, _ := read(filepath.Join(filepath.Dir(path), refs.Metro))
		facilities.Metro, e = metroapi.DecodeLayout(data)
		if e != nil {
			return nil, e
		}
	}
	if refs.Communications != "" {
		data, _ := read(filepath.Join(filepath.Dir(path), refs.Communications))
		facilities.Communications, e = radioapi.DecodeLayout(data)
		if e != nil {
			return nil, e
		}
	}
	// Publish only after every dependency, generator and whole graph validates.
	l.entries[path] = facilityEntry{roadFingerprint: roadFingerprint, facilities: facilities, fingerprint: fingerprint, config: generated, graph: graph}
	return graph, nil
}

func (l *FacilityLoader) Facilities() map[*road.Graph]sim.Facilities {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[*road.Graph]sim.Facilities{}
	for _, e := range l.entries {
		out[e.graph] = e.facilities
	}
	return out
}
