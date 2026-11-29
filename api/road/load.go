package road

import (
	protocol "traffic/api/protocol"

	"fmt"
	"os"
	"path/filepath"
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
	doc, err := decodeScene(data)
	if err != nil {
		return CityConfig{}, fmt.Errorf("decode city config: %w", err)
	}
	simulationPath := filepath.Join(filepath.Dir(path), "simulation.json")
	data, err = readFile(simulationPath)
	if err == nil {
		if err := protocol.DecodeBytes(data, &doc.Simulation); err != nil {
			return CityConfig{}, fmt.Errorf("decode %s: %w", simulationPath, err)
		}
	} else if !os.IsNotExist(err) {
		return CityConfig{}, err
	}
	return CityConfig(doc), nil
}
