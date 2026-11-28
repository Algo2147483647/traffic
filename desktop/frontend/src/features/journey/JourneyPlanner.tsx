import { useState } from "react";
import { emit } from "../../state/store";
import { journey, clearJourney } from "../../state/journey";
import { setEndpoint } from "./actions";
export function JourneyPlanner() {
 const [coords,setCoords]=useState({origin:["0","0"],destination:["2000","2000"]});
 return <div id="journey-planner"><strong>Journey planner</strong>{(["origin","destination"] as const).map(which=><form key={which} onSubmit={e=>{e.preventDefault();const [x,y]=coords[which].map(Number);if(Number.isFinite(x)&&Number.isFinite(y))void setEndpoint(which,{x,y,z:0})}}>
 <button type="button" id={"pick-"+which} aria-pressed={journey.picking===which} onClick={()=>{journey.picking=which;emit()}}>{which==="origin"?"Pick origin":"Pick destination"}</button>
 {coords[which].map((value,i)=><input key={i} aria-label={which+(i===0?" X metres":" Y metres")} type="number" step="any" value={value} onChange={e=>setCoords({...coords,[which]:coords[which].map((v,j)=>i===j?e.target.value:v)})} style={{width:75}}/>)}<button type="submit">Set</button>
 <small>{journey[which]?`${journey[which].x.toFixed(0)}, ${journey[which].y.toFixed(0)} m`:"Not selected"}</small></form>)}
 <button onClick={clearJourney}>Clear</button>
 <p>{journey.picking?`Click map to select ${journey.picking}`:journey.busy?"Planning…":journey.result?`Estimated ${(journey.result.seconds/60).toFixed(1)} min`:"Taxi + metro · Minimum estimated time"}</p>
 {journey.error&&<p role="alert">{journey.error}</p>}
 {journey.result&&<details><summary>Route and assumptions</summary><div style={{maxHeight:190,overflow:"auto"}}>{journey.result.legs.map((l,i)=><div key={i}>{l.mode}: {l.label} · {l.seconds.toFixed(0)} s</div>)}{journey.result.assumptions.map(a=><p key={a}>{a}</p>)}</div></details>}
 <small>Road: cyan · Metro: pink · Walk / transfer: yellow</small></div>
}
