package model

// PresetConfig is one JSON-backed city configuration discovered in a preset
// directory. ID is the JSON filename without its extension.
type PresetConfig struct {
	ID     string
	Path   string
	Config CityConfig
}
