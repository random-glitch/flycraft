# eln8 wiring, plus the direct test: does erasing KC->approach-MBON synapses ("learned") change behaviour?
import sys, json, numpy as np, probe as P
S=P.sel; name=sys.argv[1]
cc=P.S('cell_class'); nt=P.S('known_nt')
P.w=P.w.copy()
eln=np.where((cc=='ALLN')&(nt=='acetylcholine'))[0]; assert len(eln)==44
P.w[np.isin(P.pre,eln)]*=-1
P.w[(cc[P.pre]=='ALPN')&(cc[P.post]=='Kenyon_Cell')]*=8
C=json.load(open(P.B+'neuroplasticfly/learn/compartments.json'))['mbon']
app=np.where(np.isin(P.ct,[k for k,x in C.items() if x['valence']=='approach']))[0]
avo=np.where(np.isin(P.ct,[k for k,x in C.items() if x['valence']=='avoid']))[0]
toks=name.split('+')
if 'LEARNT' in toks: P.w[(cc[P.pre]=='Kenyon_Cell')&np.isin(P.post,app)]=0; toks.remove('LEARNT')
sug=np.where(np.char.find(P.sub,'sugar')>=0)[0]; bit=np.where(P.sub=='bitter')[0]
MN=[int(np.where(P.ids==i)[0][0]) for i in (720575940660219265,720575940618238523)]
ovi=np.where(np.char.startswith(P.ct,'oviDN')|np.char.startswith(P.hb,'oviDN'))[0]
D=[]
for tok in toks:
    k,hz=tok.split(':'); hz=float(hz)
    idx={'sug':sug,'bit':bit,'TL':S(['LC10a'],'left'),'TR':S(['LC10a'],'right'),'WB':S(['LC9']),'XL':S(['LC4','LPLC2'],'left'),
         'DC2':S(['ORN_DC2']),'D':S(['ORN_D'])}[k]
    assert len(idx),k; D.append((idx,hz))
rs=[P.run(D,300,s)[0] for s in range(4)]
T=['DNa02','DNae002','DNa01']
st=lambda r:r[S(T,'left')].mean()-r[S(T,'right')].mean()
f=lambda g:[int(round(g(r))) for r in rs]
print(f"{name:26s} active={int((np.mean(rs,0)>1).sum()):6d} MN9={f(lambda r:r[MN].mean())} turn={f(st)} walk={f(lambda r:r[S(['DNp09','DNg100','DNg97'])].mean())} esc={f(lambda r:r[S(['DNp01'])].mean())} appMBON={f(lambda r:r[app].mean())} avoMBON={f(lambda r:r[avo].mean())} oviDN(n={len(ovi)})={f(lambda r:r[ovi].mean())} allDN={f(lambda r:r[P.sc=='descending'].sum())}")
