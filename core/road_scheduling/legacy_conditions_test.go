package roadscheduling

import contract "traffic/core/infrastructure/road/interchange"

// Adapts archived fixtures only; production accepts design conditions exclusively.
func legacyFixtureConditions(p map[string]float64) *contract.DesignConditions {
	get := func(keys ...string) float64 {
		for _, k := range keys {
			if p[k] != 0 {
				return p[k]
			}
		}
		return 0
	}
	return &contract.DesignConditions{ApproachReach: get("portal_m", "mainline_portal", "portal_station"), BranchReach: p["branch_portal"], CarriagewayOffset: get("carriageway_offset_m", "carriageway_offset", "mainline_offset"), LaneWidth: get("lane_width_m", "lane_width"), SpeedKPH: get("speed_limit_kmh", "mainline_speed"), Rotation: p["rotation_radians"], MainlineLanes: 4, CollectorLanes: 2}
}
