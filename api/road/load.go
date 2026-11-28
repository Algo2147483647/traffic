package road

import (
	"encoding/json"
	"fmt"
	"os"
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
	return CityConfig(doc), nil
}
