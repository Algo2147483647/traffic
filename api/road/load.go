package road

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"traffic/api/communications"
	"traffic/api/metro"
	domain "traffic/core/infrastructure/road"
)

type CityConfig = domain.CityConfig

func LoadConfig(path string) (CityConfig, error) { return LoadConfigWithReader(path, os.ReadFile) }

// LoadConfigWithReader decodes one consistent source snapshot supplied by the owner.
func LoadConfigWithReader(path string, readFile func(string) ([]byte, error)) (CityConfig, error) {
	data, err := readFile(path)
	if err != nil {
		return CityConfig{}, fmt.Errorf("read city config: %w", err)
	}
	var doc CityDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return CityConfig{}, fmt.Errorf("decode city config: %w", err)
	}
	cfg := CityConfig(doc)
	if cfg.MetroFile != "" {
		if filepath.IsAbs(cfg.MetroFile) || strings.Contains(cfg.MetroFile, "..") {
			return CityConfig{}, fmt.Errorf("metro file must be local to the example")
		}
		raw, e := readFile(filepath.Join(filepath.Dir(path), cfg.MetroFile))
		if e != nil {
			return CityConfig{}, e
		}
		cfg.Metro, err = metro.DecodeLayout(raw)
		if err != nil {
			return CityConfig{}, fmt.Errorf("metro layout: %w", err)
		}
	}
	if cfg.CommunicationsFile != "" {
		if filepath.Base(cfg.CommunicationsFile) != cfg.CommunicationsFile {
			return CityConfig{}, fmt.Errorf("communications file must be local to the example")
		}
		raw, e := readFile(filepath.Join(filepath.Dir(path), cfg.CommunicationsFile))
		if e != nil {
			return CityConfig{}, e
		}
		cfg.Communications, err = communications.DecodeLayout(raw)
		if err != nil {
			return CityConfig{}, fmt.Errorf("communications: %w", err)
		}
	}
	return cfg, nil
}
