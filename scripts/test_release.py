#!/usr/bin/env python3
"""Release failure/recovery contracts. All Docker/HTTP calls are local fakes."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
DOCKER = r'''import json, os, sys
from pathlib import Path
p=Path(os.environ['FAKE_STATE'])
s=json.loads(p.read_text())
a=sys.argv[1:]
with open(os.environ['FAKE_CALLS'],'a') as f:
 f.write(json.dumps({'argv':a,'image':os.environ.get('APP_IMAGE',''),'admin_image':os.environ.get('ADMIN_IMAGE','')})+'\n')
code=0
if a[:2]==['image','inspect']:
 if '--format' in a: print(a[-1])
elif a[0]=='inspect':
 print((s.get('admin') if a[-1]=='fixture-admin' else s['app']) or '')
elif a[0]=='compose':
 b=a[1:]
 if b[:2]==['ps','-q']:
  print(('fixture-app' if s['app'] else '') if b[-1]=='app' else ('fixture-admin' if s.get('admin') else '') if b[-1]=='admin' else ('fixture-worker' if s['maintenance'] else ''))
 elif b[0]=='stop':
  if 'app' in b: s['app']=None
  if 'admin' in b: s['admin']=None
  if 'finance-maintenance' in b: s['maintenance']=False
 elif b[0]=='up':
  if 'app' in b: s['app']=os.environ.get('APP_IMAGE')
  if 'admin' in b: s['admin']=os.environ.get('ADMIN_IMAGE',s.get('admin'))
  if 'admin' in b and os.environ.get('FAKE_FAIL')=='admin_mismatch' and os.environ.get('ADMIN_IMAGE')=='vaghty-admin:candidate': s['admin']='vaghty-admin:unexpected'
  if 'finance-maintenance' in b: s['maintenance']=True; s['maintenance_image']=os.environ.get('APP_IMAGE')
 elif b[0]=='exec' and os.environ.get('FAKE_FAIL')=='health' and s['app']=='vaghty:candidate':
  code=9
p.write_text(json.dumps(s))
sys.exit(code)
'''
PYTHON = r'''import os,subprocess,sys
args=sys.argv[1:]
if args==['scripts/smoke.py','https://vaghty.com']:
 sys.exit(7 if os.environ.get('FAKE_FAIL')=='smoke' else 0)
if args==['-']:
 source=sys.stdin.read()
 if 'urllib.request' in source or 'from scripts.smoke import open_url' in source:
  sys.exit(8 if os.environ.get('FAKE_FAIL')=='public' else 0)
 sys.exit(subprocess.run([os.environ['REAL_PYTHON'],'-'],input=source,text=True).returncode)
sys.exit(subprocess.run([os.environ['REAL_PYTHON']]+args).returncode)
'''

class ReleaseTests(unittest.TestCase):
 def run_release(self, failure='', initial=True, admin=False):
  directory=tempfile.TemporaryDirectory()
  self.addCleanup(directory.cleanup)
  root=Path(directory.name)
  (root/'scripts').mkdir(); (root/'.release').mkdir(); (root/'bin').mkdir()
  for name in ['release.sh','deploy-server.sh']:
   shutil.copyfile(ROOT/'scripts'/name, root/'scripts'/name)
  (root/'scripts/backup.sh').write_text('#!/usr/bin/env bash\n[[ "${FAKE_FAIL:-}" != backup ]]\n')
  env_text='APP_IMAGE=vaghty:previous\nVANDAR_API_KEY=fixture-only\nPRESERVE=unchanged\n'
  (root/'.env').write_text(env_text); (root/'.env').chmod(0o600)
  (root/'.release/current').write_text('vaghty:previous\n')
  state=root/'state.json'; state.write_text(json.dumps({'app':'vaghty:previous' if initial else None,'maintenance':initial,'admin':'vaghty-admin:previous' if initial else None}))
  calls=root/'calls.jsonl'
  for name,source in [('docker',DOCKER),('python3',PYTHON)]:
   script=root/'bin'/name; script.write_text('#!'+sys.executable+'\n'+source);script.chmod(0o700)
  env={**os.environ,'PATH':str(root/'bin')+os.pathsep+os.environ['PATH'],'REAL_PYTHON':sys.executable,'FAKE_STATE':str(state),'FAKE_CALLS':str(calls),'FAKE_FAIL':failure}
  env.pop('APP_IMAGE',None)
  result=subprocess.run(['bash','scripts/deploy-server.sh','vaghty:candidate']+(['vaghty-admin:candidate'] if admin else []),cwd=root,env=env,capture_output=True,text=True,timeout=30)
  return root,result,json.loads(state.read_text()),env_text

 def test_public_failure_restores_app_and_maintenance_without_promotion(self):
  for failure in ['smoke','public','health']:
   with self.subTest(failure=failure):
    root,result,state,original=self.run_release(failure)
    self.assertNotEqual(result.returncode,0)
    self.assertEqual(state['app'],'vaghty:previous')
    self.assertEqual(state['maintenance_image'],'vaghty:previous')
    self.assertEqual((root/'.env').read_text(),original)
    self.assertEqual((root/'.release/current').read_text(),'vaghty:previous\n')
    self.assertNotIn('fixture-only',result.stdout+result.stderr)

 def test_success_promotes_only_after_acceptance(self):
  root,result,state,_=self.run_release()
  self.assertEqual(result.returncode,0,result.stderr)
  self.assertEqual(state['app'],'vaghty:candidate')
  self.assertEqual(state['maintenance_image'],'vaghty:candidate')
  self.assertIn('APP_IMAGE=vaghty:candidate\n',(root/'.env').read_text())
  self.assertIn('PRESERVE=unchanged\n',(root/'.env').read_text())
  self.assertEqual((root/'.release/current').read_text(),'vaghty:candidate\n')
  self.assertEqual((root/'.release/previous').read_text(),'vaghty:previous\n')
  self.assertEqual((root/'.env').stat().st_mode & 0o777,0o600)

 def test_backup_failure_does_not_stop_previous_runtime(self):
  root,result,state,original=self.run_release('backup')
  self.assertNotEqual(result.returncode,0)
  self.assertEqual(state['app'],'vaghty:previous')
  self.assertTrue(state['maintenance'])
  self.assertEqual((root/'.env').read_text(),original)
  calls=[json.loads(x) for x in (root/'calls.jsonl').read_text().splitlines()]
  self.assertFalse(any(x['argv'][:2]==['compose','stop'] for x in calls))

 def test_failed_initial_release_stops_candidate(self):
  _,result,state,_=self.run_release('smoke',initial=False)
  self.assertNotEqual(result.returncode,0)
  self.assertIsNone(state['app'])
  self.assertFalse(state['maintenance'])

 def test_admin_image_mismatch_rolls_back(self):
  root,result,state,original=self.run_release('admin_mismatch',admin=True)
  self.assertNotEqual(result.returncode,0)
  self.assertIn('Running admin image differs',result.stderr)
  self.assertEqual(state['admin'],'vaghty-admin:previous')
  self.assertEqual(state['app'],'vaghty:previous')
  self.assertEqual((root/'.env').read_text(),original)

 def test_admin_image_is_promoted_and_restored_with_app(self):
  root,result,state,_=self.run_release(admin=True)
  self.assertEqual(result.returncode,0,result.stderr)
  self.assertEqual(state['admin'],'vaghty-admin:candidate')
  self.assertIn('ADMIN_IMAGE=vaghty-admin:candidate\n',(root/'.env').read_text())
  root,result,state,original=self.run_release('public',admin=True)
  self.assertNotEqual(result.returncode,0)
  self.assertEqual(state['admin'],'vaghty-admin:previous')
  self.assertEqual((root/'.env').read_text(),original)

class ProductionAuditTests(unittest.TestCase):
 def test_backup_and_collector_contracts(self):
  for script in ('scripts/test_production_backup.py', 'deploy/production/test_collect_metrics.py'):
   with self.subTest(script=script):
    result=subprocess.run([sys.executable,'-B',script],cwd=ROOT,text=True,capture_output=True,timeout=60)
    self.assertEqual(result.returncode,0,result.stdout+result.stderr)

if __name__=='__main__': unittest.main()
