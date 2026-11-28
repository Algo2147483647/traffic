export function continuous(node: any) { return node.kind === "continuation" || node.kind === "grade_transition"; }
// CPU geometry is compiled once per immutable city. WebGL projects it and resolves
// per-fragment depth; neither road-category ordering nor average-height sorting is used.
type V = {
    x: number;
    y: number;
    z: number;
};
const add = (a: V, b: V, k = 1): V => ({ x: a.x + b.x * k, y: a.y + b.y * k, z: a.z + b.z * k });
const mix = (a: V, b: V, t: number): V => ({ x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t, z: a.z + (b.z - a.z) * t });
export function spatialSample(path: any, s: number) {
    const ps = path.samples;
    let lo = 0, hi = ps.length - 1;
    while (lo < hi) {
        const m = (lo + hi) >> 1;
        if (ps[m].s < s)
            lo = m + 1;
        else
            hi = m;
    }
    if (!lo)
        return { ...ps[0] };
    const a = ps[lo - 1], b = ps[lo], t = Math.max(0, Math.min(1, (s - a.s) / Math.max(1e-9, b.s - a.s)));
    return { s, position: mix(a.position, b.position, t), lateral: mix(a.lateral, b.lateral, t), tangent: mix(a.tangent, b.tangent, t), normal: mix(a.normal, b.normal, t) };
}
export function surfaceEdges(surface:any[], s:number):V[] {
    let lo=0,hi=surface.length-1;
    while(lo<hi){const m=(lo+hi)>>1;if(surface[m].s<s)lo=m+1;else hi=m;}
    if(!lo)return surface[0].edges;
    const a=surface[lo-1],b=surface[lo],t=Math.max(0,Math.min(1,(s-a.s)/Math.max(1e-9,b.s-a.s)));
    return a.edges.map((p:V,i:number)=>mix(p,b.edges[i],t));
}
export function lanePoint(w:any,s:number,lane:number):V {
    if(w.surface?.length){const edges=surfaceEdges(w.surface,s), l=Math.max(0,Math.min(w.lanes-1,lane)),i=Math.floor(l),j=Math.min(i+1,w.lanes-1);return mix(mix(edges[i],edges[i+1],.5),mix(edges[j],edges[j+1],.5),l-i);}
    const p=spatialSample(w.spatial,s);return add(p.position,p.lateral,(lane-(w.lanes-1)/2)*w.lane_width);
}
type Patch = {
    id: number;
    a: any;
    b: any;
    wa: number;
    wb: number;
    lanes: number;
    outline: boolean;
    edgesA?:V[]; edgesB?:V[];
};
type Geometry = {
    base: Float32Array;
    marks: Float32Array;
    flows: Float32Array;
    patchCount: number;
};
const geometryCache = new WeakMap<object, Geometry>();
export function compileSpatialScene(city: any): Geometry {
    const old = geometryCache.get(city);
    if (old)
        return old;
    const patches: Patch[] = [], flows: number[] = [], base: number[] = [], marks: number[] = [];
    let id = 0;
    const vertex = (out: number[], p: V, c: number[]) => out.push(p.x, p.y, p.z, ...c, 0, 0, 0);
    const quad = (out: number[], a: V, b: V, c: V, d: V, color: number[]) => { for (const p of [a, b, c, a, c, d])
        vertex(out, p, color); };
    const side = (p: any, d: number) => add(p.position, p.lateral, d);
    const line = (out: number[], a: V, b: V, width: number, color: number[], lift = .035) => {
        const dx = b.x - a.x, dy = b.y - a.y, n = Math.hypot(dx, dy) || 1, normal = { x: -dy / n, y: dx / n, z: 0 };
        a = { ...a, z: a.z + lift };
        b = { ...b, z: b.z + lift };
        const pts = [add(a, normal, -width / 2), add(b, normal, -width / 2), add(b, normal, width / 2), add(a, normal, width / 2)];
        for (const i of [0, 1, 2, 0, 2, 3]) {
            const p = pts[i], sign = i < 2 ? -1 : 1;
            out.push(p.x, p.y, p.z, ...color, normal.x * sign, normal.y * sign, width);
        }
    };
    const strip = (path: any, from: number, to: number, wa: number, wb: number, lanes: number, offset = 0, outline = true, surface:any[] = []) => {
        if (!path?.samples?.length || to - from < 1e-6)
            return;
        const stations = [from, ...path.samples.filter(p => p.s > from && p.s < to).map(p => p.s), to];
        // Subdivide long straight segments for dashed markings.
        const ss: number[] = [];
        for (let i = 1; i < stations.length; i++) {
            const a = stations[i - 1], b = stations[i], n = Math.ceil((b - a) / 5);
            for (let j = 0; j < n; j++)
                ss.push(a + (b - a) * j / n);
        }
        ss.push(to);
        const owner = id++;
        for (let i = 1; i < ss.length; i++) {
            const a = spatialSample(path, ss[i - 1]), b = spatialSample(path, ss[i]);
            a.position = side(a, offset);
            b.position = side(b, offset);
            const edgesA=surface.length?surfaceEdges(surface,a.s):undefined,edgesB=surface.length?surfaceEdges(surface,b.s):undefined;
            if(edgesA){a.position=mix(edgesA[0],edgesA[edgesA.length-1],.5);b.position=mix(edgesB[0],edgesB[edgesB.length-1],.5);}
            patches.push({ edgesA,edgesB,id: owner, a, b, wa: wa + (wb - wa) * (a.s - from) / (to - from), wb: wa + (wb - wa) * (b.s - from) / (to - from), lanes, outline });
            if(edgesA){const p=patches[patches.length-1];p.wa=Math.hypot(edgesA.at(-1).x-edgesA[0].x,edgesA.at(-1).y-edgesA[0].y,edgesA.at(-1).z-edgesA[0].z);p.wb=Math.hypot(edgesB.at(-1).x-edgesB[0].x,edgesB.at(-1).y-edgesB[0].y,edgesB.at(-1).z-edgesB[0].z);}
        }
    };
    for (const w of city.ways)
        strip(w.spatial, w.start_trim, w.length - w.end_trim, w.lanes * w.lane_width, w.lanes * w.lane_width, w.lanes, 0,true,w.surface || []);
    const waysByID = new Map(city.ways.map(w => [w.id, w] as const));
    for (const group of city.interchanges || []) {
        for (const port of group.ports || []) {
            const way: any = waysByID.get(port.way);
            if (!way) continue;
            const t = port.direction, u = port.up;
            const lateral = { x: u.y*t.z-u.z*t.y, y: u.z*t.x-u.x*t.z, z: u.x*t.y-u.y*t.x };
            const width = way.lanes * way.lane_width;
            const count = Math.max(2, way.lanes);
            const unit = width / (2*count-1);
            for (let i = 0; i < count; i++) {
                const start = -width/2 + 2*i*unit;
                line(marks, add(port.position,lateral,start), add(port.position,lateral,start+unit), .5, [1,1,1], .10);
            }
        }
    }
    for (const n of city.intersections) {
        const region=n.region;
        if(region){
            for(const triangle of region.triangles || []) for(const index of triangle) vertex(base,region.vertices[index],[18/255,18/255,18/255]);
            for(const boundary of region.boundary || []) if(!boundary.mouth) for(let i=1;i<boundary.points.length;i++) line(marks,boundary.points[i-1],boundary.points[i],.8,[218/255,218/255,218/255]);
        }
        if (n.kind === 'continuation' || n.kind === 'grade_transition')
            continue;
        for (const c of n.spatial_connections || []) {
            const p = c.path.samples;
            for (let i = 1; i < p.length; i++)
                line(flows, p[i - 1].position, p[i].position, .18, [1, .82, .15], .09);
        }
    }
    // Preserve the original lane-specific combined markings in the spatial frame.
    const directions = new Map<string, Map<number, Set<string>>>();
    for (const n of city.intersections) for (const phase of n.traffic_control?.phases || [])
        for (const m of phase.allowed_movements || []) {
            if (!directions.has(m.from_way_id)) directions.set(m.from_way_id, new Map());
            const lanes = directions.get(m.from_way_id)!;
            for (const lane of m.from_lanes?.length ? m.from_lanes : (m.lane_connections || []).map(c => c.from_lane)) {
                if (!lanes.has(lane)) lanes.set(lane, new Set());
                lanes.get(lane)!.add(m.turn || 'through');
            }
        }
    for (const w of city.ways) {
        if (w.end_trim <= 0 || !w.spatial?.samples?.length) continue;
        for (const [lane, turns] of directions.get(w.id) || []) {
            const order = ['left', 'through', 'right', 'u_turn'];
            const list = [...turns].sort((a,b) => order.indexOf(a)-order.indexOf(b));
            const unit = w.lane_width / 3.5, speed = w.speed_limit * 3.6;
            const length = Math.max(6, (speed >= 100 ? 9 : speed > 60 ? 6 : speed > 40 ? 4.5 : 3) * unit);
            const gap = 3 * unit, count = Math.ceil(list.length / 2);
            const spacing = Math.max(30 * unit, count * length + (count-1)*gap + length);
            for (let repeat=0; repeat<2; repeat++) for (let group=0; group<count; group++) {
                const along = w.length-w.end_trim-gap-repeat*spacing-group*(length+gap)-length/2;
                if (along-length/2 < 0) continue;
                const p = spatialSample(w.spatial, along), center = lanePoint(w,along,lane);
                if(w.surface?.length){const edges=surfaceEdges(w.surface,along);if(Math.hypot(edges[lane+1].x-edges[lane].x,edges[lane+1].y-edges[lane].y)<2.5)continue;}
                const point = (x:number,y:number) => { const v=add(add(center,p.tangent,x),p.lateral,y); return {...v,z:v.z+.055}; };
                const color = [222/255,222/255,222/255], shaft=Math.min(w.lane_width*.1,length*.045), head=Math.min(w.lane_width*.16,length*.1);
                const stroke = (ax:number,ay:number,bx:number,by:number) => line(marks,point(ax,ay),point(bx,by),shaft,color,0);
                const arrow = (x:number,y:number,angle:number) => {
                    const tip=point(x,y), c=Math.cos(angle), sn=Math.sin(angle);
                    for (const v of [tip,point(x-head*1.8*c+head*sn,y-head*1.8*sn-head*c),point(x-head*1.8*c-head*sn,y-head*1.8*sn+head*c)]) vertex(marks,v,color);
                };
                const ts=list.slice(group*2,group*2+2);
                stroke(-length*.48,0,ts.includes('through')?length*.46-head:0,0);
                if(ts.includes('through')) arrow(length*.46,0,0);
                for(const [turn,sign] of [['left',-1],['right',1]] as const) if(ts.includes(turn)) {
                    const x=length*.12,y=sign*w.lane_width*.36;
                    let prev=[-length*.12,0];
                    for(let i=1;i<=8;i++){const t=i/8,q=[(1-t)*(1-t)*(-length*.12)+2*(1-t)*t*x+t*t*x,t*t*sign*w.lane_width*.14];stroke(prev[0],prev[1],q[0],q[1]);prev=q;}
                    stroke(x,prev[1],x,y-sign*head);arrow(x,y,sign*Math.PI/2);
                }
                if(ts.includes('u_turn')) {
                    const y=(city.driving_side==='left'?1:-1)*w.lane_width*.3;
                    let prev=[-length*.12,0];
                    for(let i=1;i<=12;i++){const t=i/12,u=1-t,q=[u*u*u*(-length*.12)+3*u*u*t*length*.3+3*u*t*t*length*.3+t*t*t*(-length*.12),3*u*t*t*y+t*t*t*y];stroke(prev[0],prev[1],q[0],q[1]);prev=q;}
                    arrow(-length*.12-head,y,Math.PI);
                }
            }
        }
    }
    for (const p of patches) {
        const al = p.edgesA?.[0] || side(p.a, -p.wa / 2), ar = p.edgesA?.at(-1) || side(p.a, p.wa / 2), bl = p.edgesB?.[0] || side(p.b, -p.wb / 2), br = p.edgesB?.at(-1) || side(p.b, p.wb / 2);
        quad(base, al, bl, br, ar, [18/255, 18/255, 18/255]);
        if (p.outline)
            for (const sign of [-1, 1]) {
                const a=sign<0?al:ar, b=sign<0?bl:br;
                line(marks,a,b,.8,[218/255,218/255,218/255]);
                if (Math.min(a.z,b.z)>1)
                    line(marks,add(a,p.a.lateral,sign*2),add(b,p.b.lateral,sign*2),1.2,[154/255,154/255,154/255],.65);
            }
        for (let lane = 1; lane < p.lanes; lane++) {
            const f = lane / p.lanes - .5;
            const begin = p.a.s, end = p.b.s;
            let s = begin;
            while (s < end - 1e-6) {
                const block = Math.floor(s / 5), e = Math.min(end, (block + 1) * 5);
                if (block % 2 === 0) {
                    const a = mix(p.edgesA?.[lane] || side(p.a, p.wa * f), p.edgesB?.[lane] || side(p.b, p.wb * f), (s - begin) / (end - begin)), b = mix(p.edgesA?.[lane] || side(p.a, p.wa * f), p.edgesB?.[lane] || side(p.b, p.wb * f), (e - begin) / (end - begin));
                    line(marks, a, b, .65, [218/255, 218/255, 218/255]);
                }
                s = e;
            }
        }
    }
    const result = { base: new Float32Array(base), marks: new Float32Array(marks), flows: new Float32Array(flows), patchCount: patches.length };
    geometryCache.set(city, result);
    return result;
}
export function createSpatialRenderer() {
    const canvas = document.createElement('canvas'), gl = canvas.getContext('webgl2', { alpha: true, antialias: true, preserveDrawingBuffer: true });
    if (!gl)
        throw Error('Road rendering requires WebGL 2');
    const shader = (type: number, source: string) => { const s = gl.createShader(type)!; gl.shaderSource(s, source); gl.compileShader(s); if (!gl.getShaderParameter(s, gl.COMPILE_STATUS))
        throw Error(gl.getShaderInfoLog(s)); return s; };
    const program = gl.createProgram()!;
    gl.attachShader(program, shader(gl.VERTEX_SHADER, `#version 300 es
 in vec3 position;in vec3 color;in vec3 extrusion;uniform vec4 view;uniform vec2 size;uniform float pitch;out vec3 rgb;out float height;
 void main(){vec3 p=position;if(extrusion.z>0.)p.xy+=extrusion.xy*max(0.,.65/view.x-extrusion.z)*.5;float cy=p.y*cos(pitch)-p.z*sin(pitch);float depth=p.y*sin(pitch)+p.z*cos(pitch);vec2 pixel=vec2(p.x,cy)*view.x+view.yz;gl_Position=vec4(pixel.x/size.x*2.-1.,1.-pixel.y/size.y*2.,-depth/30000.,1.);rgb=color;height=position.z;}`));
    gl.attachShader(program, shader(gl.FRAGMENT_SHADER, `#version 300 es
 precision highp float;in vec3 rgb;in float height;uniform vec2 heights;out vec4 outColor;void main(){if(height<heights.x||height>heights.y)discard;outColor=vec4(rgb,1.);}`));
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS))
        throw Error(gl.getProgramInfoLog(program));
    const buffers = [gl.createBuffer(), gl.createBuffer(), gl.createBuffer(), gl.createBuffer()];
    let city = null, geometry: Geometry;
    const loc = (n: string) => gl.getUniformLocation(program, n);
    const position = gl.getAttribLocation(program, 'position'), color = gl.getAttribLocation(program, 'color'), extrusion = gl.getAttribLocation(program, 'extrusion');
    return { draw(ctx: CanvasRenderingContext2D, state: any, t: any) {
            if (city !== state.city) {
                city = state.city;
                geometry = compileSpatialScene(city);
                [geometry.base, geometry.marks, geometry.flows].forEach((data, i) => { gl.bindBuffer(gl.ARRAY_BUFFER, buffers[i]); gl.bufferData(gl.ARRAY_BUFFER, data, gl.STATIC_DRAW); });
            }
            const ratio = Math.min(devicePixelRatio || 1, 2);
            if (canvas.width !== Math.round(t.width * ratio) || canvas.height !== Math.round(t.height * ratio)) {
                canvas.width = Math.round(t.width * ratio);
                canvas.height = Math.round(t.height * ratio);
            }
            gl.viewport(0, 0, canvas.width, canvas.height);
            gl.clearColor(0, 0, 0, 0);
            gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
            gl.enable(gl.DEPTH_TEST);
            gl.depthFunc(gl.LEQUAL);
            gl.useProgram(program);
            gl.uniform4f(loc('view'), t.scale, t.ox, t.oy, 0);
            gl.uniform2f(loc('size'), t.width, t.height);
            gl.uniform1f(loc('pitch'), state.cameraPitch || 0);
            gl.uniform2f(loc('heights'), state.layerFilter === 'all' ? -30000 : state.heightMin, state.layerFilter === 'all' ? 30000 : state.heightMax);
            const draw = (index: number, count: number) => { gl.bindBuffer(gl.ARRAY_BUFFER, buffers[index]); gl.enableVertexAttribArray(position); gl.vertexAttribPointer(position, 3, gl.FLOAT, false, 36, 0); gl.enableVertexAttribArray(color); gl.vertexAttribPointer(color, 3, gl.FLOAT, false, 36, 12); gl.enableVertexAttribArray(extrusion); gl.vertexAttribPointer(extrusion, 3, gl.FLOAT, false, 36, 24); gl.drawArrays(gl.TRIANGLES, 0, count / 9); };
            draw(0, geometry.base.length);
            draw(1, geometry.marks.length);
            if (state.mapView === 'preview')
                draw(2, geometry.flows.length);
            const people: number[] = [];
            if (state.mapView !== 'preview')
                for (const p of state.snapshot?.people || []) {
                    if (p.state.startsWith('walking') || p.state === 'arrived')
                        continue;
                    const pose = p.pose_3d;
                    if (!pose)
                        continue;
                    const center = { ...pose.position, z: pose.position.z + .18 }, a = pose.tangent, b = pose.lateral, l = (state.city.simulation.vehicle_size || 6) / 2, w = .9;
                    const corners = [add(add(center, a, -l), b, -w), add(add(center, a, l), b, -w), add(add(center, a, l), b, w), add(add(center, a, -l), b, w)];
                    const taxi = state.snapshot?.taxi?.vehicles?.find(v => v.id === p.id);
                    const color = state.selected?.type === 'person' && state.selected.id === p.id ? [1, 1, 1] : taxi ? (taxi.state === 'WithPassenger' ? [.41, .84, .94] : taxi.state === 'Idle' ? [.66, .69, .71] : [.94, .78, .36]) : p.state === 'waiting' ? [1, .47, .37] : [.78, .95, .42];
                    for (const i of [0, 1, 2, 0, 2, 3])
                        people.push(corners[i].x, corners[i].y, corners[i].z, ...color, 0, 0, 0);
                }
            gl.bindBuffer(gl.ARRAY_BUFFER, buffers[3]);
            gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(people), gl.DYNAMIC_DRAW);
            draw(3, people.length);
            ctx.drawImage(canvas, 0, 0, t.width, t.height);
        }, dispose() { for (const b of buffers)
            gl.deleteBuffer(b); gl.deleteProgram(program); gl.getExtension('WEBGL_lose_context')?.loseContext(); } };
}
