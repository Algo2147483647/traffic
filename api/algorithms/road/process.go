package road

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"traffic/api/algorithms/executor"
	protocol "traffic/api/protocol"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	"traffic/core/infrastructure/road/network"
)

// NewProcess adapts a JSON stdin/stdout worker to the identical network contract.
func NewProcess(command []string, directory string, timeout time.Duration) (network.Generator, error) {
	if len(command) == 0 || timeout <= 0 || timeout > time.Minute {
		return nil, fmt.Errorf("invalid network process capability")
	}
	copied := append([]string(nil), command...)
	return func(ctx context.Context, in network.Request) (road.CityConfig, error) {
		body, err := json.Marshal(struct {
			City roadapi.CityDocument `json:"city"`
			Plan network.Plan         `json:"plan"`
		}{roadapi.CityDocument(in.City), in.Plan})
		if err != nil {
			return road.CityConfig{}, err
		}
		data, err := executor.Run(ctx, executor.Process{Command: copied, Directory: directory, Timeout: timeout, OutputLimit: 32 << 20}, body)
		if err != nil {
			return road.CityConfig{}, err
		}
		var document roadapi.CityDocument
		if err = protocol.DecodeBytes(data, &document); err != nil {
			return road.CityConfig(document), err
		}
		out := road.CityConfig(document)
		out.Metro = in.City.Metro
		out.Communications = in.City.Communications
		return out, nil
	}, nil
}
