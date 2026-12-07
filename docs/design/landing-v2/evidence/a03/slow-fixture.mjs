import { firefox } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { realpathSync } from 'node:fs';
import { resolve, extname, sep } from 'node:path';
const root = realpathSync(process.env.LANDING_EXPORT || 'out');
const base = 'http://export-fixture.invalid';
const headers = { 'cache-control':'no-store' };
const mime = { '.html':'text/html', '.js':'text/javascript', '.css':'text/css', '.svg':'image/svg+xml', '.png':'image/png', '.webp':'image/webp', '.avif':'image/avif', '.woff2':'font/woff2', '.txt':'text/plain', '.json':'application/json' };
const result = [];
const sleep = n => new Promise(resolve => setTimeout(resolve, n));
const browser = await firefox.launch({firefoxUserPrefs:{
  'network.captive-portal-service.enabled':false,
  'network.connectivity-service.enabled':false,
  'datareporting.healthreport.uploadEnabled':false,
}});
for (let run=0;run<3;run++) {
  const page = await browser.newPage({viewport:{width:390,height:844},deviceScaleFactor:2,locale:'fa-IR',serviceWorkers:'block',reducedMotion:'reduce'});
  const served=[];
  const external=[];
  await page.addInitScript(() => {
    const types=PerformanceObserver.supportedEntryTypes ?? [];
    const metrics=window.__landingMetrics={supported:[...types], lcp:[], shifts:[]};
    Object.defineProperty(navigator,'connection',{ configurable:true,value:{effectiveType:'2g',saveData:true} });
    if (types.includes('largest-contentful-paint')) new PerformanceObserver(list=>{
      for (const e of list.getEntries()) metrics.lcp.push({ms:e.startTime, tag:e.element?.tagName??null,path:e.url?new URL(e.url,location.origin).pathname:null});
    }).observe({type:'largest-contentful-paint',buffered:true});
    if (types.includes('layout-shift')) new PerformanceObserver(list=>{
      for (const e of list.getEntries()) metrics.shifts.push({ms:e.startTime,value:e.value,recent:e.hadRecentInput});
    }).observe({type:'layout-shift',buffered:true});
  });
  await page.route('**/*',async r=>{
    const url=new URL(r.request().url());
    if (url.origin!==base) {external.push(url.origin);return r.abort();}
    if (url.pathname.startsWith('/v1/')) {
      await sleep(900);
      const refresh=url.pathname.endsWith('/refresh');
      if(r.request().method()!=='GET'&&!refresh) return r.abort();
      return r.fulfill({ status:401,json:{code:'auth.session_expired',message:'fixture',request_id:'lab'},headers });
    }
    const p=resolve(root,'.'+decodeURIComponent(url.pathname)+(url.pathname.endsWith('/')?'index.html':''));
    if(!p.startsWith(root+sep))return r.abort();
    let body;
    try{body=await readFile(p)}catch{return r.fulfill({status:404,body:''});}
    // Independent response delays model latency and transfer, not shared bandwidth.
    await sleep(250 + Math.ceil(body.length/200));
    served.push({type:r.request().resourceType(),path:url.pathname,decodedBytes:body.length});
    return r.fulfill({body,contentType:mime[extname(p)]||'application/octet-stream',headers});
  });
  const errors=[];
  page.on('pageerror', e=>errors.push(String(e.message)));
  await page.goto(base+'/landing/',{waitUntil:'domcontentloaded',timeout:60_000});
  await page.locator('h1').waitFor({state:'visible',timeout:30_000});
  const visibleHref=page.locator('.mkt-hero a[data-marketing-primary]');
  await visibleHref.waitFor({state:'visible',timeout:30_000});
  await page.waitForTimeout(1000);
  const state=await page.evaluate(()=>{
    const heading=document.querySelector('h1');
    return {heading:heading?.textContent, hasOverflow:document.documentElement.scrollWidth>innerWidth,
      images:[...document.querySelectorAll('.mkt-hero img')].map(img=>({loaded:img.complete&&img.naturalWidth>0,path:img.currentSrc?new URL(img.currentSrc).pathname:null})),
      observations:window.__landingMetrics};
  });
  const href=await visibleHref.getAttribute('href');
  if (state.hasOverflow || errors.length || href!=='/login/?next=%2Fprovider%2Fsetup%2F') throw Error(JSON.stringify({state,errors,href}));
  result.push({run:run+1,state,resources:served,externalOriginsAborted:[...new Set(external)],href});
  if (run===0 && process.env.LANDING_LAB_SCREENSHOT) await page.screenshot({path:process.env.LANDING_LAB_SCREENSHOT,animations:'disabled'});
  await page.close();
}
await browser.close();
console.log(JSON.stringify({profile:{mobileViewport:[390,844],dpr:2,latencyMsPerStaticResponse:250,delayBytesPerMsPerResponse:200,authFixtureDelayMs:900,freshContexts:3,effectiveType:'2g',saveData:true,physicalDevice:false,networkOpen:false},result},null,2));
