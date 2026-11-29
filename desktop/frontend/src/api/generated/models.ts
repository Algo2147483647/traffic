// Generated from Go contracts. Scene models use named coordinates after transport decoding.
export interface City extends RoadSchedulingCityView {
  "communications"?: ConfigLayout;
}

export interface CommunicationsSchedulingCell {
  "bandwidth_hz": number;
  "allocated_bandwidth_hz": number;
  "resource_utilization": number;
  "throughput_bps": number;
  "delivered_bits": number;
  "id": string;
  "site_id": string;
  "associated": number;
}

export interface CommunicationsSchedulingLink {
  "site_id": string;
  "cell_id": string;
  "distance": number;
  "path_loss_db": number;
  "antenna_gain_db": number;
  "received_power_w": number;
  "noise_power_w": number;
  "snr_db": number;
}

export interface CommunicationsSchedulingPose {
  "id": string;
  "kind": string;
  "entity_id": number;
  "carrier"?: string;
  "position": MathsVec3;
  "speed_mps": number;
  "heading_rad": number;
  "in_vehicle": boolean;
  "underground": boolean;
}

export interface CommunicationsSchedulingTerminal extends CommunicationsSchedulingPose {
  "interference_w": number;
  "sinr_db": number;
  "allocated_bandwidth_hz": number;
  "band_start_hz": number;
  "throughput_bps": number;
  "delivered_bits": number;
  "queued_bits": number;
  "offered_bits": number;
  "dropped_bits": number;
  "status": string;
  "serving_cell"?: string;
  "neighbours": Array<CommunicationsSchedulingLink>;
}

export interface CommunicationsSchedulingView {
  "active_time_s": number;
  "interval_s": number;
  "throughput_bps": number;
  "average_throughput_bps": number;
  "resource_utilization": number;
  "offered_bits": number;
  "delivered_bits": number;
  "queued_bits": number;
  "dropped_bits": number;
  "retired_bits": number;
  "conserved": boolean;
  "schema_version": number;
  "model": string;
  "model_version": string;
  "fidelity": string;
  "stamp": FoundationStamp;
  "time_s": number;
  "connected": number;
  "outage": number;
  "unsupported": number;
  "cells": Array<CommunicationsSchedulingCell>;
  "terminals": Array<CommunicationsSchedulingTerminal>;
}

export interface ConfigBounds {
  "min_x": number;
  "min_y": number;
  "max_x": number;
  "max_y": number;
}

export interface ConfigDeployment {
  "pattern": string;
  "radius": number;
  "origin": MathsVec3;
  "min_x": number;
  "min_y": number;
  "max_x": number;
  "max_y": number;
}

export interface ConfigLayout {
  "traffic"?: ConfigTraffic;
  "deployment"?: ConfigDeployment;
  "schema_version": number;
  "coordinate_system": string;
  "profile": ConfigProfile;
  "sites": Array<ConfigSite>;
}

export interface ConfigMetroConfig {
  "service"?: ConfigMetroServiceConfig;
  "line_positions"?: Record<string, MathsVec3>;
  "line_layers"?: Record<string, number>;
  "cars": number;
  "max_speed": number;
  "enabled": boolean;
  "headway_s": number;
  "passengers_per_minute": number;
  "capacity": number;
  "dwell_s": number;
  "seed": number;
}

export interface ConfigMetroServiceConfig {
  "algorithm": string;
  "target_headway_s": number;
}

export interface ConfigMovementRulesConfig {
  "through_tolerance_degrees": number;
  "u_turn_tolerance_degrees": number;
}

export interface ConfigProfile {
  "model": string;
  "version": string;
  "reference_distance": number;
  "path_loss_exponent": number;
  "receiver_height": number;
  "receiver_gain_db": number;
  "vehicle_penetration_loss_db": number;
  "receiver_sensitivity_w": number;
  "noise_figure_db": number;
  "temperature_k": number;
}

