package algorithms

import (
	"context"
	external "traffic/api/protocol/external"
	core "traffic/core/algorithms"
)

// RegisterNative applies the same acceptance boundary as executable workers.
func RegisterNative(m core.Manifest, capability core.Capability) error {
	return core.RegisterNative(m, func(ctx context.Context, in core.Request) (core.Response, error) {
		out, e := capability(ctx, in)
		if e != nil {
			return out, e
		}
		if e = external.ValidateResponse(in, out); e != nil {
			return out, e
		}
		return out, validatePayload(in, out)
	})
}
