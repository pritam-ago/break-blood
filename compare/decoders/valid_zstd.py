import zstandard,random,subprocess,sys,collections
R=random.Random(int(sys.argv[1])); C=[]
for _ in range(int(sys.argv[2])):
    n=R.choice([200,300,600,1200,3000]); a=R.choice([b'abc',b'abcd',b'abcdefgh',bytes(range(60,100))])
    b=bytes(R.choice(a) for _ in range(n)); l=R.choice([1,3,9,19])
    C.append((l,a,b,zstandard.ZstdCompressor(level=l,write_checksum=R.random()<.5).compress(b)))
def go(C):
    r=subprocess.run(['./x'],input=b''.join(b'S'+len(p).to_bytes(3,'little')+p for *_,p in C),capture_output=True); return r.stdout.decode().split('\x1e')
o=go(C); bad=collections.Counter(); n=0; small=None
for (l,a,b,p),x in zip(C,o):
    if x!=b.hex(): n+=1; bad[l,len(a),x[:1]=='E']+=1; small=min(small or (1e9,),(len(b),l,b,p.hex()))
print(len(C),n,dict(bad)); print(small)
