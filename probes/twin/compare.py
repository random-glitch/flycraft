import json,sys
S=sys.argv[1]; L=lambda n:[json.loads(x) for x in open(f"{S}/{n}.jsonl")]
c,s,n=L("card"),L("sim"),L("nolearn"); m=min(len(c),len(s)); bad=[i for i in range(m) if c[i]!=s[i]]
print("compared",m,"mismatches",len(bad), "first",bad[:1]); 
if bad: i=bad[0]; print({k:(c[i][k],s[i][k]) for k in c[i] if c[i][k]!=s[i][k]})
print("spikes per tick: mean",sum(x["tick_spikes"] for x in s)//len(s),"max",max(x["tick_spikes"] for x in s),"| readout cells that fired",sum(any(x["counts"][j] for x in s) for j in range(len(s[0]["counts"]))),"of",len(s[0]["counts"]))
k=min(len(s),len(n)); df=[i for i in range(k) if s[i]["counts"]!=n[i]["counts"]]; print("ticks where learning changed the readout",len(df),"of",k,"first",df[:1])
