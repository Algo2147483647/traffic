package config

type Bounds struct {
	MinX float64 `json:"min_x"`
	MinY float64 `json:"min_y"`
	MaxX float64 `json:"max_x"`
	MaxY float64 `json:"max_y"`
}
type SimulationConfig struct {
	People       int     `json:"people"`
	SpawnRate    float64 `json:"spawn_rate_per_second"`
	MaxPeople    int     `json:"max_people"`
	TickInterval float64 `json:"tick_s" legacy:"tick_ms,1000"`
	WalkSpeed    float64 `json:"walk_speed"`
	DriveSpeed   float64 `json:"drive_speed"`
	SafeGap      float64 `json:"safe_gap"`
	SpawnMargin  float64 `json:"spawn_margin"`
	Seed         int64   `json:"seed"`
	SnapshotFPS  int     `json:"snapshot_fps"`
	VehicleSize  float64 `json:"vehicle_size"`
	Intersection float64 `json:"intersection_radius"`
	ArrivalDwell float64 `json:"arrival_dwell_seconds"`
}
type MovementRulesConfig struct {
	ThroughToleranceDegrees float64 `json:"through_tolerance_degrees"`
	UTurnToleranceDegrees   float64 `json:"u_turn_tolerance_degrees"`
}
type CitySettings struct {
	Name            string
	Bounds          Bounds
	WorldUnitsPerKM float64
	DrivingSide     string
	Simulation      SimulationConfig
	MovementRules   MovementRulesConfig
}
