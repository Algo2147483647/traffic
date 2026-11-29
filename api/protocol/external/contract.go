package external

import (
	"fmt"
	"traffic/core/algorithms/contract"
)

type Manifest struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Capability       string   `json:"capability"`
	AlgorithmVersion string   `json:"algorithm_version"`
	ContractVersion  int      `json:"contract_version"`
	Command          []string `json:"command"`
	Directory        string   `json:"working_directory"`
	Timeout          float64  `json:"wall_timeout_s" legacy:"wall_timeout_ms,1000"`
}
type Request = contract.Request
type Response = contract.Response

func ValidateResponse(in Request, r Response) error {
	if r.Version != in.Version || r.Algorithm != in.Algorithm || r.AlgorithmVersion != in.AlgorithmVersion || r.Capability != in.Capability || r.Stamp != in.Stamp || r.Tick != in.Tick || r.Request != in.Request {
		return fmt.Errorf("mismatched result envelope")
	}
	return nil
}

func ValidateManifest(m Manifest, native bool) error {
	if m.ID == "" || m.AlgorithmVersion == "" || m.ContractVersion != 1 || !validCapability(m.Capability) || (len(m.Command) == 0 && !native) || m.Timeout < .05 || m.Timeout > 10 {
		return fmt.Errorf("invalid algorithm manifest")
	}
	return nil
}
func validCapability(c string) bool {
	switch c {
	case "route", "signal", "demand", "supply", "motion", "metro", "geometry", "phases":
		return true
	}
	return false
}
