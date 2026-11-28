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
	Position       Position `json:"position_m"` // Ground/roof reference, not antenna height.
	MastHeight     float64  `json:"mast_height_m"`
	CoverageRadius float64  `json:"coverage_radius_m"` // Nominal horizontal service limit, not a guarantee of received power.
	Sectors        []Sector `json:"sectors"`
}
type Profile struct {
	Model             string  `json:"model"`
	Version           string  `json:"version"`
	ReferenceDistance float64 `json:"reference_distance_m"`
	PathLossExponent  float64 `json:"path_loss_exponent"`
	ReceiverHeight    float64 `json:"receiver_height_m"`
	ReceiverGain      float64 `json:"receiver_gain_db"`
	VehicleLoss       float64 `json:"vehicle_penetration_loss_db"`
	Sensitivity       float64 `json:"receiver_sensitivity_w"`
	NoiseFigure       float64 `json:"noise_figure_db"`
	Temperature       float64 `json:"temperature_k"`
}
type Deployment struct {
	Pattern string   `json:"pattern"`
	Radius  float64  `json:"radius_m"`
	Origin  Position `json:"origin_m"`
	MinX    float64  `json:"min_x_m"`
	MinY    float64  `json:"min_y_m"`
	MaxX    float64  `json:"max_x_m"`
	MaxY    float64  `json:"max_y_m"`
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
