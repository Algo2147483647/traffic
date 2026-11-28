package algorithms

import (
	"context"
	"encoding/json"
	"time"
	"traffic/api/algorithms/executor"
	protocol "traffic/api/protocol"
	"traffic/api/protocol/external"
	core "traffic/core/algorithms"
)

func RegisterProcess(m Manifest) error {
	if err := external.ValidateManifest(m, false); err != nil {
		return err
	}
	command := append([]string(nil), m.Command...)
	return core.RegisterNative(core.Manifest{ID: m.ID, Name: m.Name, Capability: m.Capability, AlgorithmVersion: m.AlgorithmVersion, ContractVersion: m.ContractVersion, Timeout: m.Timeout}, func(ctx context.Context, in core.Request) (core.Response, error) {
		var out core.Response
		b, err := json.Marshal(in)
		if err != nil {
			return out, err
		}
		raw, err := executor.Run(ctx, executor.Process{Command: command, Directory: m.Directory, Timeout: time.Duration(m.Timeout) * time.Millisecond, OutputLimit: 4 << 20}, b)
		if err != nil {
			return out, err
		}
		var wire struct {
			core.Response
			Payload json.RawMessage `json:"payload"`
		}
		err = protocol.DecodeBytes(raw, &wire)
		out = wire.Response
		out.Payload = protocol.Result(wire.Payload)
		return out, err
	})
}
