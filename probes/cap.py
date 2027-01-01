# How often a limited on-chip neuron set would miss, and the RAM time that costs. Scales the fly up in proportion.
import sys, numpy as np, probe as P
S=P.sel; N=P.N; name=sys.argv[1]
sug=np.where(np.char.find(P.sub,'sugar')>=0)[0]; orn=np.where(np.char.startswith(P.ct,'ORN_'))[0]
sets={'sug':sug,'orn':orn,'WL':S(['LC9'],'left'),'WR':S(['LC9'],'right'),'TL':S(['LC10a'],'left'),
      'XL':S(['LC4','LPLC2'],'left'),'eye':S(['T4a','T4b','T4c','T4d','T5a','T5b','T5c','T5d'])}
prob=np.zeros(N)
for tok in name.split('+'):
    k,hz=tok.split(':'); prob[sets[k]]=np.maximum(prob[sets[k]],float(hz)*1e-4)
stim=prob>0; rng=np.random.default_rng(1)
gain=round((1-np.exp(-.1/20))*65536); dec=round(np.exp(-.1/5)*65536); vth=round(7/.275*4096)
w=P.w.astype(np.int64)<<8; v=np.zeros(N,np.int64); g=v.copy(); r=np.zeros(N,np.int8)
buf=[np.empty(0,int)]*18; L=[]; U=[]; CAP=[int(N*f) for f in (.17,.33,.65)]; M={c:[] for c in CAP}; last=np.full(N,-10**6); hits={10:[],100:[],500:[]}; fired=np.zeros(N,bool)
for t in range(1400):
    b=buf[t%18]; u=np.empty(0,int); ne=0
    if len(b):
        e=np.concatenate([np.arange(P.ptr[i],P.ptr[i+1]) for i in b]); ne=len(e)
        g+=np.bincount(P.post[e],w[e],minlength=N).astype(np.int64); u=np.unique(P.post[e])
    act=r==0
    vn=np.where(act,v+(((g<<4)-v)*gain+32768>>16),v); gn=g*dec+32768>>16
    s=(vn>vth)&act&~stim; s|=rng.random(N)<prob
    hot=(np.maximum(v,g<<4)>vth)&~stim
    vn[s]=0; gn[s]=0; moving=(vn!=v)|(gn!=g)|(r>0)|s
    if t>=700 and t%4==0:
        for c in CAP:
            th=np.partition(last,N-c)[N-c]; M[c].append((last[u]<th).sum() if len(u) else 0)
        L.append(ne); U.append(len(u))
    last[u]=t; v,g=vn,gn; r=np.where(s,21,np.maximum(r-1,0)).astype(np.int8); buf[t%18]=np.flatnonzero(s)

n=lambda x:np.mean(x)
out=[]
for f,c,size in zip((.17,.33,.65),CAP,(1e6,515e3,262e3)):
    k=size/N; miss=n(M[c])*k; rw=2*miss/4550; links=n(L)*k*4/1e-4/1e9
    out.append(f"brain {size/1e3:.0f}k (170k on chip): miss {100*n(M[c])/max(n(U),1):.1f}% = {miss:.0f}/step, state RAM time {rw:.2f}x, links {links:.1f} GB/s = {links/8:.2f}x, total {rw+links/8:.2f}x of real time")
print(name,"\n   "+"\n   ".join(out))