export interface ConfigSector {
  "id": string;
  "azimuth_deg": number;
  "downtilt_deg": number;
  "horizontal_beamwidth_deg": number;
  "vertical_beamwidth_deg": number;
  "peak_gain_db": number;
  "max_attenuation_db": number;
  "frequency_hz": number;
  "bandwidth_hz": number;
  "transmit_power_w": number;
}

export interface ConfigSimulationConfig {
  "people": number;
  "spawn_rate_per_second": number;
  "max_people": number;
  "tick_s": number;
  "walk_speed": number;
  "drive_speed": number;
  "safe_gap": number;
  "spawn_margin": number;
  "seed": number;
  "snapshot_fps": number;
  "vehicle_size": number;
  "intersection_radius": number;
  "arrival_dwell_seconds": number;
}

export interface ConfigSite {
  "id": string;
  "name": string;
  "position": MathsVec3;
  "mast_height": number;
  "coverage_radius": number;
  "sectors": Array<ConfigSector>;
}

export interface ConfigTaxiConfig {
  "fleet": number;
  "orders_per_minute": number;
  "algorithm": string;
  "seed": number;
  "max_wait_s": number;
  "dwell_s": number;
  "dispatch_interval_s": number;
  "parameters"?: Record<string, number>;
}

export interface ConfigTraffic {
  "interval_s": number;
  "offered_bps_per_terminal": number;
  "queue_limit_bits": number;
  "efficiency_factor": number;
  "max_spectral_efficiency": number;
  "sinr_gap_linear": number;
}

export interface DemandConfig {
  "trips_per_minute": number;
  "metro_share": number;
  "taxi_share": number;
  "seed": number;
}

export interface DemandModeSummary {
  "generated": number;
  "queued": number;
  "active": number;
  "completed": number;
  "cancelled": number;
}

export interface DemandSummary {
  "modes": Record<string, DemandModeSummary>;
  "conserved": boolean;
  "errors": Array<string>;
  "config": DemandConfig;
  "generated": number;
  "queued": number;
  "active": number;
  "completed": number;
  "cancelled": number;
  "car_trips": number;
  "metro_trips": number;
  "taxi_trips": number;
}

export interface FoundationEntityRef {
  "run": number;
  "id": number;
}

export interface FoundationStamp {
  "run": number;
  "world": number;
  "topology": number;
}

export interface GeometryPath3D {
  "length": number;
  "samples": Array<GeometryPose3D>;
}

export interface GeometryPose {
  "position": MathsVec3;
  "heading": number;
}

export interface GeometryPose3D {
  "s": number;
  "position": MathsVec3;
  "tangent": MathsVec3;
  "lateral": MathsVec3;
  "normal": MathsVec3;
  "grade": number;
  "curvature": number;
}

export interface GeometrySurfaceSection {
  "s": number;
  "edges": Array<MathsVec3>;
}

export interface IntersectionsMovementPressure {
  "from_way_id": string;
  "to_way_id": string;
  "from_lanes": Array<number>;
  "to_lanes": Array<number>;
  "lane_connections": Array<SignalsLaneConnectionConfig>;
  "incoming_queue": number;
  "outgoing_queue": number;
  "pressure": number;
}

export interface IntersectionsPhasePressure {
  "phase_index": number;
  "phase_id": string;
  "incoming_queue": number;
  "outgoing_queue": number;
  "pressure": number;
  "movements": Array<IntersectionsMovementPressure>;
}

export interface JunctionApproach {
  "way_id": string;
  "direction": string;
  "lanes": number;
  "transform": Array<Array<number>>;
  "sub_segments": Array<JunctionSubSegment>;
}

export interface JunctionIntersection extends JunctionIntersectionConfig {
  "region"?: JunctionJunctionRegion;
  "spatial_connections": Array<JunctionSpatialConnection>;
  "kind": string;
  "id": string;
  "transform": Array<Array<number>>;
  "approaches": Array<JunctionApproach>;
  "traffic_control": SignalsTrafficControl;
}

export interface JunctionIntersectionConfig {
  "interchange"?: string;
  "name": string;
  "position": MathsVec3;
  "traffic_control"?: SignalsTrafficControlConfig;
}

