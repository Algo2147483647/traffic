package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func DefaultCityPath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "defaults", "startup.json"))
	if err != nil {
		return "", err
	}
	var cfg struct {
		City string `json:"city"`
	}
	if err = json.Unmarshal(data, &cfg); err != nil {
		return "", err
	}
	if cfg.City == "" || filepath.IsAbs(cfg.City) {
		return "", fmt.Errorf("default city must be relative to preset directory")
	}
	cleaned := filepath.Clean(cfg.City)
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("default city escapes preset directory")
	}
	return filepath.Join(root, cleaned), nil
}
