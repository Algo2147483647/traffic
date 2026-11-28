import {json} from './transport/http';
export type Point={x:number;y:number;z?:number};
export type Trip={seconds:number;algorithm:string;assumptions:string[];legs:{mode:string;label:string;seconds:number;points:Point[]}[]};
export function requestJourney(origin:Point,destination:Point,signal:AbortSignal){return json<Trip>('/api/traffic/route',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({origin,destination}),signal})}
