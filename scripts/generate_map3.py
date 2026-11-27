"""Generate Map 3 facilities from JSON scenario parameters and existing materials."""
import copy,json,math,itertools
from pathlib import Path
import os
from interchange_bridge import build_stack
from interchange_bridge import build_diamond
from interchange_bridge import compile_flow_connections
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'example/Map3'
DEST=Path(os.environ.get('TRAFFIC_GENERATED_OUTPUT',str(OUT)));DEST.mkdir(parents=True,exist_ok=True)

def read(path):return json.loads(path.read_text(encoding='utf-8-sig'))
def write(name,value):(DEST/name).write_text(json.dumps(value,indent=2)+'\n',encoding='utf-8')
p=read(OUT/'generation.json');E=p['road_extent_m'];step=p['grid_step_m'];nodes={}
city=read(OUT/p['road_material']);city.update(name='Metropolitan Lattice and Directional Stack',description='Elevated directional stack, hierarchical road grid and triangular metro interchange lattice.',intersections=[],ways=[],interchanges=[],bounds=dict(min_x=-11000,min_y=-9500,max_x=11000,max_y=9500))
def node(id,x,y,z=0,group=''):
    n=dict(id=id,name=id,position=dict(x=x,y=y),elevation=z,layer=int(z/5),interchange=group)
    if group:n['traffic_control']={'mode':'flow'}
    nodes[id]=n;city['intersections'].append(n);return id
def way(a,b,lanes=1,points=None):
    z1=nodes[a]['elevation'];z2=nodes[b]['elevation'];w=dict(id=a+'__'+b,name=a+' to '+b,**{'from':a,'to':b},lanes=lanes,lane_width=p['lane_width_m'],speed_limit=p['speed_limit_kmh']/3.6,road_class='arterial' if lanes==4 else 'local',structure='ramp' if z1!=z2 else 'bridge' if z1 else 'ground')
    if z1 or z2:w['trip_access']=False
    if points:w['points']=[nodes[a]['position']]+[dict(x=x,y=y) for x,y in points]+[nodes[b]['position']]
    city['ways'].append(w);return w['id']
def pair(a,b,n,points=None):way(a,b,n,points);way(b,a,n,list(reversed(points)) if points else None)
ports=build_stack(city,nodes,node,way,p['stack'])
for x in range(-E,E+1,step):
 for y in range(-E,E+1,step):
  if x or y:node(f'G{x}_{y}',x,y)
for x in range(-E,E+1,step):
 for y in range(-E,E+1,step):
  for dx,dy in [(step,0),(0,step)]:
   if x+dx>E or y+dy>E or (dy and x==0) or (dx and y==0):continue
   coordinate=y if dx else x
   lanes=next(t['lanes_per_direction'] for t in p['road_tiers'] if coordinate%t['spacing_m']==0)
   pair(f'G{x}_{y}',f'G{x+dx}_{y+dy}',lanes)
for arm,direction in dict(E=(1,0),S=(0,1),W=(-1,0),N=(0,-1)).items():
 previous=(ports[arm][0],ports[arm][1])
 for r in range(2000,E+1,2000):
  diamond=build_diamond(city,nodes,node,way,pair,arm,direction,r,p['diamond'],step)
  way(previous[1],diamond['outbound'][0],4)
  way(diamond['inbound'][1],previous[0],4)
  for w in city['ways'][-2:]:w.update(role='mainline',trip_access=False)
  previous=(diamond['inbound'][0],diamond['outbound'][1])
