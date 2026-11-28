package model

import (
	"context"
)

const SpatialSchema = "road-network-3d/v1"

// NetworkGenerator is shared by native and external spatial authoring capabilities.
type NetworkGenerator func(context.Context, CityConfig) (CityConfig, error)
