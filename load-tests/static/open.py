#!/usr/bin/env python3
"""Bounded open-arrival static-only local benchmark; not authenticated API capacity."""
import argparse,asyncio,collections,hashlib,json,math,os,re,sys,time,tempfile
from pathlib import Path
from urllib.parse import urlparse
import aiohttp,psutil
HERE=Path(__file__).resolve().parent
WORK=HERE.parents[3]
PHASES={'stop_probe':(1,5,0),'L0':(2,180,120),'L1':(5,600,120)}
HTML=['/','/discover/','/provider/','/account/','/booking/']
def target(s):
 u=urlparse(s)
 if u.scheme!='http' or u.hostname!='127.0.0.1' or not u.port or u.port<1024 or u.path not in ('','/') or u.query or u.fragment or u.username or u.password:
  raise ValueError('exact loopback-only explicit port required')
 return f'http://127.0.0.1:{u.port}'
def pct(a,q):
 if not a:return None
 a=sorted(a);return round(a[max(0,math.ceil(q*len(a))-1)],3)
def stats(a):
 l=[x['ms'] for x in a];return {'requests':len(a),'status_counts':dict(collections.Counter(x['status'] for x in a)),'p50_ms':pct(l,.5),'p95_ms':pct(l,.95),'p99_ms':pct(l,.99),'max_ms':round(max(l),3) if l else None,'bytes':sum(x['bytes'] for x in a)}
def resource():
 d=psutil.disk_usage(str(HERE));m=psutil.virtual_memory()
 return {'disk_free_fraction':round(d.free/d.total,5),'memory_available_mib':round(m.available/2**20,2),'memory_available_fraction':round(m.available/m.total,5),'host_cpu_pct':psutil.cpu_percent(interval=None)}
def guard(stop):
 if stop.exists():raise RuntimeError('operator stop')
 r=resource()
 if r['disk_free_fraction']<.2 or r['memory_available_fraction']<.15 or r['memory_available_mib']<512:raise RuntimeError('resource safety threshold')
 return r
async def identity(s,base,marker):
 async with s.get(base+'/__load_test_identity',allow_redirects=False) as r:
  if r.status!=200:raise RuntimeError('identity status')
  x=await r.json()
  if x!={'scope':'static-only','marker':marker}:raise RuntimeError('fixture marker mismatch')
def journal(path,stage,kind,row):
 with path.open('a') as f:
  f.write(json.dumps({'stage':stage,'kind':kind,'utc_epoch':time.time(),**row},separators=(',',':'))+'\n');f.flush();os.fsync(f.fileno())
def checkpoint(path,data):
 tmp=path.with_suffix(path.suffix+'.tmp')
 with tmp.open('w') as f:
  f.write(json.dumps(data,indent=2)+'\n');f.flush();os.fsync(f.fileno())
 os.replace(tmp,path)
async def run_window(s,base,marker,paths,expected,rate,duration,stop,pid,stream,stage):
 records=[];samples=[];drops=0;started=0;peak=0;inflight=set();abort=None;cpu_over=None;t0=time.monotonic();n=int(rate*duration)
 async def one(path,slot):
  start=time.monotonic();status='transport_error';size=0
  try:
   async with s.get(base+path,allow_redirects=False,headers={'Accept-Encoding':'identity'}) as r:
    b=await r.read();size=len(b);status=str(r.status)
    if status=='200' and hashlib.sha256(b).hexdigest()!=expected[path]:status='body_sha_mismatch'
  except (aiohttp.ClientError,asyncio.TimeoutError) as e:status=type(e).__name__
  return {'path':path,'status':status,'ms':(time.monotonic()-start)*1000,'start_lag_ms':max(0,(start-slot)*1000),'bytes':size}
 async def collect():
  nonlocal abort
  for x in list(inflight):
   if x.done():
    inflight.remove(x);row=x.result();records.append(row);journal(stream,stage,'response',row)
    if row['status']!='200':abort='unexpected response '+row['status']
 for i in range(n):
  slot=t0+i/rate;await asyncio.sleep(max(0,slot-time.monotonic()));await collect()
  if abort:break
  try:
   r=guard(stop)
   if i==0 or i%(rate*5)==0:
    await identity(s,base,marker)
    p=psutil.Process(pid);ct=p.cpu_times();r['server_cpu_seconds']=ct.user+ct.system;r['server_rss_mib']=round(p.memory_info().rss/2**20,3);r['elapsed_s']=round(time.monotonic()-t0,3);samples.append(r);journal(stream,stage,'resource',r)
    if r['host_cpu_pct']>85:cpu_over=cpu_over or time.monotonic()
    else:cpu_over=None
    if cpu_over and time.monotonic()-cpu_over>=60:raise RuntimeError('host CPU hard stop')
  except (RuntimeError,psutil.NoSuchProcess,aiohttp.ClientError) as e:abort=str(e);break
  lag=time.monotonic()-slot
  if lag>max(.25,1/rate) or len(inflight)>=16:drops+=1;abort='generator lag or in-flight cap';break
  path=paths[i%len(paths)];inflight.add(asyncio.create_task(one(path,slot)));started+=1;peak=max(peak,len(inflight))
 end=t0+duration
 if not abort:await asyncio.sleep(max(0,end-time.monotonic()))
 arrival_elapsed=time.monotonic()-t0
 if inflight:
  done,pending=await asyncio.wait(inflight,timeout=4)
  for t in done:
   row=t.result();records.append(row);journal(stream,stage,'response',row)
   if row['status']!='200':abort=abort or 'unexpected response '+row['status']
  for t in pending:t.cancel();drops+=1
  if pending:abort=abort or 'drain timeout'
  await asyncio.gather(*pending,return_exceptions=True)
 elapsed=time.monotonic()-t0;total=stats(records);journal(stream,stage,'terminal',{'abort':abort,'planned':n,'started':started,'completed':len(records),'dropped':drops})
 return {'target_scope':'static-only','offered_rps':rate,'planned':n,'started':started,'completed':len(records),'dropped':drops,'arrival_elapsed_s':round(arrival_elapsed,3),'total_elapsed_s':round(elapsed,3),'achieved_rps':round(len(records)/arrival_elapsed,3) if arrival_elapsed else 0,'peak_inflight':peak,'abort':abort,'combined':total,'by_route':{p:stats([x for x in records if x['path']==p]) for p in paths},'start_lag_p95_ms':pct([x['start_lag_ms'] for x in records],.95),'samples':samples,'records':records}
