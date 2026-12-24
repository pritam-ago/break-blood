import subprocess,json,re,os,sys
from concurrent.futures import ThreadPoolExecutor
cs=[]
for b in re.split(r'^#',open(sys.argv[1]).read(),flags=re.M)[1:]:
    h,body=b.split('\n',1); n,d=h.split(' ',1); cs.append((n,d,body.replace('NAME','f_'+n)))
pre=open('../probes/prelude.blood').read()+open('pre.blood').read()
def one(c):
    n,d,b=c; p='w/'+n; subprocess.run(['rm','-rf',p]); os.makedirs('w',exist_ok=True); subprocess.run(['blood','new',p],capture_output=True)
    open(p+'/main.blood','w').write(pre.replace('namespace p\n','namespace '+n+'\n',1)+b+'pub fn main() needs { std.sys.Stdio } fails { std.sys.IoError } { for n in [7u64, 40, 700, 5000] { std.sys.Stdio.write_out("${f_%s(n)} ")? } }\n'%n)
    r=subprocess.run(['blood','--json','--all-errors','check'],cwd=p,capture_output=True,text=True); j=json.loads(r.stdout.splitlines()[-1])
    if not j['ok']: return 'REFUSED  %s | %s'%(n,' ## '.join(x[:260].replace('\n',' ') for x in j['diagnostics'][:2]))
    r=subprocess.run(['blood','build',n+'.main','--asan','-o','x'],cwd=p,capture_output=True,text=True)
    if r.returncode: return 'NOBUILD  %s | %s'%(n,(r.stdout+r.stderr)[-300:])
    try: r=subprocess.run([p+'/x'],capture_output=True,text=True,timeout=40,env={**os.environ,'BLOOD_RT_NOCACHE':'1'})
    except subprocess.TimeoutExpired: return 'TIMEOUT  '+n
    e=re.search(r'ERROR: (.{0,140})',r.stderr)
    return '%s %s | %s | rc %d out [%s] %s'%('ASAN!!  ' if e else 'ran     ',n,d,r.returncode,r.stdout.strip(),e.group(1) if e else r.stderr.strip()[:140].replace('\n',' '))
with ThreadPoolExecutor(4) as ex:
    for l in ex.map(one,cs): print(l,flush=True)
