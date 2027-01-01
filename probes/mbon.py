import sys, json, numpy as np, probe as P
S=P.sel; stim,mb=sys.argv[1],sys.argv[2]
C=json.load(open(P.B+'neuroplasticfly/learn/compartments.json'))['mbon']
both=lambda t: np.concatenate([S(t,'left'),S(t,'right')])
ty=lambda v:[k for k,x in C.items() if x['valence']==v]
app,avo=both(ty('approach')),both(ty('avoid'))
D=[]
if stim=='targL': D.append((S(['LC10a'],'left'),100))
if stim=='walkR': D+= [(S(['LC9'],'right'),100),(S(['LC10a'],'right'),100)]
if mb in('app','bal'): D.append((app,40))
if mb in('avo','bal'): D.append((avo,40))
rs=[P.run(D,300,s)[0] for s in range(3)] if D else [P.run([(S(['LC10a'],'left'),0)],300,0)[0]]
r=np.mean(rs,0)
f=lambda t:'/'.join(f'{r[S([t],s)].mean():.0f}' for s in('left','right'))
dn=np.flatnonzero(P.sc=='descending') if hasattr(P,'sc') else np.array([],int)
top=dn[np.argsort(-r[dn])][:6] if len(dn) else []
print(f'{stim:6s}{mb:5s} nApp={len(app)} nAvo={len(avo)} active={int((r>1).sum()):6d} L/R Hz: '+'  '.join(f'{t} {f(t)}' for t in['DNp01','DNa01','DNa02','DNae002','DNp09','DNg100','DNg97','MDN'])+f' | sumDN={r[dn].sum():.0f} top: '+', '.join(f'{P.ct[i]}{P.side[i][0]}:{r[i]:.0f}' for i in top))
