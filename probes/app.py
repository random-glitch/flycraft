import sys, json, numpy as np, probe as P
S=P.sel; name=sys.argv[1]; D=[]
C=json.load(open(P.B+'neuroplasticfly/learn/compartments.json'))['mbon']
ty=lambda v: np.where(np.isin(P.ct,[k for k,x in C.items() if x['valence']==v]))[0]
sug=np.where(np.char.find(P.sub,'sugar')>=0)[0]; bit=np.where(P.sub=='bitter')[0]
MN=[int(np.where(P.ids==i)[0][0]) for i in (720575940660219265,720575940618238523)]
orn=np.where(np.char.startswith(P.ct,'ORN_'))[0]
for tok in name.split('+'):
    k,hz=tok.split(':'); hz=float(hz)
    idx={'sug':sug,'bit':bit,'TL':S(['LC10a'],'left'),'TR':S(['LC10a'],'right'),'WL':S(['LC9'],'left'),'WR':S(['LC9'],'right'),
         'XL':S(['LC4','LPLC2'],'left'),'app':ty('approach'),'avo':ty('avoid'),'orn':orn}[k]
    if hz>0: D.append((idx,hz))
rs=[P.run(D,300,s)[0] for s in range(3)]
st=lambda r:(r[S(['DNa02','DNae002','DNa01'],'left')].mean()-r[S(['DNa02','DNae002','DNa01'],'right')].mean())
wk=lambda r:r[S(['DNp09','DNg100','DNg97'])].mean()
print(f"{name:24s} active={int((np.mean(rs,0)>1).sum()):6d}  MN9={[int(np.mean(r[MN])) for r in rs]}  turn(+left)={[int(st(r)) for r in rs]}  walk={[int(wk(r)) for r in rs]}  escape={[int(r[S(['DNp01'])].mean()) for r in rs]}")