export interface JunctionJunctionRegion {
  "id": string;
  "kind": string;
  "trims": Record<string, number>;
  "vertices": Array<MathsVec3>;
  "triangles": Array<Array<number>>;
  "boundary": Array<JunctionRegionBoundary>;
}

export interface JunctionRegionBoundary {
  "points": Array<MathsVec3>;
  "mouth": boolean;
}

export interface JunctionSpatialConnection {
  "from_way_id": string;
  "to_way_id": string;
  "from_lane": number;
  "to_lane": number;
  "path": GeometryPath3D;
}

export interface JunctionSubSegment {
  "id": string;
  "lane": number;
  "start": MathsVec3;
  "end": MathsVec3;
  "length": number;
  "transform": Array<Array<number>>;
}

export interface MathsVec3 {
  "x": number;
  "y": number;
  "z": number;
}

export interface MetroBlock {
  "id": string;
  "from": number;
  "to": number;
  "start": number;
  "end": number;
  "reserved_by": number;
  "occupied_by": number;
}

export interface MetroJourneyStep {
  "line": number;
  "from": number;
  "to": number;
  "estimated_seconds": number;
}

export interface MetroLineView {
  "stop_chainages"?: Array<Array<number>>;
  "reverse_track"?: Array<MathsVec3>;
  "circular": boolean;
  "layer": number;
  "track": Array<MathsVec3>;
  "tunnel_inner_diameter": number;
  "tunnel_outer_diameter": number;
  "id": number;
  "name": string;
  "stations": Array<number>;
}

export interface MetroNetworkJourney {
  "position": MathsVec3;
  "train_id"?: number;
  "car_index": number;
  "speed_mps": number;
  "heading_rad": number;
  "state": string;
  "id": number;
  "journey_id": number;
  "origin": number;
  "destination": number;
  "plan": Array<MetroJourneyStep>;
  "step": number;
  "ready_at": number;
  "leg_active": boolean;
}

export interface MetroPlatformDetail {
  "position": MathsVec3;
  "station": number;
  "line": number;
  "layer": number;
  "directions": Array<MetroPlatformDirection>;
}

export interface MetroPlatformDirection {
  "direction": number;
  "toward": number;
  "waiting": number;
  "train": number;
  "eta_seconds": number;
  "status": string;
}

export interface MetroRoute {
  "station": number;
  "owner": number;
}

export interface MetroServicePlan {
  "line": number;
  "name": string;
  "fleet": number;
  "headway_s": number;
  "requested_headway_s": number;
  "cycle_s": number;
  "minimum_headway_s": number;
  "circulation_limit": number;
}

export interface MetroServiceTrip {
  "id": number;
  "direction": number;
  "origin": number;
  "planned_s": number;
  "actual_s": number;
  "finished_s": number;
  "train": number;
  "state": string;
}

export interface MetroServiceView {
  "plan": MetroServicePlan;
  "active": number;
  "depot": number;
  "retiring": number;
  "withdrawn": number;
  "departed": number;
  "completed": number;
  "trips": Array<MetroServiceTrip>;
  "depots": Array<number>;
}

export interface MetroStationDetail {
  "id": string;
  "transferring": number;
  "platforms": Array<MetroPlatformDetail>;
  "passenger_ids": Array<number>;
}

export interface MetroStationView {
  "transfer"?: string;
  "layer": number;
  "id": number;
  "name": string;
  "position": MathsVec3;
  "waiting": number;
}

export interface MetroTrainView {
  "layer": number;
  "car_poses"?: Array<GeometryPose>;
  "car_length": number;
  "car_width": number;
  "line": number;
  "cars": Array<number>;
  "car_capacities": Array<number>;
  "heading": number;
  "id": number;
  "station": number;
  "next": number;
  "direction": number;
  "state": string;
  "position": MathsVec3;
  "speed_mps": number;
  "length": number;
  "capacity": number;
  "passengers": number;
  "departure_s": number;
  "delay_s": number;
  "distance": number;
  "authority": number;
}

