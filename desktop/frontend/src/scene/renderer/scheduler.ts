export function createFrameScheduler(draw:()=>void,request:(f:FrameRequestCallback)=>number=requestAnimationFrame,cancel:(id:number)=>void=cancelAnimationFrame){
 let frame:number|null=null,disposed=false;
 return {invalidate(){if(disposed||frame!==null)return;frame=request(()=>{frame=null;if(!disposed)draw()})},dispose(){disposed=true;if(frame!==null)cancel(frame);frame=null}};
}
