// Run from a clean web install. The server-backed suite is intentionally separate.
import {spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {createReadStream} from 'node:fs';
import {chromium,firefox,webkit} from '@playwright/test';

const root=resolve(import.meta.dirname,'..');
const smoke=[
  'Forward cannot revive review',
  'browser Back and Forward follow',
  'tenant root renders',
  'failed filter during paging',
  'Back after an offline filter failure',
  'scroll input during a delayed Back',
  'rejected studio edits',
  'studio publication recovery',
  'one workspace landmark',
  'private attachment failures',
  'incomplete second batch',
  'pending client save',
  'keyboard dismissal',
  'discard studio draft',
  'changing customer clears',
  'dirty checklist Edit',
  'workspace revision conflict',
  'subscription loss while checking',
  'segment changes require',
  'workspace drafts and pending',
  'complete CSV import',
  'studio reference and answers',
  'stale studio brief',
  'studio edits survive',
  'keyboard clearance and zoom',
  'offer actions survive',
  'without subscription proof',
  'invalid hold receipt',
  'private receipt with',
  'saved segment draft',
  'Back restores the second',
].join('|');
const env={...process.env,PLAYWRIGHT_EXPORT:'1',VAGHTY_REAL_MOBILE_CROSS_ROLE:'0',VAGHTY_REAL_NOTIFICATION_CHAIN:'0'};
delete env.PLAYWRIGHT_EXPORT_DIR;
const mode=process.argv[2]??'release';
if(!['release','lab','firefox','webkit','list'].includes(mode))throw Error('Choose release, lab, firefox, webkit or list');
const engine=mode==='firefox'?firefox:mode==='webkit'?webkit:chromium;
if(engine!==chromium)delete env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH;
const list=mode==='list'||process.argv.includes('--list');
function run(bin,args){
  const r=spawnSync(bin,args,{cwd:root,env,stdio:'inherit'});
  if(r.error)throw r.error;
  if(r.status!==0)process.exit(r.status??1);
}
if(!list){
  const executable=env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH||engine.executablePath();
  const hash=createHash('sha256');
  for await(const chunk of createReadStream(executable))hash.update(chunk);
  console.log(engine.name(),'launcher SHA-256',hash.digest('hex'));
  if(mode==='release'){
    for(const script of ['test','build','typecheck','verify'])run('yarn',[script]);
  }
}
const suite=mode==='lab'?'lab':'release';
const args=['test','-c','playwright.'+suite+'.config.ts','--output=test-results/'+mode];
if(engine!==chromium)args.push('--browser='+engine.name(),'-g',smoke);
if(list)args.push('--list');
run(process.execPath,[resolve(root,'node_modules/@playwright/test/cli.js'),...args]);
