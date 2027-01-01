# Integer card model, counting per 0.1 ms step: neurons that change, could fire, get input, spike.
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
buf=[np.empty(0,int)]*18; R=[]; last=np.full(N,-10**6); hits={10:[],100:[],500:[]}; fired=np.zeros(N,bool)
for t in range(3000):
    b=buf[t%18]; u=np.empty(0,int); ne=0
    if len(b):
        e=np.concatenate([np.arange(P.ptr[i],P.ptr[i+1]) for i in b]); ne=len(e)
        g+=np.bincount(P.post[e],w[e],minlength=N).astype(np.int64); u=np.unique(P.post[e])
    act=r==0
    vn=np.where(act,v+(((g<<4)-v)*gain+32768>>16),v); gn=g*dec+32768>>16
    s=(vn>vth)&act&~stim; s|=rng.random(N)<prob
    hot=(np.maximum(v,g<<4)>vth)&~stim
    vn[s]=0; gn[s]=0; moving=(vn!=v)|(gn!=g)|(r>0)|s
    if t>=1000:
        for k in hits: hits[k].append(((t-last[u])<=k).mean() if len(u) else np.nan)
        R.append((s.sum(),ne,len(u),hot.sum(),moving.sum(),(hot|np.isin(np.arange(N),u)).sum() if t%50==0 else np.nan,
                  (t-last<=100).sum(),(t-last<=500).sum())); fired|=s
    last[u]=t; v,g=vn,gn; r=np.where(s,21,np.maximum(r-1,0)).astype(np.int8); buf[t%18]=np.flatnonzero(s)
R=np.array(R,float); m=np.nanmean(R,0); q=np.nanpercentile(R,99,axis=0)
print(f"{name:28s} fired_in_200ms={fired.sum():6d} | mean/p99 per step: spikes {m[0]:.0f}/{q[0]:.0f} links {m[1]:.0f}/{q[1]:.0f} get_input {m[2]:.0f}/{q[2]:.0f} could_fire {m[3]:.0f}/{q[3]:.0f} changing {m[4]:.0f}/{q[4]:.0f} could_fire_or_input {m[5]:.0f}/{q[5]:.0f} | touched in 10ms {m[6]:.0f} 50ms {m[7]:.0f} | input lands on recently touched 1ms {np.nanmean(hits[10]):.2f} 10ms {np.nanmean(hits[100]):.2f} 50ms {np.nanmean(hits[500]):.2f}")
