import { firefox } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { realpathSync } from 'node:fs';
import { extname, resolve, sep } from 'node:path';
const root = realpathSync('out'), base='http://export-fixture.invalid';
const b=await firefox.launch({firefoxUserPrefs:{'network.captive-portal-service.enabled':false,'network.connectivity-service.enabled':false}});
const types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.avif':'image/avif','.webp':'image/webp','.woff2':'font/woff2','.txt':'text/plain','.json':'application/json','.webmanifest':'application/manifest+json'};
const rows=[];
for(const scheme of ['light','dark']) for(const width of [320,360,390,430,768,1024,1280,1440]){
 const page=await b.newPage({viewport:{width,height:900},colorScheme:scheme,reducedMotion:'reduce',locale:'fa-IR',serviceWorkers:'block'});
 const errors=[];
 page.on('pageerror', e=>errors.push(String(e.message)));
 await page.route('**/*',async r=>{
  const u=new URL(r.request().url()); if(u.origin!==base)return r.abort();
  if(u.pathname.startsWith('/v1/'))return r.fulfill({status:401,json:{code:'auth.session_expired',message:'fixture',request_id:'fixture'}});
  if(r.request().method()!=='GET')return r.abort();
  const p=resolve(root,'.'+decodeURIComponent(u.pathname)+(u.pathname.endsWith('/')?'index.html':''));
  if(!p.startsWith(root+sep))return r.abort();
  try{return r.fulfill({body:await readFile(p),contentType:types[extname(p)]||'application/octet-stream'});}catch{return r.fulfill({status:404,body:''});}
 });
 await page.addInitScript(()=>Object.defineProperty(navigator,'connection',{configurable:true,value:{saveData:true}}));
 await page.goto(base+'/landing/'); await page.locator('.mkt-hero a[data-marketing-primary]').waitFor(); await page.evaluate(()=>document.fonts.ready);
 const summary=await page.evaluate(()=>{
  const rect=selector=>{const el=document.querySelector(selector);const r=el?.getBoundingClientRect();return r?{top:r.top,height:r.height,bottom:r.bottom,width:r.width}:null;};
  return {layoutWidth:document.documentElement.scrollWidth,clientWidth:innerWidth,lang:document.documentElement.lang,dir:document.documentElement.dir,theme:document.documentElement.dataset.theme,headings:document.querySelectorAll('h1').length,main:document.querySelectorAll('main').length,demoAnchors:document.querySelectorAll('#demo').length,hero:rect('.mkt-hero'),poster:rect('.mkt-hero .mkt-poster'),photos:rect('.mkt-hero .mkt-poster-photos'),cta:rect('.mkt-hero a[data-marketing-primary]'),proof:rect('#demo'),walkthrough:rect('[data-demo-walkthrough]')};
 });
 if([320,1280].includes(width))await page.screenshot({path:resolve(process.env.LANDING_VISUAL_EVIDENCE,`landing-${scheme}-${width}.png`),animations:'disabled'});
 const manual=page.locator('#demo').getByRole('button',{name:'امتحان رزرو نمونه'});
 await manual.focus(); await page.keyboard.press('Enter');
 await page.locator('#demo[data-demo-state=ready]').waitFor();
 const demoTarget=await page.evaluate(()=>({focused:document.activeElement?.id, readyHeight:Math.round(document.querySelector('#demo').getBoundingClientRect().height), interactiveHeight:Math.round(document.querySelector('#demo .profile-stage').getBoundingClientRect().height)}));
 rows.push({width,scheme,summary,demoTarget,errors});
 await page.close();
}
await b.close();
console.log(JSON.stringify({profile:{synthetic:true,physical:false,saveData:true,nativeScreenReader:false,scope:'public serialized static export'},rows},null,2));
const bad=rows.filter(({width,scheme,summary:s,errors,demoTarget})=>s.layoutWidth>width||s.headings!==1||s.main!==1||s.demoAnchors!==1||s.lang!=='fa'||s.dir!=='rtl'||s.theme!==scheme||s.cta.height<44||demoTarget.focused!=='demo'||errors.length);
if(bad.length){console.error(JSON.stringify(bad));process.exitCode=1}
