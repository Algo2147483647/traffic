"""Offline city assembly adapter. All interchange algorithms execute in Go."""
import atexit
import json
import math
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
_runtime = None
_executable = None

def call_go(value, *args):
    global _runtime, _executable
    if _executable is None:
        _runtime = tempfile.TemporaryDirectory(prefix="traffic-interchange-")
        atexit.register(_runtime.cleanup)
        _executable = Path(_runtime.name) / ("interchange.exe" if os.name == "nt" else "interchange")
        subprocess.run(["go", "build", "-o", str(_executable), "./cmd/interchange"], cwd=ROOT, check=True)
    result = subprocess.run([str(_executable), *args], input=json.dumps(value), text=True,
                            encoding="utf-8", capture_output=True, check=True, timeout=30)
    return json.loads(result.stdout)

def generate(kind, identity, center, params, direction=(0, 0)):
    return call_go(dict(type=kind, id=identity, center=dict(zip(("x", "y"), center)),
                        direction=dict(zip(("x", "y"), direction)), parameters=params))

def install(result, city, nodes, node, way, legacy=False):
    for item in result["nodes"]:
        p=item["position"]
        if legacy:
            node(item["id"],p["x"],p["y"],item.get("layer",0),item["interchange"],True)
        else:
            node(item["id"],p["x"],p["y"],item.get("elevation",0),item["interchange"])
            if item.get("traffic_control",{}).get("mode")!="flow":nodes[item["id"]]["traffic_control"]={}
    for item in result["ways"]:
        points=[(p["x"],p["y"]) for p in item.get("points",[])[1:-1]] or None
        if legacy:way(item["from"],item["to"],item["lanes"],item["structure"],points)
        else:way(item["from"],item["to"],item["lanes"],points=points)
        city["ways"][-1].update({key:item[key] for key in ("role","geometry","trip_access","speed_limit")})
    city.setdefault("interchanges",[]).append(result["interchange"])

def compile_flow_connections(city):
    # Only copy controls back: retain Python-owned metadata and map materials.
    for item in call_go(city,"-connections"):
        if item.get("interchange") and item.get("traffic_control",{}).get("mode")=="flow":
            next(n for n in city["intersections"] if n["id"]==item["id"])["traffic_control"]=item["traffic_control"]

def build_cloverleaf(city,nodes,node,way,profile,center):
    result=generate("cloverleaf","C",center,profile)
    install(result,city,nodes,node,way,True)
    arrivals,departures=["W","N","E","S"],["E","S","W","N"]
    return {arm:(f"C_D{arrivals.index(arm)}_in",f"C_D{departures.index(arm)}_out") for arm in arrivals}

def build_trumpet(city,nodes,node,way,prefix,center,angle,profile,deck_height=5,lane_width=3.75):
    params=dict(profile,rotation_radians=angle,deck_height=deck_height,lane_width=lane_width)
    result=generate("trumpet",prefix,center,params)
    install(result,city,nodes,node,way,True)
    return {arm:(prefix+"_"+arm+"_in",prefix+"_"+arm+"_out") for arm in ("W","E","S")}

def build_stack(city,nodes,node,way,p):
    result=generate("stack","STACK",(0,0),dict(p,lane_width_m=3.5,speed_limit_kmh=60))
    install(result,city,nodes,node,way)
    arrivals,departures=["W","N","E","S"],["E","S","W","N"]
    return {arm:(f"S{arrivals.index(arm)}_in",f"S{departures.index(arm)}_out") for arm in arrivals}

def build_diamond(city,nodes,node,way,pair,arm,direction,r,p,grid_step=500):
    dx,dy=direction;gid=f'D{arm}{r}'
    def xy(u,v):return (dx*(r+u)-dy*v,dy*(r+u)+dx*v)
    result=generate("diamond",gid,xy(0,0),dict(p,lane_width_m=3.5,speed_limit_kmh=60),direction)
    install(result,city,nodes,node,way)
    routes=[route for route in result["interchange"]["routes"] if route["turn"]=="through"]
    ports={label:(gid+"_"+label+"_in",gid+"_"+label+"_out") for label in ("outbound","inbound")}
    terminals={sign:gid+"_"+label+"_terminal" for sign,label in [(1,"outbound"),(-1,"inbound")]}
    movements={}
    for sign,label in [(1,"outbound"),(-1,"inbound")]:
        exit=next(route["way_ids"] for route in result["interchange"]["routes"] if route["turn"]=="exit" and route["origin"]==label)
        entry=next(route["way_ids"] for route in result["interchange"]["routes"] if route["turn"]=="entry" and route["destination"]==label)
        movements[sign]=(exit,entry)
    # Replace the ground crossroad exactly at its axis crossing; terminals lie on it.
    center=f'G{dx*r}_{dy*r}'
    for sign in [1,-1]:
        x,y=xy(0,sign*grid_step);ground=f'G{x}_{y}'
        city['ways'][:]=[w for w in city['ways'] if {w['from'],w['to']}!={center,ground}]
        pair(ground,terminals[sign],4)
    pair(terminals[-1],terminals[1],4)
    del nodes[center]
    city['intersections'][:]=[n for n in city['intersections'] if n['id']!=center]
    def edge(a,b):return a+'__'+b
    for side in [1,-1]:
        x,y=xy(0,side*grid_step);ground=f'G{x}_{y}';label='crossroad '+str(side)
        other=terminals[-side];own=terminals[side]
        x2,y2=xy(0,-side*grid_step);opposite=f'G{x2}_{y2}'
        routes.append(dict(origin=label,destination='crossroad '+str(-side),turn='through',way_ids=[edge(ground,own),edge(own,other),edge(other,opposite)]))
        for sign in [1,-1]:
            t=terminals[sign];across=[] if side==sign else [edge(t,own)]
            toMain=[] if side==sign else [edge(own,t)]
            routes.append(dict(origin='outbound' if sign==1 else 'inbound',destination=label,turn='exit',way_ids=movements[sign][0]+across+[edge(own,ground)]))
            routes.append(dict(origin=label,destination='outbound' if sign==1 else 'inbound',turn='entry',way_ids=[edge(ground,own)]+toMain+movements[sign][1]))
    city['interchanges'][-1].update(name=f'{arm} {r//1000} km diamond',routes=routes)
    return ports
