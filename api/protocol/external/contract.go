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
	Timeout          int      `json:"wall_timeout_ms"`
}
type Request = contract.Request
type Response = contract.Response

func ValidateResponse(q Request, r Response) error { return contract.ValidateResponse(q, r) }

func ValidateManifest(m Manifest, native bool) error {
	if m.ID == "" || m.AlgorithmVersion == "" || m.ContractVersion != 1 || !validCapability(m.Capability) || (len(m.Command) == 0 && !native) || m.Timeout < 50 || m.Timeout > 10000 {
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