def selftest():
 for s in ('https://127.0.0.1:8080','http://example.invalid:8080','http://127.0.0.1:8080/foo','http://127.0.0.1:8080?x=1','http://user@127.0.0.1:8080','http://127.0.0.1','http://127.0.0.1:80'):
  try:target(s);raise AssertionError('unsafe target allowed')
  except ValueError:pass
 assert target('http://127.0.0.1:18084')=='http://127.0.0.1:18084'
 with tempfile.TemporaryDirectory() as d:
  stop=Path(d)/'stop';stop.touch()
  try:guard(stop);raise AssertionError('stop ignored')
  except RuntimeError as e:assert str(e)=='operator stop'
 print('PASS 8 target validations + operator-stop preflight; no requests')
async def main():
 a=argparse.ArgumentParser();a.add_argument('--selftest',action='store_true');a.add_argument('--phase',choices=PHASES);a.add_argument('--ready');a.add_argument('--stop');a.add_argument('--result');a.add_argument('--artifact');a.add_argument('--server-pid',type=int);x=a.parse_args()
 if x.selftest:selftest();return 0
 if not all((x.phase,x.ready,x.stop,x.result,x.artifact,x.server_pid)):a.error('explicit phase/fixture/stop/artifact/result/pid required')
 ready=Path(x.ready);stop=Path(x.stop);out=Path(x.artifact);result=Path(x.result)
 meta=json.loads(ready.read_text());base=target(meta['base'])
 if meta.get('scope')!='static-only':raise RuntimeError('scope mismatch')
 marker=meta['marker'];asset=meta['asset']
 if not re.fullmatch(r'/_next/static/[A-Za-z0-9_./-]+\.js',asset) or '..'in asset:raise RuntimeError('invalid asset')
 paths=HTML+[asset];expected={}
 for p in paths:
  f=out/(p.lstrip('/')+'index.html' if p.endswith('/') else p.lstrip('/'));expected[p]=hashlib.sha256(f.read_bytes()).hexdigest()
 rate,duration,warmup=PHASES[x.phase];guard(stop);stream=result.with_suffix('.jsonl');progress=result.with_suffix('.progress.json');assert not stream.exists() and not progress.exists() and not result.exists(), 'new run output path required'
 async with aiohttp.ClientSession(connector=aiohttp.TCPConnector(limit=16,limit_per_host=16),timeout=aiohttp.ClientTimeout(total=3),trust_env=False) as s:
  await identity(s,base,marker)
  pre=[]
  for p in paths:
   async with s.get(base+p,allow_redirects=False,headers={'Accept-Encoding':'identity'}) as r:
    b=await r.read();pre.append({'path':p,'status':r.status,'sha_match':hashlib.sha256(b).hexdigest()==expected[p]})
  if not all(y['status']==200 and y['sha_match'] for y in pre):raise RuntimeError('exact static preflight failed')
  checkpoint(progress,{'phase':x.phase,'preflight':pre,'state':'warmup' if warmup else 'measurement','offered_rps':rate});warm=await run_window(s,base,marker,paths,expected,rate,warmup,stop,x.server_pid,stream,'warmup') if warmup else None
  if warm and warm['abort']:res={'phase':x.phase,'preflight':pre,'warmup':warm,'measurement':None,'decision':'HOLD'}
  else:
   checkpoint(progress,{'phase':x.phase,'preflight':pre,'state':'measurement','warmup':warm});m=await run_window(s,base,marker,paths,expected,rate,duration,stop,x.server_pid,stream,'measurement')
   valid= m['abort'] is None and m['completed']>=.99*m['planned'] and m['dropped']==0 and (m['combined']['p95_ms']or 1e9)<=250 and (m['combined']['p99_ms']or 1e9)<=800
   res={'phase':x.phase,'preflight':pre,'warmup':warm,'measurement':m,'decision':'PASS_STATIC_SCOPE' if valid else 'HOLD'}
  checkpoint(result,res);checkpoint(progress,{'phase':x.phase,'state':'completed','decision':res['decision']})
  print(json.dumps({k:v if k not in ('measurement','warmup') or not v else {q:r for q,r in v.items() if q not in ('records','samples')} for k,v in res.items()}))
  return 0 if res['decision']=='PASS_STATIC_SCOPE' else 1
if __name__=='__main__':raise SystemExit(asyncio.run(main()))
