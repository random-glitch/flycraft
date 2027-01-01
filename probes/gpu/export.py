# Write the fly wiring and a stimulus for scale.cu, plus the integer model's spike counts to check it against.
import os, sys, numpy as np
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
import probe as P
S=P.sel; N=P.N; out=sys.argv[1]
sets={'sug':np.where(np.char.find(P.sub,'sugar')>=0)[0],'orn':np.where(np.char.startswith(P.ct,'ORN_'))[0],
 'WL':S(['LC9'],'left'),'WR':S(['LC9'],'right'),'eye':S(['T4a','T4b','T4c','T4d','T5a','T5b','T5c','T5d'])}
P.ptr.astype(np.uint32).tofile(out+'/ptr.bin'); P.post.astype(np.int32).tofile(out+'/post.bin')
assert np.abs(P.w).max()<32768; P.w.astype(np.int16).tofile(out+'/w.bin')
gain=round((1-np.exp(-.1/20))*65536); dec=round(np.exp(-.1/5)*65536); vth=round(7/.275*4096); W=P.w.astype(np.int64)<<8
print('gain',gain,'dec',dec,'vth',vth,'N',N,'E',len(W))
def rnd(step):
    x=(np.arange(N,dtype=np.uint64)*0x9E3779B1+step*0x85EBCA77)&0xffffffff
    x^=x>>np.uint64(16); x=x*0x85EBCA6B&0xffffffff; x^=x>>np.uint64(13); x=x*0xC2B2AE35&0xffffffff; return x^(x>>np.uint64(16))
for name,spec in (('quiet','WL:60+WR:40'),('busy','WL:60+WR:40+orn:20+eye:30+sug:100')):
    pr=np.zeros(N)
    for tok in spec.split('+'):
        k,h=tok.split(':'); pr[sets[k]]=float(h)*1e-4
    p=(pr*2**32).astype(np.uint32); p.tofile(f'{out}/{name}.p'); stim=p>0
    v=np.zeros(N,np.int64); g=v.copy(); r=v.copy(); buf=[np.empty(0,int)]*18; cnt=np.zeros(N,np.int32)
    for t in range(1800):
        b=buf[t%18]
        if len(b):
            e=np.concatenate([np.arange(P.ptr[i],P.ptr[i+1]) for i in b]); g+=np.bincount(P.post[e],W[e],minlength=N).astype(np.int64)
        act=r==0; v=np.where(act,v+(((g<<4)-v)*gain+32768>>16),v); g=g*dec+32768>>16
        s=((v>vth)&act&~stim)|(rnd(t)<p); v[s]=0; g[s]=0; r=np.where(s,21,np.maximum(r-1,0)); cnt+=s; buf[t%18]=np.flatnonzero(s)
    cnt.tofile(f'{out}/{name}.ref'); print(name,'ref spikes',cnt.sum())
