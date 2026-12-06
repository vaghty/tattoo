import re,json,sys,hashlib,collections
from pathlib import Path
src, out = map(Path,sys.argv[1:]); raw=src.read_bytes(); spec=raw.decode()
assert len(spec.splitlines())==974
lines=spec.splitlines()
start=next(i for i,s in enumerate(lines) if s.startswith('## 17.'))
end=next(i for i,s in enumerate(lines) if s.startswith('## 18.'))
reviewers={'ARCH':['QA','API'],'SECURITY':['ARCH','QA'],'ORCH':['ARCH','QA'],'QA':['ARCH','SECURITY'],'API':['SECURITY','QA'],'ANDROID':['QA','SECURITY'],'DESIGN':['QA','ANDROID'],'AUTH':['SECURITY','QA'],'DATA':['SECURITY','QA'],'CUSTOMER':['QA','API'],'PROVIDER':['QA','API'],'PERF':['QA','ANDROID'],'RELEASE':['SECURITY','QA']}
paths={'ARCH':['docs/mobile/baseline.md','docs/mobile/decisions/'],'ORCH':['docs/mobile/state.json','docs/mobile/tasks/','docs/mobile/evidence/'],'SECURITY':['docs/mobile/security/','docs/mobile/evidence/'],'QA':['mobile/e2e/','mobile/src/testing/','docs/mobile/evidence/'],'API':['api/openapi.json','api/internal/','api/migrations/'],'ANDROID':['mobile/modules/','mobile/plugins/','mobile/app.config.ts','mobile/package.json'],'DESIGN':['mobile/src/design/','mobile/src/localization/'],'AUTH':['mobile/src/core/auth/','mobile/src/features/accounts/'],'DATA':['mobile/src/core/network/','mobile/src/core/storage/','mobile/src/core/sync/'],'CUSTOMER':['mobile/app/(customer)/','mobile/src/features/bookings/'],'PROVIDER':['mobile/app/(provider)/','mobile/src/features/calendar/','mobile/src/features/clients/'],'PERF':['mobile/benchmarks/'],'RELEASE':['docs/mobile/runbooks/','Makefile','scripts/']}
def required_scenarios(text):
    found = set(re.findall(r"\bT\d{2}\b", text))
    for first, last in re.findall(r"\bT(\d{2})\s*[-–—]\s*T(\d{2})\b", text):
        start, end = int(first), int(last)
        if start > end:
            raise ValueError(f"reversed test range T{first}–T{last}")
        found.update(f"T{i:02}" for i in range(start, end + 1))
    return found

tasks={}
for i,s in enumerate(lines[start:end],start+1):
 m=re.match(r"^\|\s*([A-Z]\d\d)\s*\|\s*([A-Z]+)\s*\|\s*([^|]+)\|\s*(.*?)\s*\|\s*$",s)
 if not m: continue
 id,owner,deps,criteria=m.groups(); deps=deps.strip()
 assert id not in tasks
 tasks[id]={'id':id,'source_line':i,'owner_agent':owner,'reviewer_roles':reviewers[owner], 'depends_on':[] if deps=='—' else deps.split(','),'status':'in_progress' if id=='A01' else 'planned','acceptance_spec_verbatim':criteria,'required_tests':sorted(required_scenarios(criteria)), 'candidate_paths':paths[owner], 'exclusive_paths_assigned':[], 'evidence':[], 'tests':[], 'unverified':['Task acceptance has not been independently established.'], 'blocked_by':[]}
assert len(tasks)>50, len(tasks)
for id,t in tasks.items():
 for d in t['depends_on']: assert d in tasks and d!=id,(id,d)
 assert t['owner_agent'] not in t['reviewer_roles']
def order():
 done=[]; remaining=set(tasks)
 while remaining:
  group=sorted(x for x in remaining if not(set(tasks[x]['depends_on'])-set(done)))
  assert group, 'cycle'
  done.extend(group)
  remaining.difference_update(group)
  yield group
waves=list(order())
scenarios={}
for i,s in enumerate(lines,1):
 m=re.match(r'^\| (T\d\d) \| (.*?) \| (.*?) \|$',s)
 if m:
  k,title,expected=m.groups(); scenarios[k]={'source_line':i,'scenario':title,'invariant':expected,'status':'not_run'}
assert len(scenarios)==30
for t in tasks.values(): assert set(t['required_tests'])<=set(scenarios)
gates={}
for i,s in enumerate(lines,1):
 m=re.match(r'^\| (G\d) (.*?) \| (.*?) \| (.*?) \|$',s)
 if m:
  k,name,criteria,owner=m.groups(); gates[k]={'source_line':i,'title':name,'required_evidence':criteria,'approver':owner,'status':'not_run'}
assert len(gates)==7
manifest={'schema_version':1,'plan':{'file':'VAGHTY_ANDROID_AGENT_IMPLEMENTATION_PLAN.md','sha256':hashlib.sha256(raw).hexdigest(),'lines':len(lines)},'baseline':{'branch':'main','commit':'55fad60e5fd166213747be0413f266515a4f653a','tree':'8f4fec55259b2fc574755b01fe7e8da3cbef42e9'},'integration':{'hosted_ci':'not_run','deployment':'not_authorized','merge':'not_attempted','stage':'A01_discovery'},'dependency_layers':waves,'quality_rubric':{'functional':25,'security':25,'maintainability':15,'reliability':15,'performance':10,'ux_accessibility':10,'pr_min':85,'release_min':90,'applicable_dimension_min':3,'hard_gates_override':True},'tasks':tasks,'scenarios':scenarios,'release_gates':gates}
(out/'state.json').write_text(json.dumps(manifest,ensure_ascii=False,indent=2)+'\n')
for id,t in tasks.items():
 ds=', '.join(t['depends_on']) or 'None (first wave)'
 rt=', '.join(t['required_tests']) or 'Determine and record at dispatch; §15 applies.'
 card=f"# {id} — {t['owner_agent']}\n\n- Dependencies: {ds}\n- Reviewer roles (assign named independent reviewers at dispatch): {', '.join(t['reviewer_roles'])}\n- Exact plan line: {t['source_line']}\n- Required scenarios listed at dispatch: {rt}\n- Evidence: `../evidence/{id}.md` once an actual run or blocker exists.\n\n## Acceptance from the plan\n\n{t['acceptance_spec_verbatim']}\n\n## Dispatch limits\n\nDo not start before dependencies are independently accepted. The ledger contains provisional paths, not authority to change shared sources. ORCH confirms the accepted tree, exclusive paths, test environment, contracts and reviewer before implementation. No automatic release, live vendors, web-cookie changes, or case waivers.\n"
 (out/'tasks'/f'{id}.md').write_text(card)
print(f"{len(tasks)} tasks; {sum(len(t['depends_on']) for t in tasks.values())} DAG edges; {len(scenarios)} scenarios; {len(gates)} gates; {len(waves)} layers")
