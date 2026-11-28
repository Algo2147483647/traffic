package model

import (
	"context"
)

// NetworkGenerator is shared by native and external spatial authoring capabilities.
type NetworkGenerator func(context.Context, CityConfig) (CityConfig, error)
