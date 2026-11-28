package interchange

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"traffic/api/algorithms/executor"
	protocol "traffic/api/protocol"
	contract "traffic/core/infrastructure/road/interchange"
)

// NewProcess adapts Python or any JSON-speaking executable to the same Go
// closure contract. One invocation reads one Input and writes one Result.
func NewProcess(command []string, directory string, timeout time.Duration) (contract.Generator, error) {
	if len(command) == 0 || timeout <= 0 || timeout > 10*time.Second {
		return nil, fmt.Errorf("invalid process capability")
	}
	copied := append([]string(nil), command...)
	return Guard(func(ctx context.Context, in contract.Input) (contract.Result, error) {
		body, err := json.Marshal(in)
		if err != nil {
			return contract.Result{}, err
		}
		raw, err := executor.Run(ctx, executor.Process{Command: copied, Directory: directory, Timeout: timeout, OutputLimit: 4 << 20}, body)
		if err != nil {
			return contract.Result{}, err
		}
		var result contract.Result
		err = protocol.DecodeBytes(raw, &result)
		return result, err
	}), nil
}
