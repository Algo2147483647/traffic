package compile

import . "traffic/core/infrastructure/road"

import (
	"encoding/json"
	"fmt"
	"os"
)

func LoadConfig(path string) (CityConfig, error) { return LoadConfigWithReader(path, os.ReadFile) }

// LoadConfigWithReader decodes one consistent source snapshot supplied by the owner.
func LoadConfigWithReader(path string, readFile func(string) ([]byte, error)) (CityConfig, error) {
	data, err := readFile(path)
	if err != nil {
		return CityConfig{}, fmt.Errorf("read city config: %w", err)
	}
	var doc CityConfig
	if err := json.Unmarshal(data, &doc); err != nil {
		return CityConfig{}, fmt.Errorf("decode city config: %w", err)
	}
	cfg := CityConfig(doc)
	return cfg, nil
}
