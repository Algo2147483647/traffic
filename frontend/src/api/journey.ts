import { journey, type Point, type Trip } from "../state/journey";
import { emit } from "../state/store";
export async function setEndpoint(which: "origin" | "destination", point: Point) {
 journey[which]=point;journey.picking="";journey.result=null;journey.error="";
 const revision=++journey.revision;emit();
 if (!journey.origin || !journey.destination) return;
 journey.busy=true;emit();
 try {
  const response=await fetch("/api/traffic/route",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({origin:journey.origin,destination:journey.destination})});
  if(!response.ok) throw Error(await response.text());
  const result:Trip=await response.json();if(revision===journey.revision)journey.result=result;
 } catch(e) {if(revision===journey.revision)journey.error=String(e)}
 finally {if(revision===journey.revision)journey.busy=false;emit()}
}
