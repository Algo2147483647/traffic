package contract

import (
	"fmt"
	"traffic/core/foundation"
)

type Manifest struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Capability       string `json:"capability"`
	AlgorithmVersion string `json:"algorithm_version"`
	ContractVersion  int    `json:"contract_version"`
	Timeout          int    `json:"wall_timeout_ms"`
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

func ValidateResponse(in Request, r Response) error {
	if r.Version != in.Version || r.Algorithm != in.Algorithm || r.AlgorithmVersion != in.AlgorithmVersion || r.Capability != in.Capability || r.Stamp != in.Stamp || r.Tick != in.Tick || r.Request != in.Request {
		return fmt.Errorf("mismatched result envelope")
	}
	return nil
}
