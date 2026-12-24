import subprocess,json,re,os,sys
src=open(sys.argv[1]).read(); cs=[]
for b in re.split(r'^#',src,flags=re.M)[1:]:
    h,body=b.split('\n',1); n,d=h.split(' ',1); cs.append((n,d,body.replace('NAME','f_'+n)))
pre=open('prelude.blood').read()+open('pre.blood').read()
def check(cases,entry='',cmd=('--json','--all-errors','check')):
    subprocess.run(['rm','-rf','p']);subprocess.run(['blood','new','p'],capture_output=True)
    open('p/main.blood','w').write(pre+''.join(c[2] for c in cases)+entry)
    r=subprocess.run(['blood',*cmd],cwd='p',capture_output=True,text=True)
    return r
left=cs; res={}
while left:
    d=json.loads(check(left).stdout.splitlines()[-1]); seen={}
    for x in d.get('diagnostics',[]):
        m=re.search(r'f_(\w+)',x.split('\n')[0]); 
        
        if not m or m.group(1) not in [c[0] for c in left]:
            ln=int(re.search(r'main\.blood:(\d+):',x).group(1)); L=open('p/main.blood').read().split('\n')[:ln]
            m=next((re.search(r'fn f_(\w+)',l) for l in reversed(L) if re.search(r'^fn (\w+)',l)),None)
            if not m: print('PRELUDE',x[:500]); sys.exit()
        seen.setdefault(m.group(1),x.split('\n')[0])
    res.update(seen)
    if not seen: break
    left=[c for c in left if c[0] not in seen]
own=('[access]','ownership rule')
for n,d,_ in cs:
    if n in res:
        k='REFUSED' if any(o in res[n] for o in own) else 'SYNTAX '
        print(k,n,'|',res[n][:90 if k=='REFUSED' else 330])
for n,d,b in left:
    e='pub fn main() needs { std.sys.Stdio } fails { std.sys.IoError } { provide { std.tasks.PoolTasks } { std.sys.Stdio.write_out("${f_%s(true)} ${f_%s(false)}\\n")? } }\n'%(n,n)
    r=check([(n,d,b)],e,('build','p.main','--asan','-o','x'))
    if r.returncode: print('ACCEPTED',n,'BUILD FAIL',(r.stdout+r.stderr)[-400:]);continue
    r=subprocess.run(['p/x'],capture_output=True,text=True,env={**os.environ,'BLOOD_RT_NOCACHE':'1'})
    e=re.search(r'ERROR: (.{0,120})',r.stderr)
    print('ACCEPTED',n,'|',d,'| rc',r.returncode,r.stdout.strip(),e.group(1) if e else r.stderr[:200])
