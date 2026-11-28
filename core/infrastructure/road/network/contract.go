// Package network defines the language-neutral road design composition contract.
// It does not select concrete algorithms or import experiments/application code.
package network

import (
	"context"
	"fmt"
	road "traffic/core/infrastructure/road"
	"traffic/core/utils/clone"
	"traffic/core/utils/maths"
)

const Schema = "road-design/v1"

type Plan struct {
	Schema string `json:"schema"`

	Steps []Step `json:"steps"`
}
type Step struct {
	ID         string `json:"id"`
	Capability string `json:"capability"`
	Input      any    `json:"input"`
}
type Request struct {
	City road.CityConfig `json:"city"`
	Plan Plan            `json:"plan"`
}
type Generator func(context.Context, Request) (road.CityConfig, error)
type Capability func(context.Context, road.CityConfig, any) (road.CityConfig, error)

type Grid struct {
	Prefix     string     `json:"prefix"`
	Origin     maths.Vec3 `json:"origin"`
	AxisX      maths.Vec3 `json:"axis_x"`
	AxisY      maths.Vec3 `json:"axis_y"`
	Columns    int        `json:"columns"`
	Rows       int        `json:"rows"`
	SpacingX   float64    `json:"spacing_x"`
	SpacingY   float64    `json:"spacing_y"`
	Lanes      int        `json:"lanes"`
	LaneWidth  float64    `json:"lane_width"`
	SpeedLimit float64    `json:"speed_limit"`
}

// Generate detaches mutable inputs. Only the candidate is returned; callers
// publish after BuildGraph succeeds. Closures may be native or process adapters.
func Generate(ctx context.Context, g Generator, r Request) (road.CityConfig, error) {
	if err := ctx.Err(); err != nil {
		return road.CityConfig{}, err
	}
	if g == nil {
		return road.CityConfig{}, fmt.Errorf("missing network capability")
	}
	detached := clone.Value(r)
	c, err := g(ctx, detached)
	if err != nil {
		return road.CityConfig{}, err
	}
	if err = ctx.Err(); err != nil {
		return road.CityConfig{}, err
	}
	return c, nil
}

type Links struct {
	Replace []string         `json:"replace,omitempty"`
	Ways    []road.WayConfig `json:"ways"`
}
