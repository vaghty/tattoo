import { firefox } from '@playwright/test'; import { readFile } from 'node:fs/promises'; import { realpathSync } from 'node:fs'; import { resolve, extname, sep } from 'node:path';
const root=realpathSync('out'); const base='http://export-fixture.invalid';
const b=await firefox.launch({firefoxUserPrefs:{'network.captive-portal-service.enabled':false,'network.connectivity-service.enabled':false}});
const page=await b.newPage({viewport:{width:390,height:844},locale:'fa-IR',javaScriptEnabled:false,serviceWorkers:'block',reducedMotion:'reduce'});
const remote=[]; const writes=[];
await page.route('**/*',async r=>{
  const u=new URL(r.request().url()); const method=r.request().method();
  if (u.origin!==base){ remote.push(u.origin); return r.abort(); }
  if(method!=='GET'){writes.push({method,path:u.pathname});return r.abort();}
  if(u.pathname.startsWith('/v1/'))return r.abort();
  const p=resolve(root,'.'+decodeURIComponent(u.pathname)+(u.pathname.endsWith('/')?'index.html':''));
  if(!p.startsWith(root+sep))return r.abort();
  const type={'.html':'text/html','.css':'text/css','.svg':'image/svg+xml','.avif':'image/avif','.webp':'image/webp','.woff2':'font/woff2'}[extname(p)];
  try{await r.fulfill({body:await readFile(p),contentType:type});}catch{await r.fulfill({status:404,body:''});}
});
await page.goto(base+'/landing/'); const hero=page.locator('.mkt-hero');
await hero.getByRole('heading',{level:1}).waitFor(); await hero.getByRole('link',{name:'ساخت صفحهٔ رایگان'}).waitFor();
const trust=page.getByRole('link',{name:/مشاهدهٔ نماد اعتماد الکترونیکی/}); await trust.scrollIntoViewIfNeeded();
const trustHref=await trust.getAttribute('href');
await page.waitForTimeout(300);
await hero.scrollIntoViewIfNeeded();
await page.screenshot({path:process.env.LANDING_NOJS_SCREENSHOT,animations:'disabled'});
await hero.getByRole('link',{name:'ساخت صفحهٔ رایگان'}).click(); await page.waitForURL(base+'/login/?next=%2Fprovider%2Fsetup%2F');
const trustOrigin=new URL(trustHref).origin;
if(!remote.includes(trustOrigin) || writes.length) throw Error(JSON.stringify({remote,writes}));
console.log(JSON.stringify({javascriptEnabled:false,viewport:[390,844],verifiedFallbackClick: new URL(page.url()).pathname+new URL(page.url()).search,trustLinkKept:true,trustExternalRequestsAborted:remote,writes},null,2));
await b.close();
