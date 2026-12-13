# usage: python3 check_osr.py replay.osr map.osu  -> how often key presses land on objects
import sys,struct,lzma,re,statistics
b=open(sys.argv[1],'rb').read(); p=0
def rd(f,n):
    global p; v=struct.unpack(f,b[p:p+n])[0]; p+=n; return v
def s():
    global p
    if b[p]==0: p+=1; return ''
    p+=1; n=0; sh=0
    while True:
        c=b[p]; p+=1; n|=(c&0x7f)<<sh; sh+=7
        if c<0x80: break
    v=b[p:p+n].decode(); p+=n; return v
rd('<b',1); rd('<i',4); s(); s(); s()
for _ in range(6): rd('<h',2)
rd('<i',4); rd('<h',2); rd('<b',1); mods=rd('<i',4); s(); rd('<q',8); n=rd('<i',4)
fr=lzma.decompress(b[p:p+n]).decode().strip(',').split(',')
t=0; frames=[]
for f in fr:
    w,x,y,k=f.split('|'); w=int(float(w))
    if w==-12345: continue
    t+=w; frames.append((t,float(x),float(y),int(float(k))))
press=[]; prev=0
for (t,x,y,k) in frames:
    if (k & ~prev) & 3 or (k & ~prev) & 12: press.append((t,x,y))
    prev=k
osu=open(sys.argv[2],encoding='utf8').read()
cs=float(re.search(r'CircleSize:([\d.]+)',osu).group(1)); rad=54.4-4.48*cs
objs=[(int(l.split(',')[2]),float(l.split(',')[0]),float(l.split(',')[1]),int(l.split(',')[3])) for l in osu.split('[HitObjects]')[1].strip().splitlines()]
if mods&16: objs=[(t,x,384-y,ty) for (t,x,y,ty) in objs]
ds=[]; on=0; tot=0
for (ot,ox,oy,ty) in objs:
    if ty&8: continue
    cand=[q for q in press if abs(q[0]-ot)<=120]
    if not cand: continue
    tot+=1
    best=min(((q[1]-ox)**2+(q[2]-oy)**2)**.5 for q in cand)
    ds.append(best); on+= best<=rad
ds.sort()
print('frames',len(frames),'presses',len(press),'objs w/ press',tot,'on-circle',on,'(%.1f%%)'%(100*on/max(tot,1)),'median dist',round(statistics.median(ds),1),'radius',round(rad,1))
