import { emit } from "./store";
export type Point = { x: number; y: number; z?: number };
export type Trip = { seconds: number; algorithm: string; assumptions: string[]; legs: { mode: string; label: string; seconds: number; points: Point[] }[] };
export const journey = { origin: null as Point | null, destination: null as Point | null, picking: "" as "" | "origin" | "destination", result: null as Trip | null, error: "", busy: false, revision: 0 };
export function clearJourney() { journey.revision++; journey.origin=null;journey.destination=null;journey.result=null;journey.error="";journey.busy=false;journey.picking="";emit(); }