export interface MetroTransferSite {
  "id": string;
  "name": string;
  "stations": Array<number>;
  "position": MathsVec3;
  "walk_seconds": number;
}

export interface MetroView {
  "services"?: Array<MetroServiceView>;
  "service_planners"?: Array<string>;
  "station_details"?: Array<MetroStationDetail>;
  "highest_layer": number;
  "transferring": number;
  "transfers_completed": number;
  "interchanges"?: Array<MetroTransferSite>;
  "journeys"?: Array<MetroNetworkJourney>;
  "crossing_owner": number;
  "lines": Array<MetroLineView>;
  "layer": number;
  "config": ConfigMetroConfig;
  "time": number;
  "stations": Array<MetroStationView>;
  "trains": Array<MetroTrainView>;
  "blocks": Array<MetroBlock>;
  "routes": Array<MetroRoute>;
  "generated": number;
  "waiting": number;
  "onboard": number;
  "completed": number;
  "departures": number;
}

export interface RoadCrossSection {
  "s": number;
  "offset": number;
}

export interface RoadEdge {
  "way_id": string;
  "from": string;
  "to": string;
  "weight": number;
}

export interface RoadInterchange extends RoadInterchangeConfig {
  "id": string;
}

export interface RoadInterchangeConfig {
  "speed_limit"?: number;
  "ports"?: Array<RoadPortConfig>;
  "geometry_params"?: Record<string, Array<number>>;
  "layout"?: RoadLayoutMetrics;
  "name": string;
  "type": string;
  "center": MathsVec3;
}

export interface RoadLayoutMetrics {
  "envelope_area": number;
  "ramp_length": number;
  "max_grade": number;
  "min_radius": number;
  "candidates": number;
}

export interface RoadPortConfig {
  "way": string;
  "position": MathsVec3;
  "direction": MathsVec3;
  "up": MathsVec3;
  "approach_reach": number;
  "lanes": number;
  "lane_width": number;
}

export interface RoadSchedulingAlgorithmChoice {
  "id": string;
  "parameters": Record<string, number>;
}

export interface RoadSchedulingAlgorithmConfig {
  "demand": RoadSchedulingAlgorithmChoice;
  "supply": RoadSchedulingAlgorithmChoice;
  "motion": RoadSchedulingAlgorithmChoice;
  "metro": RoadSchedulingAlgorithmChoice;
  "route": RoadSchedulingAlgorithmChoice;
  "signal": RoadSchedulingAlgorithmChoice;
}

export interface RoadSchedulingAlgorithmView {
  "config": RoadSchedulingAlgorithmConfig;
  "pending": boolean;
  "applied": number;
  "fallbacks": number;
  "last_error": string;
}

export interface RoadSchedulingCityView {
  "spatial_audit": RoadSpatialAudit;
  "world_units_per_km": number;
  "interchanges"?: Array<RoadSchedulingInterchangeView>;
  "name": string;
  "description": string;
  "driving_side": string;
  "movement_rules": ConfigMovementRulesConfig;
  "bounds": ConfigBounds;
  "simulation": ConfigSimulationConfig;
  "intersections": Array<JunctionIntersection>;
  "ways": Array<RoadWay>;
  "edges": Array<RoadEdge>;
}

export interface RoadSchedulingControlPerformance {
  "algorithm": string;
  "vehicle_delay_seconds": number;
  "signal_delay_seconds": number;
  "mean_signal_delay_seconds": number;
  "signal_stops": number;
  "signal_releases": number;
  "completed_trips": number;
  "throughput_per_minute": number;
  "current_signal_queue": number;
  "maximum_signal_queue": number;
}

export interface RoadSchedulingInterchangeView extends RoadInterchange {
  "routes": Array<RoadSchedulingMovementView>;
}

export interface RoadSchedulingLaneChange {
  "from_lane": number;
  "to_lane": number;
  "progress": number;
  "reason": string;
}

