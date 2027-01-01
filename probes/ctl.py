import sys, numpy as np, probe as P
mode,stim=sys.argv[1],sys.argv[2]
if mode=='shuf':  # keep each neuron's out-degree, weights and signs; randomise targets
    P.post=np.random.default_rng(1).permutation(P.post)
if mode=='floor5': P.w=np.where(np.abs(P.w)>=5,P.w,0).astype(np.float32)
S=P.sel
D={'loomL':[(S(['LC4','LPLC2'],'left'),100)],'loomR':[(S(['LC4','LPLC2'],'right'),100)],
'targL':[(S(['LC10a'],'left'),100)],'targR':[(S(['LC10a'],'right'),100)],
'pursueR+targR':[(S(['LC9'],'right'),100),(S(['LC10a'],'right'),100)],
'targL+loomR':[(S(['LC10a'],'left'),100),(S(['LC4','LPLC2'],'right'),100)],
'targL+loomL':[(S(['LC10a'],'left'),100),(S(['LC4','LPLC2'],'left'),100)]}[stim]
res=[P.run(D,300,s) for s in range(3)]
r=np.mean([x[0] for x in res],0)
f=lambda t:'/'.join(f'{r[S([t],s)].mean():.0f}' for s in('left','right'))
print(f'{mode:7s}{stim:14s} active={int((r>1).sum()):6d} L/R Hz: '+'  '.join(f'{t} {f(t)}' for t in['DNp01','DNp04','DNp11','DNa01','DNa02','DNae002','DNp09','DNg100','DNg97','MDN']))
