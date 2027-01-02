import json,socket,sys,time
inp,port,out,limit,learn=sys.argv[1],int(sys.argv[2]),sys.argv[3],float(sys.argv[4]),sys.argv[5]=="1"
D=json.load(open(inp))
def conn():
    for _ in range(300):
        try:
            s=socket.create_connection(("127.0.0.1",port),timeout=120); f=s.makefile("rw"); break
        except OSError: time.sleep(.1)
    f.write(json.dumps(D["connect"])+"\n"); f.flush(); r=json.loads(f.readline()); assert r["ok"],r; return s,f
s,f=conn(); t0=time.time(); o=open(out,"w"); d=[]
for i,t in enumerate(D["ticks"]):
    if i==200: f.close(); s.close(); time.sleep(.3); s,f=conn()
    if not learn: t=dict(t,learn=False)
    f.write(json.dumps(t)+"\n"); f.flush(); r=json.loads(f.readline()); assert r["ok"],r
    d.append(r.pop("duration_ms")); r.pop("late"); r.pop("late_ticks"); o.write(json.dumps(r,sort_keys=True)+"\n")
    if time.time()-t0>limit: break
d.sort(); print(out.split("/")[-1],"ticks",len(d),"median ms",round(d[len(d)//2],1),"worst",round(d[-1],1))
