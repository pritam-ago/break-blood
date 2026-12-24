import sys,random,subprocess,json,tomllib,zlib,lzma,brotli,zstandard,math,datetime,collections
R=random.Random(int(sys.argv[1])); N=int(sys.argv[2]); X=sys.argv[3]
def js(d):
    k=R.randrange(9 if d>0 else 6)
    if k==0: return R.choice(['true','false','null','{}','[]','""'])
    if k in(1,2):
        return R.choice([str(R.randrange(-10**R.randrange(1,25),10**R.randrange(1,25))),repr(R.uniform(-1,1)*10**R.randrange(-320,308)),'%d.%de%s%d'%(R.randrange(100),R.randrange(10**R.randrange(1,30)),R.choice(['','+','-']),R.randrange(330)),'-0','0.0','1E5','9007199254740993','18446744073709551616','0e0','5e-324','2.2250738585072011e-308','-0.0'])
    if k in(3,4,5): return json.dumps(st(),ensure_ascii=R.random()<.5)
    if k in(6,): return '['+R.choice([',',', ',' ,\n']).join(js(d-1) for _ in range(R.randrange(5)))+']'
    return '{'+','.join(json.dumps(st())+R.choice([':',' : '])+js(d-1) for _ in range(R.randrange(5)))+'}'
def st(): return ''.join(R.choice(['a','b','key','é','日','😀','"','\\','/','\n','\t','\x01','\x7f','\u2028',' ','#','\'','.','0']) for _ in range(R.randrange(8)))
def mut(b,p=.5):
    b=bytearray(b)
    if R.random()<p:
        for _ in range(R.randrange(1,3)):
            if not b: break
            i=R.randrange(len(b)); k=R.randrange(5)
            if k==0: b[i]^=1<<R.randrange(8)
            elif k==1: del b[i:i+R.randrange(1,4)]
            elif k==2: b[i:i]=R.choice([b'0',b'.',b'-',b'"',b'\\',b'\\u',b'\\ud83d',b'e',b',',b'}',b']',b'\n',b'\r',b'_',b'[',b'{',b"'''",b'"""',b'\xc0',b'\xff',b'\x00',b'#',b'=',b'+',b' '])
            elif k==3: del b[i:]
            else: j=R.randrange(len(b)); b[i:i]=b[j:j+R.randrange(1,12)]
    return bytes(b)
def tk(): return R.choice(['a','b','c','d1','x-y','"q r"',"'l'",'a.b','a.b.c','b.c','1','"é"','_z'])
def tv(d):
    k=R.randrange(12 if d>0 else 9)
    if k==0: return R.choice(['true','false','inf','-inf','+inf','nan','-nan','1979-05-27','07:32:00','1979-05-27T07:32:00Z','1979-05-27 07:32:00.123456-07:00'])
    if k in(1,2): return R.choice([str(R.randrange(-10**6,10**6)),'0x%X'%R.randrange(1<<40),'0o17','0b1101','1_000','+99','9223372036854775807','-9223372036854775808','0','-0','1_0_0'])
    if k in(3,4): return R.choice(['3.14','6.626e-34','1e06','-0.0','+1.5E+3','224_617.445_991',repr(R.uniform(-1,1)*10**R.randrange(-20,20)).replace('e-0','e-')])
    if k in(5,6): return json.dumps(st(),ensure_ascii=R.random()<.6).replace('\x7f','\\u007F')
    if k==7: return "'"+st().replace("'",'').replace('\n','').replace('\x01','').replace('\x7f','')+"'"
    if k==8: return R.choice(['"""\na\\\n   b"""',"'''\nx'y'''",'"""a""b"""','""""q""""','"\\U0001F600"','"z"'])
    if k in(9,10): return '['+R.choice([',',', ',' ,\n ',', # c\n']).join(tv(d-1) for _ in range(R.randrange(4)))+R.choice(['',',','\n'])+']'
    return '{'+', '.join(tk()+' = '+tv(d-1) for _ in range(R.randrange(4)))+'}'
def toml():
    s=''
    for _ in range(R.randrange(1,8)):
        k=R.randrange(6)
        if k==0: s+='['+tk()+']'
        elif k==1: s+='[['+tk()+']]'
        else: s+=tk()+R.choice([' = ','=','\t= '])+tv(2)
        s+=R.choice(['\n','\n','\r\n',' # c\n','\n\n'])
    return s
def blob():
    k=R.randrange(4); n=R.choice([0,1,5,40,300,3000])
    if k==0: return R.randbytes(n)
    if k==1: return bytes(R.choice(b'abc') for _ in range(n))
    if k==2: return (R.randbytes(R.randrange(1,20))*n)[:n]
    return ('the quick brown fox '*n)[:n].encode()+R.randbytes(9)
