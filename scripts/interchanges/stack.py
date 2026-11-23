"""Four-level directional stack with independent left turns and no loop weaving."""
import math
from .geometry import cubic, rotate

def build_stack(city,nodes,node,way,p):
    portal=p['portal_m'];s=p['turn_station_m'];right=p['right_station_m'];o=p['carriageway_offset_m'];step=p['sample_spacing_m'];deck=p['deck_spacing_m']
    directions=[];ports={};arrivals=['W','N','E','S'];departures=['E','S','W','N']
    def add(a,b,lanes,role,points=None):
        id=way(a,b,lanes,points=points)
        city['ways'][-1].update(role=role,trip_access=False,geometry='sampled')
        if role!='mainline':city['ways'][-1]['speed_limit']=40/3.6
        return id
    for k in range(4):
        ang=k*math.pi/2
        def n(tag,x,y,z):return node(f'S{k}_{tag}',*rotate((x,y),ang),z,'STACK')
        a=n('in',-portal,o,deck);b=n('out',portal,o,deck)
        h=deck*(1+k%2)
        start=n('through_in',-s,o,h);end=n('through_out',s,o,h)
        path=[add(a,start,4,'mainline'),add(start,end,4,'mainline'),add(end,b,4,'mainline')]
        directions.append((a,b,path));ports[arrivals[k]]=[a,None]
    for k,(a,b,path) in enumerate(directions):ports[departures[k]][1]=b
    routes=[]
    for k,(a,b,through) in enumerate(directions):
        routes.append(dict(origin=arrivals[k],destination=departures[k],turn='through',way_ids=through))
        for turn,target,station,z in [('left',(k-1)%4,s,deck*(3+k%2)),('right',(k+1)%4,right,deck)]:
            angle=k*math.pi/2;sign=-1 if turn=='left' else 1
            offset=80 if turn=='left' else 40
            start=(-station,offset);end=(offset if sign<0 else -offset,sign*station)
            curve=cubic(start,(-station*.35,offset),(end[0],sign*station*.35),end,step)
            u=node(f'S{k}_{turn}_in',*rotate(start,angle),z,'STACK')
            v=node(f'S{k}_{turn}_out',*rotate(end,angle),z,'STACK')
            entry=cubic((-portal,o),(-portal+150,o),(-station-100,offset),start,step)
            out=(o if sign<0 else -o,sign*portal)
            exit=cubic(end,(end[0],end[1]+sign*100),(out[0],out[1]-sign*150),out,step)
            route=[add(a,u,1,'semi_direct_ramp',[rotate(q,angle) for q in entry[1:-1]]),add(u,v,1,'semi_direct_ramp',[rotate(q,angle) for q in curve[1:-1]]),add(v,directions[target][1],1,'semi_direct_ramp',[rotate(q,angle) for q in exit[1:-1]])]
            routes.append(dict(origin=arrivals[k],destination=departures[target],turn=turn,way_ids=route))
    city['interchanges'].append(dict(id='STACK',name='Central directional stack',type='stack',center=dict(x=0,y=0),routes=routes))
    return ports
