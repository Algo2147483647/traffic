import json,math,itertools
from pathlib import Path
c=json.loads(Path('example/Map3/road.json').read_text());ns={n['id']:n for n in c['intersections']};ws=[w for w in c['ways'] if ns[w['from']].get('interchange')=='STACK' and ns[w['to']].get('interchange')=='STACK']
def pts(w):return [(p['x'],p['y']) for p in w.get('points',[ns[w['from']]['position'],ns[w['to']]['position']])]
def cross(a,b):return a[0]*b[1]-a[1]*b[0]
def sub(a,b):return (a[0]-b[0],a[1]-b[1])
violations=[];count=0
for a,b in itertools.combinations(ws,2):
 if {a['from'],a['to']}&{b['from'],b['to']}:continue
 ap,bp=pts(a),pts(b);al=sum(math.dist(x,y) for x,y in zip(ap,ap[1:]));bl=sum(math.dist(x,y) for x,y in zip(bp,bp[1:]));aa=0
 for p,q in zip(ap,ap[1:]):
  bb=0
  for r,s in zip(bp,bp[1:]):
   u,v=sub(q,p),sub(s,r);den=cross(u,v)
   if abs(den)>1e-8:
    t=cross(sub(r,p),v)/den;k=cross(sub(r,p),u)/den
    if 0<t<1 and 0<k<1:
     count+=1
     def height(w,f):return ns[w['from']]['elevation']+(ns[w['to']]['elevation']-ns[w['from']]['elevation'])*f*f*(3-2*f)
     clearance=abs(height(a,(aa+t*math.dist(p,q))/al)-height(b,(bb+k*math.dist(r,s))/bl))
     if clearance<4.99:violations.append((a['id'],b['id'],clearance))
   bb+=math.dist(r,s)
  aa+=math.dist(p,q)
print('Crossings',count,'violations',violations)
assert not violations
