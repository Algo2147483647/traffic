export type Channel = 'city'|'simulation'|'workspace';
export const revisions:Record<Channel,number>={city:0,simulation:0,workspace:0};
const listeners=new Map<()=>void,Channel[]>();
export function emit(channel:Channel='workspace'){revisions[channel]++;for(const [f,channels] of listeners)if(channels.includes(channel))f()}
export function subscribe(f:()=>void,channels:Channel[]=['city','simulation','workspace']){listeners.set(f,channels);return()=>{listeners.delete(f)}}
