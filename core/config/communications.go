package config

import (
	"traffic/core/utils/maths"
)

type Position = maths.Vec3
type Sector struct {
	ID              string  `json:"id"`
	Azimuth         float64 `json:"azimuth_deg"`
	Tilt            float64 `json:"downtilt_deg"`
	HorizontalWidth float64 `json:"horizontal_beamwidth_deg"`
	VerticalWidth   float64 `json:"vertical_beamwidth_deg"`
	Gain            float64 `json:"peak_gain_db"`
	Attenuation     float64 `json:"max_attenuation_db"`
	Frequency       float64 `json:"frequency_hz"`
	Bandwidth       float64 `json:"bandwidth_hz"`
	Power           float64 `json:"transmit_power_w"`
}
type Site struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Position       Position `json:"position" legacy:"position_m,1"` // Ground/roof reference, not antenna height.
	MastHeight     float64  `json:"mast_height" legacy:"mast_height_m,1"`
	CoverageRadius float64  `json:"coverage_radius" legacy:"coverage_radius_m,1"` // Nominal horizontal service limit, not a guarantee of received power.
	Sectors        []Sector `json:"sectors"`
}
type Profile struct {
	Model             string  `json:"model"`
	Version           string  `json:"version"`
	ReferenceDistance float64 `json:"reference_distance" legacy:"reference_distance_m,1"`
	PathLossExponent  float64 `json:"path_loss_exponent"`
	ReceiverHeight    float64 `json:"receiver_height" legacy:"receiver_height_m,1"`
	ReceiverGain      float64 `json:"receiver_gain_db"`
	VehicleLoss       float64 `json:"vehicle_penetration_loss_db"`
	Sensitivity       float64 `json:"receiver_sensitivity_w"`
	NoiseFigure       float64 `json:"noise_figure_db"`
	Temperature       float64 `json:"temperature_k"`
}
type Deployment struct {
	Pattern string   `json:"pattern"`
	Radius  float64  `json:"radius" legacy:"radius_m,1"`
	Origin  Position `json:"origin" legacy:"origin_m,1"`
	MinX    float64  `json:"min_x" legacy:"min_x_m,1"`
	MinY    float64  `json:"min_y" legacy:"min_y_m,1"`
	MaxX    float64  `json:"max_x" legacy:"max_x_m,1"`
	MaxY    float64  `json:"max_y" legacy:"max_y_m,1"`
}
type Traffic struct {
	Interval      float64 `json:"interval_s"`
	OfferedRate   float64 `json:"offered_bps_per_terminal"`
	QueueLimit    float64 `json:"queue_limit_bits"`
	Efficiency    float64 `json:"efficiency_factor"`
	MaxEfficiency float64 `json:"max_spectral_efficiency"`
	Gap           float64 `json:"sinr_gap_linear"`
}
type Layout struct {
	Traffic          *Traffic    `json:"traffic,omitempty"`
	Deployment       *Deployment `json:"deployment,omitempty"`
	Schema           int         `json:"schema_version"`
	CoordinateSystem string      `json:"coordinate_system"`
	Profile          Profile     `json:"profile"`
	Sites            []Site      `json:"sites"`
}
