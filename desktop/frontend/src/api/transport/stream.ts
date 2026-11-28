export function openStream(h:{city:(data:unknown)=>void;snapshot:(data:unknown)=>void;open:()=>void;error:(error?:unknown)=>void}){
 const events=new EventSource('/api/stream');let disposed=false;
 const receive=(fn:(data:unknown)=>void)=>(e:MessageEvent)=>{if(disposed)return;try{fn(JSON.parse(e.data))}catch(error){h.error(error)}};
 events.addEventListener('city',receive(h.city));events.addEventListener('snapshot',receive(h.snapshot));events.addEventListener('open',()=>{if(!disposed)h.open()});events.addEventListener('error',()=>{if(!disposed)h.error()});
 return()=>{disposed=true;events.close()};
}
