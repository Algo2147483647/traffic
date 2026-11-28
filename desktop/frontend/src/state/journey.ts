import { emit } from "./events";
import type {Point,Trip} from '../api/journey';
export type {Point,Trip} from '../api/journey';
export const journey = { abort: null as (()=>void)|null, origin: null as Point | null, destination: null as Point | null, picking: "" as "" | "origin" | "destination", result: null as Trip | null, error: "", busy: false, revision: 0 };
export function clearJourney() { journey.abort?.();journey.abort=null; journey.revision++; journey.origin=null;journey.destination=null;journey.result=null;journey.error="";journey.busy=false;journey.picking="";emit(); }