compile_flow_connections(city)
write('road.json',city)
# Triangular close packing: each finite hexagonal lattice node belongs to all three line families.
m=read(OUT/p['metro_material']);m['lines']=[];m['transfers']=[];R=p['metro_radius_m'];N=p['metro_hex_rings'];half=m['track_spacing_m']/2
points={(q,r):(2*R*(q+r/2),math.sqrt(3)*R*r) for q in range(-N,N+1) for r in range(-N,N+1) if abs(q+r)<=N};members={key:[] for key in points}
template=read(OUT/p['metro_material'])['lines'][0]
# Reuse the physically sampled terminal loops, stretching only the straight central corridor.
old=template['stations'];ox,oy=old[len(old)//2]['x'],old[len(old)//2]['y'];vx,vy=old[-1]['x']-old[0]['x'],old[-1]['y']-old[0]['y'];length=math.hypot(vx,vy);vx/=length;vy/=length
local=[((a['x']-ox)*vx+(a['y']-oy)*vy,-(a['x']-ox)*vy+(a['y']-oy)*vx) for a in template['route']]
def chain(route):
 c=[0.0]
 for a,b in zip(route,route[1:]):c.append(c[-1]+math.hypot(a['x']-b['x'],a['y']-b['y']))
 return c
def locate(route,c,target):
 best=(float('inf'),0)
 for i,(a,b) in enumerate(zip(route,route[1:])):
  dx=b['x']-a['x'];dy=b['y']-a['y'];t=max(0,min(1,((target[0]-a['x'])*dx+(target[1]-a['y'])*dy)/(dx*dx+dy*dy)))
  dist=math.hypot(a['x']+t*dx-target[0],a['y']+t*dy-target[1])
  if dist<best[0]:best=dist,c[i]+t*math.hypot(dx,dy)
 return best[1]%c[-1]
for family,keyfun in enumerate([lambda q,r:r,lambda q,r:q,lambda q,r:q+r]):
 for index in range(-N,N+1):
  keys=sorted([k for k in points if keyfun(*k)==index],key=lambda k:points[k]);stations=[points[k] for k in keys];a,b=stations[0],stations[-1];L=math.dist(a,b);ux=(b[0]-a[0])/L;uy=(b[1]-a[1])/L;cx=(a[0]+b[0])/2;cy=(a[1]+b[1])/2
  route=[]
  for along,side in local:
   transformed=along*L/length if abs(along)<=length/2 else math.copysign(L/2+abs(along)-length/2,along)
   route.append(dict(x=cx+transformed*ux-side*uy,y=cy+transformed*uy+side*ux))
  c=chain(route);id=len(m['lines']);stops=[[locate(route,c,(x-uy*half,y+ux*half)),locate(route,c,(x+uy*half,y-ux*half))] for x,y in stations]
  m['lines'].append(dict(id=id,name=f'{["East-West","Northeast","Northwest"][family]} {index+N+1}',elevation_m=p['metro_elevations_m'][family],stations=[dict(x=x,y=y) for x,y in stations],route=route,stop_chainages=stops,crossing_station=-1,loop_speed_kmh=30))
  for j,k in enumerate(keys):members[k].append([id,j])
for k,entries in members.items():
 for a,b in itertools.combinations(entries,2):m['transfers'].append(dict(id=f'T{len(m["transfers"])}',name=f'Exchange {k[0]}, {k[1]}',a=a,b=b,seconds=p['transfer_seconds']))
write('metro.json',m)
base=read(OUT/p['radio_material']);rad=p['radio_radius_m'];B=p['radio_extent_m'];sites=[]
for row in range(-math.ceil(B/(math.sqrt(3)*rad)),math.ceil(B/(math.sqrt(3)*rad))+1):
 for col in range(-math.ceil(B/(2*rad))-abs(row)//2-1,math.ceil(B/(2*rad))+abs(row)//2+2):
  x=2*rad*(col+row/2);y=math.sqrt(3)*rad*row
  if abs(x)>B or abs(y)>B:continue
  id=f'BS{len(sites)+1:04}';sites.append(dict(id=id,name=f'Lattice {col}, {row}',position_m=dict(x=x,y=y,z=0),mast_height_m=base['mast_height_m'],coverage_radius_m=rad,sectors=[dict(copy.deepcopy(base['sector_template']),id=f'{id}-S{i+1}',azimuth_deg=az) for i,az in enumerate(base['sector_azimuths_deg'])]))
radio={k:base[k] for k in ['schema_version','coordinate_system','profile','traffic']};radio.update(deployment=dict(pattern='circle-close-packed',radius_m=rad,origin_m=dict(x=0,y=0,z=0),min_x_m=-B,min_y_m=-B,max_x_m=B,max_y_m=B),sites=sites);write('communications.json',radio)
write('preset.json',dict(id='preset-3',road='road.json',metro='metro.json',communications='communications.json'))
print(f'Map 3: {len(nodes)} road nodes, {len(city["ways"])} ways, {len(points)} transfer stations, {len(m["lines"])} lines, {len(sites)} sites')