export interface RoadSchedulingLoadState {
  "population": number;
  "spawn_rate_per_second": number;
  "max_population": number;
}

export interface RoadSchedulingMovement {
  "from_way_id": string;
  "to_way_id": string;
  "from_lanes": Array<number>;
  "to_lanes": Array<number>;
  "lane_connections": Array<SignalsLaneConnectionConfig>;
  "turn": string;
  "demand_score": number;
}

export interface RoadSchedulingMovementView {
  "origin": string;
  "destination": string;
  "turn": string;
  "way_ids": Array<string>;
}

export interface RoadSchedulingPerson {
  "pose_3d": GeometryPose3D;
  "journey_id"?: number;
  "entity": FoundationEntityRef;
  "id": number;
  "state": string;
  "position": MathsVec3;
  "speed": number;
  "heading_degrees": number;
  "way_id"?: string;
  "lane": number;
  "lane_position": number;
  "lane_change"?: RoadSchedulingLaneChange;
  "along": number;
  "transform": Array<Array<number>>;
  "reference": RoadSchedulingReference;
  "waiting_for"?: number;
  "waiting_signal"?: string;
  "waiting_reason"?: string;
  "origin": MathsVec3;
  "destination": MathsVec3;
  "route": Array<string>;
  "route_entry_lanes"?: Array<number>;
  "route_exit_lanes"?: Array<number>;
  "route_index": number;
  "trip": number;
}

export interface RoadSchedulingReference {
  "intersection_id": string;
  "intersection_transform": Array<Array<number>>;
  "local_transform": Array<Array<number>>;
}

export interface RoadSchedulingSignalState {
  "intersection_id": string;
  "phase_id": string;
  "phase_name": string;
  "stage": string;
  "phase_index": number;
  "remaining_seconds": number;
  "cycle_seconds": number;
  "phase_elapsed_seconds": number;
  "next_phase_id": string;
  "next_phase_name": string;
  "allowed_incoming_way_ids": Array<string>;
  "allowed_movements": Array<RoadSchedulingMovement>;
  "controller": string;
  "decision": string;
  "base_green_seconds": number;
  "target_green_seconds": number;
  "min_green_seconds": number;
  "max_green_seconds": number;
  "queue_pressure": number;
  "competing_pressure": number;
  "incoming_queue": number;
  "outgoing_queue": number;
  "phase_pressures": Array<IntersectionsPhasePressure>;
  "extension_seconds": number;
}

export interface RoadSchedulingSnapshot {
  "metro": MetroView;
  "demand"?: DemandSummary;
  "algorithms": RoadSchedulingAlgorithmView;
  "walk_speed_mps": number;
  "kernel": FoundationStamp;
  "mode": string;
  "taxi"?: RoadSchedulingTaxiView;
  "city": string;
  "time": number;
  "tick": number;
  "paused": boolean;
  "time_scale": number;
  "people": Array<RoadSchedulingPerson>;
  "stats": RoadSchedulingStats;
  "load": RoadSchedulingLoadState;
  "spacing": RoadSchedulingSpacingState;
  "signals": Array<RoadSchedulingSignalState>;
  "control_performance": RoadSchedulingControlPerformance;
}

export interface RoadSchedulingSpacingState {
  "safe_gap": number;
  "vehicle_size": number;
}

export interface RoadSchedulingStats {
  "walking": number;
  "driving": number;
  "waiting": number;
  "arrived": number;
  "average_speed": number;
}

export interface RoadSchedulingTaxiVehicle extends TaxiVehicle {

}

export interface RoadSchedulingTaxiView {
  "config": ConfigTaxiConfig;
  "stops": Array<TaxiStop>;
  "orders": Array<TaxiOrder>;
  "vehicles": Array<RoadSchedulingTaxiVehicle>;
  "created": number;
  "completed": number;
  "cancelled": number;
  "picked": number;
  "mean_wait_s": number;
  "failures": number;
  "last_error": string;
  "solving": boolean;
  "solver_s": number;
  "candidates": number;
}

