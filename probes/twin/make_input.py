import struct,random,json,sys
B=sys.argv[1]; out=sys.argv[2]; R=random.Random(20270102)
rd=lambda f,c:[x[0] for x in struct.iter_unpack(c,open(f"{B}/{f}","rb").read())]
pptr=rd("pptr.bin","<I"); pm=rd("pmeta.bin","<Q"); dan=rd("dan.bin","<I")
kc=[i for i,p in enumerate(pptr) if p>>15]; tgt=sorted({m&0x3ffff for m in pm}); mem=sorted({(m>>18)&0x3ffff for m in pm})
print("cells with learnable links",len(kc),"targets",len(tgt),"memory cells",len(mem),"reward cells",len(dan))
pool=[k for k in kc if k not in set(dan)]; R.shuffle(pool)
G=[[] for _ in range(32)]; G[1]=dan[:6]; G[2]=dan[6:]
for g in range(3,32): G[g]=pool[(g-3)*130:(g-2)*130]
ro=[]
for c in tgt[:30]+dan+mem[:10]+[G[g][0] for g in range(3,15)]:
    if c not in ro and len(ro)<64: ro.append(c)
p=lambda hz:int(hz*1e-4*(1<<24))
T=[]; cur=None
for t in range(900):
    if t%8==0:
        cur=[0]*32
        for g in R.sample(range(3,32),3): cur[g]=p(R.choice([30,60,100]))
        if R.random()<.6: cur[1]=p(R.choice([40,80]))
        if R.random()<.5: cur[2]=p(R.choice([40,80]))
    T.append(dict(type="tick",inputs=cur,steps=500,learn=t%6==5,forget=t in(300,620),new_life=t in(0,450)))
json.dump(dict(connect=dict(type="connect",seed=77,groups=G,readout=ro),ticks=T),open(out,"w"))
