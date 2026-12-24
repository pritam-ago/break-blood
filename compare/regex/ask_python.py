import re,sys,json,glob
n=ok=0
for f in glob.glob('o?.txt'):
    L=open(f).read().split('\n')
    for i,l in enumerate(L):
        if not l.startswith('captures "'): continue
        try:
            d=json.JSONDecoder(); s=l[9:]; p,e=d.raw_decode(s); t,_=d.raw_decode(s[e:].split(' on ',1)[1])
        except Exception as x: print('skip',x); continue
        p=p.replace(r'\z',r'\Z'); 
        try: m=re.compile(p).search(t)
        except Exception as x: print('skip',x,p[:50]); continue
        w=''.join('x,' if m.start(k)<0 else '%d-%d,'%m.span(k) for k in range(m.re.groups+1)) if m else ''
        b=L[i+2].split()[1:]; g=L[i+1].split()[1:]; n+=1
        print('blood' if [w]==b else 'go' if [w]==g else 'neither', w,b,g)
