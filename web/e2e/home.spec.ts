import { test, expect, type Page } from '@playwright/test';
import { resolve, extname } from 'node:path';
import { readFile } from 'node:fs/promises';
test.use({serviceWorkers:'block'});
// Optionally render the production export directly in the browser without a server.
test.beforeEach(async({page})=>{
 if(process.env.PLAYWRIGHT_EXPORT!=='1')return;
 await page.route('**/*',async route=>{
  const path=new URL(route.request().url()).pathname;
  if(path.startsWith('/v1/'))return route.fallback();
  const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out','.'+decodeURIComponent(path)+(path.endsWith('/')?'index.html':''));
  if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out')+'/'))return route.abort();
  const types:Record<string,string>={'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.woff2':'font/woff2','.json':'application/json'};
  try{await route.fulfill({body:await readFile(file),contentType:types[extname(file)]||'application/octet-stream'})}catch{await route.fulfill({status:404,body:''})}
 });
});
async function fixture(page:Page, signedIn=true, fail=false, empty=false, custom=false){
 const calls:string[]=[];
 const date=new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Tehran'}).format(new Date());
 await page.route('**/v1/**',async route=>{
  const path=new URL(route.request().url()).pathname;calls.push(path);
  const send=(data:unknown,status=200)=>route.fulfill({status,json:data});
  if(path.endsWith('/auth/otp/request'))return send({challenge_id:'test',test_mode:true,resend_at:new Date(Date.now()+60000).toISOString(),expires_at:new Date(Date.now()+120000).toISOString()});
  if(path.endsWith('/auth/otp/verify')){signedIn=true;return send({realm:'provider'})}
  if(!signedIn||path.startsWith('/v1/customer/'))return send({code:'auth.session_expired',message:'وارد شوید',request_id:'test'},401);
  if(path.endsWith('/profile'))return send({id:'provider-test',realm:'provider',name:'آراد رحیمی',phone:'+989120000000',version:1,csrf_token:'test',memberships:[],test_mode:true});
  if(path.endsWith('/workspace'))return send({id:'shop-test',version:1,published:true,business_type:'salon',document:{custom_requests_enabled:custom,name:'آرایشگاه آراد',services:[{id:'service-test',name:'کوتاهی مو',price_rial:'3000000',duration_minutes:30,archived:false}],week:[{day:0,intervals:[{start:'09:00',end:'18:00'}]}],exceptions:[]}});
  if(path.endsWith('/notifications/stream'))return route.abort();
  if(path.endsWith('/notifications'))return send({items:[],next_cursor:'',unread_count:0});
  if(path.endsWith('/home')){
   if(fail)return send({code:'test.unavailable',message:'تقویم در دسترس نیست',request_id:'test'},503);
   const appointments=(empty?[]:['confirmed','in_progress','completed','cancelled']).map((status,i)=>({id:'appointment-'+i,client_id:'client-'+i,client_name:['علی رضایی','رضا احمدی','امیر کریمی','سامان محمدی'][i],service_name:'کوتاهی مو',service_id:'service-test',price_rial:'3000000',starts_at:date+`T${String(9+i).padStart(2,'0')}:00:00+03:30`,ends_at:date+`T${String(9+i).padStart(2,'0')}:30:00+03:30`,status,version:1}));
   return send({date,generated_at:new Date().toISOString(),calendar:{date,appointments,free:[{start:'11:00',end:'18:00'}]},stats:{clients:empty?0:3,completed:empty?0:1,in_progress:empty?0:1,income_rial:empty?'0':'3000000',profile_views:4},summary:{total:empty?0:3,remaining:empty?0:2,completed:empty?0:1,cancelled:empty?0:1,scheduled_rial:empty?'0':'9000000',outstanding_rial:'0',working_minutes:540,booked_minutes:empty?0:90,free_minutes:420,online_bookings:0},week:[],revision:'1'});
  }
  if(path.endsWith('/calendar')){
   if(fail)return send({code:'test.unavailable',message:'تقویم در دسترس نیست',request_id:'test'},503);
   return send({date,free:[{start:'11:00',end:'18:00'}],appointments:(empty?[]:['confirmed','in_progress','completed','cancelled']).map((status,i)=>({id:'appointment-'+i,client_id:'client-'+i,client_name:['علی رضایی','رضا احمدی','امیر کریمی','سامان محمدی'][i],service_name:'کوتاهی مو',service_id:'service-test',price_rial:'3000000',starts_at:date+`T${String(9+i).padStart(2,'0')}:00:00+03:30`,ends_at:date+`T${String(9+i).padStart(2,'0')}:30:00+03:30`,status,version:1}))});
  }
  if(path.endsWith('/stats'))return send({clients:3,completed:1,in_progress:1,income_rial:'3000000',profile_views:4});
  return send({items:[],next_cursor:''});
 });
 return calls;
}
for(const width of [320,390,1280])test(`provider home at ${width}px`,async({page},info)=>{
 await page.setViewportSize({width,height:844});await fixture(page);await page.goto('/');
 await expect(page.locator('.dh-overview')).toContainText('۳نوبت امروز۲باقی‌مانده۱انجام شده۱لغو شده');
 await expect(page.locator('.dh-appointment')).toHaveCount(2);
 await expect(page.getByRole('heading',{name:'علی رضایی'})).toBeVisible();
 await expect(page.getByRole('link',{name:'امروز',exact:true}).first()).toHaveAttribute('aria-current','page');
 await page.waitForLoadState('networkidle');expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
 await page.screenshot({path:info.outputPath(`home-${width}.png`),fullPage:true});
 await page.goto('/landing/');await expect(page.locator('.hero')).toBeVisible();
 await page.goto('/login/');await expect(page).toHaveURL(/\/$/);await expect(page.locator('.dh-overview')).toBeVisible();
});
test('public root and provider-only OTP, even with customer realm and unsafe next',async({page})=>{
 const calls=await fixture(page,false);await page.goto('/');await expect(page.locator('.hero')).toBeVisible();await expect(page.locator('footer .mkt-enamad')).toHaveAttribute('href',/^https:\/\/trustseal\.enamad\.ir\/\?id=760627&Code=/);await expect(page.locator('footer .mkt-enamad')).toHaveAttribute('rel','noopener');
 await page.goto('/login/?realm=customer&next=https://evil.test');await expect(page.getByRole('radio')).toHaveCount(0);
 await page.getByLabel('شمارهٔ موبایل').fill('09120000000');await page.getByRole('button',{name:'دریافت کد ورود'}).click();
 await page.getByLabel('کد شش‌رقمی').fill('123456');
 await expect(page.locator('.dh-overview')).toBeVisible();expect(new URL(page.url()).pathname).toBe('/');
 expect(calls).toContain('/v1/provider/auth/otp/request');expect(calls).not.toContain('/v1/customer/auth/otp/request');
});
test('calendar failure shows retry without misleading totals',async({page})=>{
 await fixture(page,true,true);await page.goto('/');await expect(page.getByRole('alert').filter({hasText:'تقویم در دسترس نیست'})).toBeVisible();await expect(page.locator('.dh-overview')).toHaveCount(0);
});