export interface RoadSegment {
  "id": string;
  "way_id": string;
  "index": number;
  "start": MathsVec3;
  "end": MathsVec3;
  "length": number;
  "transform": Array<Array<number>>;
  "sub_segments": Array<JunctionSubSegment>;
}

export interface RoadSpatialAudit {
  "ways": number;
  "crossings": number;
  "min_clearance": number;
  "max_grade": number;
  "min_radius": number;
}

export interface RoadSpeedTransition {
  "start": number;
  "end": number;
}

export interface RoadWay extends RoadWayAttributes {
  "speed_transition"?: RoadSpeedTransition;
  "cross_sections"?: Array<RoadCrossSection>;
  "surface": Array<GeometrySurfaceSection>;
  "spatial": GeometryPath3D;
  "start_trim": number;
  "end_trim": number;
  "trip_access": boolean;
  "role"?: string;
  "geometry"?: string;
  "start_position": MathsVec3;
  "end_position": MathsVec3;
  "id": string;
  "demand_weight": number;
  "weight": number;
  "length": number;
  "segments": Array<RoadSegment>;
}

export interface RoadWayAttributes {
  "name": string;
  "from": string;
  "to": string;
  "lanes": number;
  "lane_width": number;
  "speed_limit": number;
}

export interface SignalsLaneConnectionConfig {
  "from_lane": number;
  "to_lane": number;
}

export interface SignalsTrafficControl {
  "mode"?: string;
  "offset_seconds": number;
  "cycle_seconds": number;
  "phases": Array<SignalsTrafficPhaseConfig>;
  "generated": boolean;
  "planning_basis": string;
  "timing_method": string;
  "adaptive": boolean;
  "lost_time_seconds": number;
  "design_volume_ratio": number;
  "max_red_seconds": number;
}

export interface SignalsTrafficControlConfig {
  "generated_connections"?: boolean;
  "connections"?: Array<SignalsTrafficMovementConfig>;
  "mode"?: string;
  "offset_seconds": number;
  "phases": Array<SignalsTrafficPhaseConfig>;
}

export interface SignalsTrafficMovementConfig {
  "from_way_id": string;
  "to_way_id": string;
  "from_lanes": Array<number>;
  "to_lanes": Array<number>;
  "lane_connections": Array<SignalsLaneConnectionConfig>;
  "turn": string;
  "demand_score"?: number;
}

export interface SignalsTrafficPhaseConfig {
  "id": string;
  "name": string;
  "duration_seconds": number;
  "min_green_seconds"?: number;
  "max_green_seconds"?: number;
  "amber_seconds"?: number;
  "all_red_seconds"?: number;
  "demand_score"?: number;
  "critical_flow_ratio"?: number;
  "allowed_incoming_way_ids"?: Array<string>;
  "allowed_movements"?: Array<SignalsTrafficMovementConfig>;
}

export interface Snapshot extends RoadSchedulingSnapshot {
  "infrastructure_preview": boolean;
  "communications_enabled": boolean;
  "communications"?: CommunicationsSchedulingView;
}

export interface TaxiOrder {
  "journey_id"?: number;
  "id": number;
  "pickup": string;
  "destination": string;
  "state": string;
  "vehicle_id": number;
  "created_s": number;
  "assigned_s": number;
  "picked_s": number;
  "completed_s": number;
  "pickup_eta_s": number;
}

export interface TaxiStop {
  "id": string;
  "way_id": string;
  "along": number;
  "position": MathsVec3;
}

export interface TaxiVehicle {
  "retiring": boolean;
  "id": number;
  "state": string;
  "order_id": number;
  "completed": number;
  "income": number;
  "occupied_s": number;
  "empty_distance": number;
  "occupied_distance": number;
}

export type Wire<T> = T extends MathsVec3 ? [number, number, number] : T extends readonly (infer E)[] ? Wire<E>[] : T extends object ? { [K in keyof T]: Wire<T[K]> } : T;
export type WireCity = Wire<City>;
export type WireSnapshot = Wire<Snapshot>;
