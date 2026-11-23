"""Conventional diamond: continuous grade-separated mainline and signalized ramp terminals."""
from .geometry import cubic

def build_diamond(city,nodes,node,way,pair,arm,direction,r,p,grid_step=500):
    dx,dy=direction;gid=f'D{arm}{r}';end=p['portal_m'];split=p['split_m'];offset=p['carriageway_offset_m'];terminal=p['terminal_offset_m'];height=p['elevation_m']
    def xy(u,v):return (dx*(r+u)-dy*v,dy*(r+u)+dx*v)
    def n(tag,u,v,z,flow=True):
        id=node(f'{gid}_{tag}',*xy(u,v),z,gid)
        if not flow:nodes[id]['traffic_control']={}
        return id
    def add(a,b,lanes,role,points=None):
        id=way(a,b,lanes,points);city['ways'][-1].update(role=role,trip_access=False,geometry='sampled')
        if role!='mainline':city['ways'][-1]['speed_limit']=40/3.6
        return id
    routes=[];ports={};terminals={};movements={}
    for sign in [1,-1]:
        label='outbound' if sign==1 else 'inbound'
        a=n(label+'_in',-sign*end,sign*offset,height);b=n(label+'_split',-sign*split,sign*offset,height)
        c=n(label+'_merge',sign*split,sign*offset,height);d=n(label+'_out',sign*end,sign*offset,height)
        main=[add(a,b,4,'mainline'),add(b,c,4,'mainline'),add(c,d,4,'mainline')]
        ports[label]=(a,d);routes.append(dict(origin=label,destination=label,turn='through',way_ids=main))
        t=n(label+'_terminal',0,sign*terminal,0,False);terminals[sign]=t
        exit=cubic((-sign*split,sign*offset),(-sign*(split-100),sign*offset),(-sign*80,sign*terminal),(0,sign*terminal),5)
        entry=cubic((0,sign*terminal),(sign*80,sign*terminal),(sign*(split-100),sign*offset),(sign*split,sign*offset),5)
        off=add(b,t,1,'exit_ramp',[xy(*q) for q in exit[1:-1]])
        on=add(t,c,1,'entry_ramp',[xy(*q) for q in entry[1:-1]])
        movements[sign]=([main[0],off],[on,main[2]])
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
    city['interchanges'].append(dict(id=gid,name=f'{arm} {r//1000} km diamond',type='diamond',center=dict(x=dx*r,y=dy*r),routes=routes))
    return ports
