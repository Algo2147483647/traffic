package contract

import (
	"traffic/core/foundation"
)

type Manifest struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Capability       string  `json:"capability"`
	AlgorithmVersion string  `json:"algorithm_version"`
	ContractVersion  int     `json:"contract_version"`
	Timeout          float64 `json:"wall_timeout_s" legacy:"wall_timeout_ms,1000"`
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
	Payload          any                `json:"payload"`
}
type Response struct {
	Version          int              `json:"contract_version"`
	Algorithm        string           `json:"algorithm"`
	AlgorithmVersion string           `json:"algorithm_version"`
	Capability       string           `json:"capability"`
	Stamp            foundation.Stamp `json:"stamp"`
	Request          uint64           `json:"request"`
	Tick             uint64           `json:"input_tick"`
	Payload          any              `json:"payload"`
}
