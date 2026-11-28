const test=require('node:test'),assert=require('node:assert/strict'),path=require('node:path');const load=require('./load-typescript.cjs');const {compileSpatialScene,spatialSample}=load(path.resolve(__dirname,'../../desktop/frontend/src/scene/compiler/spatialScene.ts'));
const pose=(s,x,z)=>({s,position:{x,y:0,z},tangent:{x:1,y:0,z:0},lateral:{x:0,y:1,z:0},normal:{x:0,y:0,z:1}});
test('spatial mesh is immutable, cached and preserves actual elevations',()=>{const spatial={length:100,samples:[pose(0,0,5),pose(100,100,15)]},city={ways:[{spatial,start_trim:0,end_trim:0,length:100,lanes:2,lane_width:3.5,carriageway_offset:2}],intersections:[]};const before=JSON.stringify(city),a=compileSpatialScene(city);assert.equal(JSON.stringify(city),before);assert.equal(a,compileSpatialScene(city));assert(a.base.length>0&&a.marks.length>0);assert(Array.from(a.base).every(Number.isFinite));assert.equal(spatialSample(spatial,50).position.z,10);assert.equal(a.base[2],5);assert(a.base.some((v,i)=>i%9===2&&v===15));});

test('variable pavement and lane position use backend surface edges',()=>{
 const {lanePoint}=load(path.resolve(__dirname,'../../desktop/frontend/src/scene/compiler/spatialScene.ts'));
 const w={length:100,start_trim:0,end_trim:0,lanes:2,lane_width:3.5,spatial:{length:100,samples:[pose(0,0,5),pose(100,100,15)]},surface:[{s:0,edges:[{x:0,y:-3.5,z:5},{x:0,y:0,z:5},{x:0,y:3.5,z:5}]},{s:100,edges:[{x:100,y:0,z:15},{x:100,y:0,z:15},{x:100,y:3.5,z:15}]}]};
 assert.deepEqual({...lanePoint(w,100,0)},{x:100,y:0,z:15});
 assert.deepEqual({...lanePoint(w,50,0)},{x:50,y:-.875,z:10});
 const g=compileSpatialScene({ways:[w],intersections:[]});assert(g.base.length>0&&Array.from(g.base).every(Number.isFinite));
});

test('junction pavement exists without any traffic phase or flow ribbon',()=>{
 const region={vertices:[{x:0,y:0,z:3},{x:20,y:0,z:4},{x:0,y:20,z:5}],triangles:[[0,1,2]],boundary:[]};
 const city={ways:[],intersections:[{kind:'junction',region,spatial_connections:[]}]};
 const mesh=compileSpatialScene(city);assert.equal(mesh.base.length,27);assert.equal(mesh.flows.length,0);
 assert.deepEqual(Array.from(mesh.base).filter((_,i)=>i%9===2),[3,4,5]);
});
