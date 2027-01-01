import numpy as np, pandas as pd, time, sys
import os; B=os.environ['FLYWIRE_DIR'].rstrip('/')+'/'
con=pd.read_parquet(B+'Drosophila_brain_model/Connectivity_783.parquet')
comp=pd.read_csv(B+'Drosophila_brain_model/Completeness_783.csv',index_col=0)
ids=comp.index.values; N=len(ids)
ann=pd.read_csv(B+'neuroplasticfly/data/ext/Supplemental_file1_neuron_annotations.tsv',sep='\t',low_memory=False).drop_duplicates('root_id').set_index('root_id').reindex(ids)
S=lambda c: np.array([str(x) for x in ann[c].fillna('')]); ct=S('cell_type'); side=S('side')
hb=S('hemibrain_type')
sub=S('cell_sub_class'); sc=S('super_class')
pre=con['Presynaptic_Index'].values; post=con['Postsynaptic_Index'].values; w=con['Excitatory x Connectivity'].values.astype(np.float32)
o=np.argsort(pre,kind='stable'); pre,post,w=pre[o],post[o],w[o]
ptr=np.searchsorted(pre,np.arange(N+1))
def sel(types,s=None):
    m=np.isin(ct,types)|np.isin(hb,types)
    if s: m&=(side==s)
    return np.where(m)[0]
def run(drive,ms=500,seed=0):
    rng=np.random.default_rng(seed); v=np.full(N,-52.,np.float32); g=np.zeros(N,np.float32); ref=np.zeros(N,np.int16)
    dt=.1; W=.275; D_=18; buf=[np.empty(0,int)]*D_; cnt=np.zeros(N,np.int32); steps=int(ms/dt); tot=0
    idx=np.concatenate([d[0] for d in drive]); p=np.concatenate([np.full(len(d[0]),d[1]*dt/1000) for d in drive])
    eg=np.exp(-dt/5)
    for t in range(steps):
        act=ref<=0
        v=np.where(act,v+dt*(g-(v+52))/20,v); g*=eg
        s=np.where((v>-45)&act)[0]
        v[s]=-52; g[s]=0; ref-=1; ref[s]=22
        cnt[s]+=1; tot+=len(s)
        b=buf[t%D_]; buf[t%D_]=s
        if len(b):
            e=np.concatenate([np.arange(ptr[i],ptr[i+1]) for i in b])
            np.add.at(g,post[e],w[e]*W)
        k=idx[rng.random(len(idx))<p]; v[k]+=W*250
    return cnt/(ms/1000),tot
READ={'DNp01 escape jump':['DNp01'],'DNp02':['DNp02'],'DNp04':['DNp04'],'DNp11':['DNp11'],'DNa01 steer':['DNa01'],'DNa02 steer':['DNa02'],'DNp09 walk/pursue':['DNp09'],'MDN back up':['MDN','DNp50'],'DNp10 land':['DNp10'],'DNb02':['DNb02'],'oDN1/DNg97':['oDN1','DNg97']}
if __name__=='__main__':
    print('N',N,'edges',len(w)); 
    for k,t in READ.items(): print(k,{s:len(sel(t,s)) for s in('left','right')})
    from collections import Counter
    for t in ['LC4','LPLC2','LC6','LPLC1','LC9','LC10a','LC10','LC11','LC16','LC17','HSN','HSE','HSS','T4a','R1-6','LT','DNg']: print(t,{s:len(sel([t],s)) for s in('left','right')},end='; ')
    print()
    sug=np.where(np.char.find(sub.astype(str),'sugar')>=0)[0]; bit=np.where(sub=='bitter')[0]
    mn9=[i for i in range(N) if 'MN9' in (ct[i],hb[i])]
    print('sugar',len(sug),'bitter',len(bit),'MN9',len(mn9))
    dn=np.where(sc=='descending')[0]; print('descending',len(dn))
    C={'none':[]}
    for t in ['LC4','LPLC2','LC6','LPLC1','LC9','LC10a','LC11','LC16','LC17']:
        for s in('left','right'): C[f'{t} {s}']=[(sel([t],s),100)]
    C['loom LC4+LPLC2 left']=[(sel(['LC4','LPLC2'],'left'),100)]
    C['loom LC4+LPLC2 right']=[(sel(['LC4','LPLC2'],'right'),100)]
    C['sugar']=[(sug,150)]; C['bitter']=[(bit,150)]
    C['R1-6 left']=[(sel(['R1-6'],'left'),100)]
    C['T4/T5 left']=[(sel(['T4a','T4b','T4c','T4d','T5a','T5b','T5c','T5d'],'left'),60)]
    for n,dr in C.items():
        if n=='none' or not len(dr[0][0]): print(n,'-- no cells'); continue
        t0=time.time(); r,tot=run(dr)
        out=[]
        for k,t in READ.items():
            l=r[sel(t,'left')]; q=r[sel(t,'right')]
            a=l.mean() if len(l) else -1; b=q.mean() if len(q) else -1
            if a>0.5 or b>0.5: out.append(f'{k} L{a:.0f}/R{b:.0f}')
        top=dn[np.argsort(-r[dn])[:8]]
        print(f'{n:22s} n={len(dr[0][0]):4d} active={int((r>1).sum()):6d} {time.time()-t0:4.0f}s | '+'; '.join(out)+(f'; MN9 {r[mn9].mean():.0f}' if mn9 and r[mn9].mean()>.5 else '')+' || top DN: '+', '.join(f'{ct[i]}{side[i][:1]}:{r[i]:.0f}' for i in top if r[i]>1),flush=True)
