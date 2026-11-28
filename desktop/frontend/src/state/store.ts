import {clearJourney} from './journey';
import {cityState} from './city';
import {simulationState} from './simulation';
import {workspaceState,ui} from './workspace';
import {emit,subscribe,revisions,type Channel} from './events';
import { useSyncExternalStore } from "react";
import type { City, Snapshot, MetroNetworkJourney } from "../api/generated/models";
export type Selection = {
  type:
    | "person"
    | "intersection"
    | "interchange"
    | "order"
    | "metro-station"
    | "radio-site";
  id: string | number;
} | null;
export interface Camera {
  zoom: number;
  panX: number;
  panY: number;
}
export interface Transform {
  baseScale: number;
  baseOx: number;
  baseOy: number;
  width: number;
  height: number;
}
export interface SceneState {
 cameraPitch: number;
  showRadio: boolean;
  radioHeat: "users" | "utilization";
  mapView: "all" | "traffic" | "communications" | "preview";
  radioTerminal: string;
  city: City;
  snapshot: Snapshot;
  selected: Selection;
  metroPassenger: MetroNetworkJourney;
  layerFilter: string;
  heightMin: number;
  heightMax: number;
  showTransforms: boolean;
  showCoordinates: boolean;
  camera: Camera;
  transform: Transform;
  laneDirections: Map<
    string,
    Map<
      number,
      Array<{
        toWayID: string;
        turn: string;
        angle: number;
      }>
    >
  >;
}
// Compatibility view for the drawing code; storage belongs to three separate domains.
export const scene = {} as SceneState;
for(const source of [cityState,simulationState,workspaceState]){
 for(const key of Object.keys(source)) Object.defineProperty(scene,key,{enumerable:true,get:()=>source[key],set:value=>{source[key]=value}});
}
export {ui} from './workspace';
export {emit,subscribe} from './events';
export function useAppState(channels: Channel[] = ['city','simulation','workspace']) {
 useSyncExternalStore(f=>subscribe(f,channels),()=>channels.map(c=>revisions[c]).join(':'));
 return {scene,ui};
}
export function select(value: Selection) {
  const changed =
    scene.selected?.id !== value?.id || scene.selected?.type !== value?.type;
  scene.selected = value;
  if (changed) {
    scene.metroPassenger = null;
    scene.radioTerminal = "";
  }
  reconcilePassenger();
  emit();
}
export function reconcilePassenger() {
  const m = scene.snapshot?.metro;
  if (scene.selected?.type !== "metro-station" || !m) return;
  const d = m.station_details?.find((x) => x.id === scene.selected.id);
  if (scene.metroPassenger) {
    scene.metroPassenger = m.journeys?.find(
      (j) => j.id === scene.metroPassenger.id,
    ) || {
      ...scene.metroPassenger,
      state: "completed",
      step: scene.metroPassenger.plan.length,
    };
  } else
    scene.metroPassenger =
      m.journeys?.find((j) => d?.passenger_ids.includes(j.id)) || null;
}
let lastTick = 0,
  lastAt = 0;
export function receiveSnapshot(snapshot: Snapshot) {
  const prev = scene.snapshot;
  if (!prev && snapshot.infrastructure_preview) scene.mapView = "preview";
  else if (!prev && snapshot.communications_enabled === false) scene.mapView = "traffic";
  if (
    prev &&
    (snapshot.kernel.run < prev.kernel.run ||
      snapshot.kernel.topology < prev.kernel.topology)
  )
    return;
  if (
    prev &&
    snapshot.kernel.run === prev.kernel.run &&
    snapshot.kernel.topology === prev.kernel.topology &&
    snapshot.kernel.world < prev.kernel.world
  )
    return;
  if (prev && snapshot.kernel.run !== prev.kernel.run) {
    scene.metroPassenger = null;
    scene.radioTerminal = "";
    scene.selected = null;
  }
  if (prev?.mode !== snapshot.mode) scene.selected = null;
  scene.snapshot = snapshot;
  recordRadio(snapshot);
  const now = performance.now();
  if (lastAt && snapshot.tick >= lastTick) {
    const hz = ((snapshot.tick - lastTick) * 1000) / (now - lastAt);
    ui.computeHz = ui.computeHz ? ui.computeHz * 0.72 + hz * 0.28 : hz;
  }
  lastAt = now;
  lastTick = snapshot.tick;
  reconcilePassenger();
  emit('simulation');
  if (prev?.kernel.run !== snapshot.kernel.run || prev?.mode !== snapshot.mode) emit('workspace');
}
export function receiveCity(city: City) {
  const changed = scene.city?.name !== city.name;
  // A duplicate city publication must preserve object identity and compiled meshes.
  const fingerprint=JSON.stringify(city);
  if (fingerprint === cityState.fingerprint) return;
  cityState.fingerprint=fingerprint;
  scene.city = city;
  cityState.version++;
  clearJourney();
  // Both SSE and the preset request may publish the same city. A delayed copy
  // must not undo the user's camera gesture or terminal selection.
  if (changed) {
    scene.selected = null;
    scene.metroPassenger = null;
    scene.radioTerminal = "";
    scene.camera = { zoom: 1, panX: 0, panY: 0 };
  }
  emit('city');
  emit('workspace');
}
export function setConnection(status: string, label: string) {
  ui.connection = status;
  ui.connectionLabel = label;
  emit();
}

export const radioHistory: {
  time: number;
  connected: number;
  outage: number;
  meanRx: number;
  meanSNR: number;
  throughput: number;
  utilization: number;
}[] = [];
let historyRun = "";
function recordRadio(s: Snapshot) {
  const stamp = `${s.kernel.run}:${s.kernel.topology}`;
  if (stamp !== historyRun) {
    radioHistory.length = 0;
    historyRun = stamp;
  }
  const v = s.communications;
  if (!v) {
    radioHistory.length = 0;
    return;
  }
  if (
    radioHistory.length &&
    v.time_us / 1e6 - radioHistory[radioHistory.length - 1].time < 1
  )
    return;
  const links = v.terminals
    .filter((u) => u.status === "connected")
    .map((u) => u.neighbours.find((l) => l.cell_id === u.serving_cell))
    .filter(Boolean);
  radioHistory.push({
    time: v.time_us / 1e6,
    throughput: (v.throughput_bps || 0) / 1e6,
    utilization: (v.resource_utilization || 0) * 100,
    connected: v.connected,
    outage: v.outage,
    meanRx: links.length
      ? links.reduce(
          (n, l) => n + 10 * Math.log10(l.received_power_w) + 30,
          0,
        ) / links.length
      : NaN,
    meanSNR: links.length
      ? links.reduce((n, l) => n + l.snr_db, 0) / links.length
      : NaN,
  });
  if (radioHistory.length > 180) radioHistory.shift();
}
export function setMapView(view: SceneState["mapView"]) {
  scene.mapView = view;
  if (view !== "traffic") scene.showRadio = true;
  scene.selected = null;
  scene.radioTerminal = "";
  scene.metroPassenger = null;
  emit();
}
