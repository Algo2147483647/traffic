package interchange

import (
	"context"
	"fmt"
	"math"
	road "traffic/core/infrastructure/road"
	"traffic/core/utils/clone"
)

// Generator is language-independent capability injection. Implementations own
// topology and geometry; callers own city assembly and runtime state.
type Generator func(context.Context, Input) (Result, error)
type SpatialPort struct {
	PositionOnly bool      `json:"position_only,omitempty"`
	ID           string    `json:"id"`
	Position     road.Vec3 `json:"position"`
	Forward      road.Vec3 `json:"forward"`
	Up           road.Vec3 `json:"up"`
	Lanes        int       `json:"lanes"`
	LaneWidth    float64   `json:"lane_width"`
}
type Constraints = road.SpatialConstraints

type Input struct {
	Assess       func(Result) error `json:"-"`
	Ports        []SpatialPort      `json:"ports,omitempty"`
	Constraints  Constraints        `json:"constraints"`
	ID           string             `json:"id"`
	Type         string             `json:"type"`
	Center       road.Vec3          `json:"center"`
	Direction    road.Vec3          `json:"direction"`
	BoundaryWays []road.WayConfig   `json:"boundary_ways,omitempty"`
	Conditions   *DesignConditions  `json:"conditions,omitempty"`
	Parameters   map[string]float64 `json:"-"`
}

// DesignConditions describe external boundaries and service requirements, not control points.
type DesignConditions struct {
	ApproachReach     float64 `json:"approach_reach_m"`
	BranchReach       float64 `json:"branch_reach_m,omitempty"`
	CarriagewayOffset float64 `json:"carriageway_offset_m"`
	LaneWidth         float64 `json:"lane_width_m"`
	SpeedKPH          float64 `json:"speed_limit_kmh"`
	Rotation          float64 `json:"rotation_radians,omitempty"`
	MainlineLanes     int     `json:"mainline_lanes"`
	CollectorLanes    int     `json:"collector_lanes,omitempty"`
}
type LayoutMetrics = road.LayoutMetrics
type Result struct {
	SolvedLayout    map[string]float64        `json:"solved_layout,omitempty"`
	Layout          *LayoutMetrics            `json:"layout,omitempty"`
	GeometryVersion string                    `json:"geometry_version,omitempty"`
	Nodes           []road.IntersectionConfig `json:"nodes"`
	Ways            []road.WayConfig          `json:"ways"`
	Interchange     road.Interchange          `json:"interchange"`
}

// Generate detaches input and rejects malformed local graphs before assembly.
func Generate(ctx context.Context, capability Generator, in Input) (Result, error) {
	if capability == nil {
		return Result{}, fmt.Errorf("missing interchange capability")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	detached := clone.Value(in)
	out, err := capability(ctx, detached)
	if err != nil {
		return Result{}, err
	}
	if err = ctx.Err(); err != nil {
		return Result{}, err
	}
	if out.GeometryVersion == "" {
		return Result{}, fmt.Errorf("missing spatial geometry version")
	}
	if out.Interchange.ID != in.ID || out.Interchange.Type != in.Type {
		return Result{}, fmt.Errorf("interchange identity mismatch")
	}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	nodes := map[string]bool{}
	ways := map[string]road.WayConfig{}
	for _, n := range out.Nodes {
		if n.ID == "" || nodes[n.ID] || n.Interchange != in.ID || !finite(n.Position.X) || !finite(n.Position.Y) || !finite(n.Position.Z) {
			return Result{}, fmt.Errorf("invalid interchange node %s", n.ID)
		}
		nodes[n.ID] = true
	}
	for _, w := range out.Ways {
		if w.ID == "" || ways[w.ID].ID != "" || !nodes[w.From] || !nodes[w.To] || w.Lanes < 1 {
			return Result{}, fmt.Errorf("invalid interchange way %s", w.ID)
		}
		for _, p := range w.Points {
			if !finite(p.X) || !finite(p.Y) {
				return Result{}, fmt.Errorf("invalid way geometry %s", w.ID)
			}
		}
		if len(w.Alignment) == 0 {
			return Result{}, fmt.Errorf("way %s must provide native alignment_3d", w.ID)
		}
		if len(w.Alignment) > 0 {
			path, e := road.CompilePath3D(w.Alignment, 2)
			if e != nil {
				return Result{}, fmt.Errorf("%s: %w", w.ID, e)
			}
			for _, p := range path.Samples {
				if in.Constraints.MaxGrade > 0 && math.Abs(p.Grade) > in.Constraints.MaxGrade {
					return Result{}, fmt.Errorf("%s exceeds grade constraint", w.ID)
				}
				if in.Constraints.MinRadius > 0 && p.Curvature > 1/in.Constraints.MinRadius {
					return Result{}, fmt.Errorf("%s exceeds curvature constraint", w.ID)
				}
			}
		}
		ways[w.ID] = w
	}
	if len(nodes) == 0 || len(ways) == 0 {
		return Result{}, fmt.Errorf("empty interchange")
	}
	for _, r := range out.Interchange.Routes {
		if len(r.WayIDs) == 0 {
			return Result{}, fmt.Errorf("empty route")
		}
		last := ""
		for _, id := range r.WayIDs {
			w, ok := ways[id]
			if !ok || last != "" && last != w.From {
				return Result{}, fmt.Errorf("disconnected route %s", id)
			}
			last = w.To
		}
	}
	return out, nil
}
