import {json} from '../api/transport/http';
import {openStream} from '../api/transport/stream';
import type { City, Snapshot } from "../api/generated/models";
import {
  scene,
  ui,
  emit,
  receiveCity,
  receiveSnapshot,
  setConnection,
  setMapView,
} from "../state/store";
// All backend I/O is here; controls are serialized so a later intent cannot overtake an earlier one.
let pending: Promise<unknown> = Promise.resolve();
export function control(
  action: string,
  extras: Record<string, unknown> = {},
): Promise<Snapshot> {
  const task = pending.then(async () => {
    try {
      const snapshot = await json<Snapshot>("/api/control", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ action, ...extras }),
      });
      ui.error = "";
      receiveSnapshot(snapshot);
      return snapshot;
    } catch (e) {
      ui.error = String(e instanceof Error ? e.message : e);
      emit();
      throw e;
    }
  });
  pending = task.catch(() => {});
  return task;
}
export async function loadPresets() {
  const result = await json<{
    presets: typeof ui.presets;
    current_preset_id: string;
  }>("/api/presets");
  ui.presets = result.presets;
  ui.presetID = result.current_preset_id;
  emit();
}
export async function switchPreset(id: string) {
  await control("set_preset", { preset_id: id });

  ui.presetID = id;
  emit();
}
export function connect() {
 let disposed=false;const abort=new AbortController();
 const stop=openStream({city:data=>receiveCity(data as City),snapshot:data=>receiveSnapshot(data as Snapshot),open:()=>setConnection('live','Live model connected'),error:error=>{if(error)report(error);else setConnection('error','Reconnecting to model')}});
 const load=async()=>{try{
 const [presets,workers,dispatch]=await Promise.all([
 json<{presets:typeof ui.presets;current_preset_id:string}>('/api/presets',{signal:abort.signal}),json<typeof ui.workers>('/api/algorithms/workers',{signal:abort.signal}),json<typeof ui.dispatch>('/api/dispatch/algorithms',{signal:abort.signal})]);
 if(disposed)return;ui.presets=presets.presets;ui.presetID=presets.current_preset_id;ui.workers=workers;ui.dispatch=dispatch;emit();
 }catch(error){if(!disposed)report(error)}};
 void load();return()=>{disposed=true;abort.abort();stop()};
}
export function report(error: unknown) {
  ui.error = error instanceof Error ? error.message : String(error);
  emit();
}
export function exportRun() {
  const url = URL.createObjectURL(
    new Blob(
      [
        JSON.stringify(
          { schema_version: 1, city: scene.city, snapshot: scene.snapshot },
          null,
          2,
        ),
      ],
      { type: "application/json" },
    ),
  );
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = "taxi-run.json";
  anchor.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export async function exportCommunications() {
  const data = await json<unknown>("/api/communications");
  const url = URL.createObjectURL(
    new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }),
  );
  const a = document.createElement("a");
  a.href = url;
  a.download = "communications-observation.json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

let viewIntent = 0;
export async function changeMapView(view: typeof scene.mapView) {
  const intent = ++viewIntent;
  await control("set_map_view", {view});
  if (intent === viewIntent) setMapView(view);
}
