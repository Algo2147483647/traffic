package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	gateway "traffic/api/algorithms/interchange"
	contract "traffic/core/infrastructure/road/interchange"
	native "traffic/experiments/interchange"
)

// cachedInterchanges stores derived outputs, never user design conditions.
// Every cache hit is checked against the current pavement assessment boundary.
func cachedInterchanges() contract.Generator {
	generate := gateway.Guard(native.New())
	root, err := os.UserCacheDir()
	if err != nil {
		return generate
	}
	root = filepath.Join(root, "Meridian Traffic", "interchange-layouts", native.GeometryVersion)
	return func(ctx context.Context, in contract.Input) (contract.Result, error) {
		if err := ctx.Err(); err != nil {
			return contract.Result{}, err
		}
		key, e := json.Marshal(in)
		if e != nil {
			return contract.Result{}, e
		}
		hash := sha256.Sum256(key)
		path := filepath.Join(root, hex.EncodeToString(hash[:])+".json")
		if data, e := os.ReadFile(path); e == nil {
			var cached contract.Result
			if json.Unmarshal(data, &cached) == nil && cached.GeometryVersion == native.GeometryVersion && cached.Interchange.ID == in.ID && cached.Layout != nil && in.Assess != nil {
				if e = in.Assess(cached); e == nil {
					return gateway.Guard(func(context.Context, contract.Input) (contract.Result, error) { return cached, nil })(ctx, in)
				}
			}
		}
		out, e := generate(ctx, in)
		if e != nil {
			return out, e
		}
		if data, e := json.Marshal(out); e == nil && os.MkdirAll(root, 0700) == nil {
			if f, e := os.CreateTemp(root, ".layout-*.json"); e == nil {
				name := f.Name()
				_, writeErr := f.Write(data)
				closeErr := f.Close()
				if writeErr == nil && closeErr == nil {
					_ = os.Rename(name, path)
				}
				_ = os.Remove(name)
			}
		}
		return out, nil
	}
}
