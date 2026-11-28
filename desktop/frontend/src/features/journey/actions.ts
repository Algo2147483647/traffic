import {requestJourney} from '../../api/journey';
let controller:AbortController|null=null;
import { journey, type Point, type Trip } from "../../state/journey";
import { emit } from "../../state/store";
export async function setEndpoint(which: "origin" | "destination", point: Point) {
 controller?.abort();controller=new AbortController();journey.abort=()=>controller?.abort();
 journey[which]=point;journey.picking="";journey.result=null;journey.error="";
 const revision=++journey.revision;emit();
 if (!journey.origin || !journey.destination) return;
 journey.busy=true;emit();
 try {
  const result=await requestJourney(journey.origin,journey.destination,controller.signal);if(revision===journey.revision)journey.result=result;
 } catch(e) {if(revision===journey.revision)journey.error=String(e)}
 finally {if(revision===journey.revision)journey.busy=false;emit()}
}