def norm(v):
    if isinstance(v,float): return ('f','nan') if v!=v else ('f',v)
    if isinstance(v,bool) or v is None: return v
    if isinstance(v,int): return ('i',v)
    if isinstance(v,list): return [norm(x) for x in v]
    if isinstance(v,dict): return {k:norm(x) for k,x in v.items()}
    if isinstance(v,(datetime.date,datetime.time)): return 'DT'
    return v
def repr_s(w):
    if isinstance(w,str): return w
    if isinstance(w,dict): return ''.join(k+repr_s(v) for k,v in w.items())
    if isinstance(w,list): return ''.join(map(repr_s,w))
    return ''
def big(w):
    if isinstance(w,tuple): return w[0]=='i' and not -2**63<=w[1]<2**63
    if isinstance(w,dict): return any(map(big,w.values()))
    return isinstance(w,list) and any(map(big,w))
cases=[]
KINDS=sys.argv[4] if len(sys.argv)>4 else 'JTZXBS'
for _ in range(N):
    t=R.choice(KINDS)
    if t=='J': p=mut(js(3).encode('utf8','surrogatepass'))
    elif t=='T': p=mut(toml().encode(),.4)
    else:
        b=blob()
        if t=='Z': c=zlib.compressobj(R.choice([0,1,6,9]),zlib.DEFLATED,-15,strategy=R.choice([0,2,3,4])); p=c.compress(b)+c.flush()
        elif t=='X': p=lzma.compress(b,preset=R.choice([0,6]),check=R.choice([0,1,4,10]))
        elif t=='B': p=brotli.compress(b,quality=R.choice([0,1,5,11]),lgwin=R.choice([10,16,22]))
        else: p=zstandard.ZstdCompressor(level=R.choice([1,3,19]),write_checksum=R.random()<.5,write_content_size=R.random()<.5).compress(b)
        p=mut(p,.6)
    cases.append((t,p))
def ref(t,p):
    try:
        if t=='J':
            def bad(x): raise ValueError
            return norm(json.loads(p.decode('utf8'),parse_constant=bad))
        if t=='T': return norm(tomllib.loads(p.decode('utf8')))
        if t=='Z':
            d=zlib.decompressobj(-15); o=d.decompress(p)+d.flush(); return ('E' if not d.eof else o.hex())
        if t=='X': 
            d=lzma.LZMADecompressor(lzma.FORMAT_XZ); o=d.decompress(p); return 'E' if not d.eof or d.unused_data else o.hex()
        if t=='B': return brotli.decompress(p).hex()
        d=zstandard.ZstdDecompressor().decompressobj(); o=d.decompress(p); return 'E' if not d.eof or d.unused_data else o.hex()
    except RecursionError: raise
    except Exception as e: return 'E'
i=0; tot=collections.Counter(); bad=collections.Counter(); shown=collections.Counter()
while i<len(cases):
    inp=b''.join(t.encode()+len(p).to_bytes(3,'little')+p for t,p in cases[i:])
    r=subprocess.run([X],input=inp,capture_output=True); out=r.stdout.decode('utf8','replace').split('\x1e')[:-1]
    for (t,p),o in zip(cases[i:],out):
        w=ref(t,p); tot[t]+=1; tot[t+('rej' if w=='E' else 'acc')]+=1; g=o
        if t in 'JT' and o!='E':
            try: g=norm(json.loads(o))
            except Exception as e: g='UNPARSEABLE'
        k=None
        if t=='J' and w!='E' and any(0xd800<=ord(c)<0xe000 for c in repr_s(w)): tot['Jsur']+=1; continue
        if t=='T' and big(w): continue
        if w=='E' and g!='E': k='accepts-bad'
        elif w!='E' and g=='E': k='rejects-good'
        elif w!=g:
            if t=='T' and any(x in repr(w) for x in("'DT'","'nan'","inf")): tot['Tskip']+=1
            else: k='differs'
        if k:
            bad[t+k]+=1; shown[t+k]+=1
            if shown[t+k]<=int(sys.argv[5] if len(sys.argv)>5 else 6): open('w_%s_%s_%d.bin'%(t,k,shown[t+k]),'wb').write(p); print(t,k,len(p),repr(p)[:260],'\n    ref ',repr(w)[:200],'\n    blood',repr(o)[:200])
    i+=len(out)
    if i<len(cases): print('TRAP',cases[i][0],repr(cases[i][1])[:300],r.returncode,r.stderr.decode()[:300]); bad['trap'+cases[i][0]]+=1; i+=1
print(dict(tot),'BAD',dict(bad))