test('empty home gives an honest empty state and setup actions',async({page})=>{
 await fixture(page,true,false,true);await page.goto('/');await expect(page.getByRole('heading',{name:'هنوز نوبتی نداری',exact:true})).toBeVisible();await expect(page.locator('.dh-overview')).toContainText('۰نوبت امروز۰باقی‌مانده۰انجام شده۰لغو شده');
});
test('expired provider session clears private home on return to the tab',async({page})=>{
 await fixture(page);await page.goto('/');await expect(page.locator('.dh-overview')).toBeVisible();
 await page.route('**/v1/provider/profile',route=>route.fulfill({status:401,json:{code:'auth.session_expired',message:'وارد شوید',request_id:'test'}}));
 await page.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));
 await expect(page.locator('.hero')).toBeVisible();await expect(page.locator('.dh-appointment')).toHaveCount(0);
});

test('home coalesces notification bursts and keeps loaded totals during refresh',async({page})=>{
 const calls=await fixture(page);
 await page.goto('/');await expect(page.locator('.dh-overview')).toBeVisible();
 const before=calls.filter(path=>path==='/v1/provider/home').length;
 await page.evaluate(()=>{for(let index=0;index<20;index++)window.dispatchEvent(new Event('barbers-notifications-refresh'))});
 await expect.poll(()=>calls.filter(path=>path==='/v1/provider/home').length).toBe(before+1);
 await page.waitForTimeout(250);
 expect(calls.filter(path=>path==='/v1/provider/home').length).toBe(before+1);
 let release!:()=>void;
 const pending=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/provider/home?*',async route=>{await pending;await route.fallback()});
 await page.getByRole('button',{name:'به‌روزرسانی خانه',exact:true}).click();
 await expect(page.locator('.dh-overview')).toBeVisible();
 await expect(page.locator('.dh-skeleton')).toHaveCount(0);
 release();
 await expect(page.getByRole('button',{name:'به‌روزرسانی خانه',exact:true})).toBeEnabled();
});

test('protected shell reserves loading space with reduced motion',async({page})=>{
 await page.emulateMedia({reducedMotion:'reduce'});
 await fixture(page);
 let release!:()=>void;
 const pending=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/provider/workspace',async route=>{await pending;await route.fallback()});
 await page.goto('/');
 const skeleton=page.locator('.provider-main > .loading-skeleton');
 await expect(skeleton).toBeVisible();
 await expect(skeleton).toHaveAttribute('role','status');
 await expect(skeleton).toHaveAttribute('aria-live','polite');
 await expect(skeleton.locator('.skeleton-row b').first()).toHaveCSS('animation-name','none');
 await expect(page.locator('.dh-overview')).toHaveCount(0);
 release();await expect(page.locator('.dh-overview')).toBeVisible();
 await expect(skeleton).toHaveCount(0);
});

test('salon with custom intake and no approval service offers both actions', async ({page})=>{
 await fixture(page,true,false,false,true);
 await page.goto('/');
 await expect(page.getByRole('link',{name:'درخواست‌های نوبت',exact:true}).first()).toHaveAttribute('href','/provider/calendar/?request=list');
 await expect(page.getByRole('link',{name:'نوبت تازه',exact:true}).first()).toBeVisible();
});
