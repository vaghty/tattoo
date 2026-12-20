import {test,expect,type Page} from '@playwright/test';
import {readFile} from 'node:fs/promises';
import {resolve,extname} from 'node:path';

// Exercise the production export without starting a server or sending live messages.
test.beforeEach(async({page})=>{
 if(process.env.PLAYWRIGHT_EXPORT!=='1')return;
 await page.route('**/*',async route=>{
  const path=new URL(route.request().url()).pathname;
  if(path.startsWith('/v1/'))return route.fallback();
  const suffix=path.endsWith('/')?(route.request().headers().rsc?'index.txt':'index.html'):'';
  const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out','.'+decodeURIComponent(path)+suffix);
  if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out')+'/'))return route.abort();
  try{await route.fulfill({body:await readFile(file),contentType:({'.html':'text/html','.txt':'text/x-component','.css':'text/css','.js':'text/javascript','.svg':'image/svg+xml','.woff2':'font/woff2','.png':'image/png'} as Record<string,string>)[extname(file)]||'application/octet-stream'})}catch{await route.fulfill({status:404,body:''})}
 });
});
const workspace={id:'w1',username:'arad',version:1,published:true,document:{name:'آرایشگاه آراد',owner_name:'آراد',address:'تهران، خیابان اول، پلاک ۱۲',neighborhood:'تهران',bio:'کوتاهی و استایل مو، با توجه به سلیقهٔ تو.',services:[{id:'s1',name:'کوتاهی مو',price_rial:'2500000',duration_minutes:45,deposit_percent:0,archived:false}],week:[{day:6,intervals:[{start:'09:00',end:'18:00'}]},{day:5,intervals:[]}],exceptions:[]}};
async function fixture(page:Page){
 let unread=0;
 const calls:string[]=[];
 await page.route('**/v1/**',route=>{
  const url=new URL(route.request().url()),path=url.pathname;calls.push(path);
  const send=(json:unknown)=>route.fulfill({json});
    // Fixture for the implemented client-offers contract.
    if(path.startsWith('/v1/provider/clients/')&&path.endsWith('/offers'))return route.fulfill({json:{items:[],history:[],notifications:[],preferences:{birthday:'',notifications:true,measurements:false},next_cursor:''}});
  if(path.endsWith('/notifications/stream'))return route.abort();
  if(path.endsWith('/profile'))return send({id:'p1',realm:path.includes('/provider/')?'provider':'customer',name:'آراد',phone:'+989120000000',version:1,csrf_token:'test',memberships:[]});
  if(path.endsWith('/workspace')||(path==='/v1/public/business'||path==='/v1/public/businesses/arad'))return send(workspace);
  if(path.endsWith('/availability'))return send({date:url.searchParams.get('date'),duration_minutes:45,slots:[{start:'10:00',end:'10:45'}]});
  if(path.endsWith('/calendar/range')||path==='/v1/public/businesses/arad/calendar')return send({days:[{date:url.searchParams.get('from'),spans:[{start:'00:00',end:'24:00',state:'closed'}],appointments:[]}]});
  if(path.endsWith('/content'))return send({items:[],avatar_media_id:'',version:1});
  if(path.endsWith('/notifications'))return send({items:[],unread_count:unread,next_cursor:''});
  if(path.endsWith('/clients'))return send({items:[{id:'c1',name:'علی رضایی',phone:'+989121234567',version:1,archived:false}],next_cursor:''});
  if(path.endsWith('/wallet'))return send({available_rial:'5000000',held_rial:'0',transactions:[],payments:[],outgoing:[],kyc:{state:'verified'},payments_enabled:false,refunds_enabled:false,payouts_enabled:false,kyc_enabled:false});
  if(path.endsWith('/campaigns'))return send({available:100,reserved:0,price_rial:'10000',enabled:false,items:[]});
  if(path==='/v1/public/businesses')return send([workspace]);
  return send({items:[],next_cursor:''});
 });
 return {calls,notice:()=>{unread=1}};
}
async function fits(page:Page){expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)}

for(const width of [320,768,1280,1920])test(`shared provider pages and navigation fit ${width}px`,async({page},info)=>{
 await fixture(page);await page.setViewportSize({width,height:900});
 for(const route of ['clients','profile','services','hours','account','money','campaigns','setup']){
  await page.goto('/provider/'+route+'/');
  if(route==='money'){
   await expect(page.locator('.provider-shell')).toHaveCount(0);
   await expect(page.getByRole('link',{name:'مدیریت اشتراک'})).toBeInViewport();
   await fits(page);
   continue;
  }
  await expect(page.locator('.provider-shell')).toBeVisible();
  await expect(page.getByRole('button',{name:'اعلان‌ها',exact:true})).toBeVisible();
  await expect(page.locator('.loading-skeleton')).toHaveCount(0);
  await fits(page);
  if(route==='clients'){
   const phone=page.locator('.client-list a[href^="tel:"]').first();
   await expect(phone).toBeVisible();
   expect(await phone.evaluate(el=>el.getBoundingClientRect().height)).toBeLessThan(40);
  }
  await expect.poll(()=>page.evaluate(()=>document.documentElement.scrollHeight<=innerHeight+1)).toBe(true);
  const layout=await page.evaluate(()=>{
   const shell=document.querySelector('.provider-layout')!.getBoundingClientRect();
   const sidebar=document.querySelector('.provider-sidebar')!.getBoundingClientRect();
   const main=document.querySelector('.provider-main')!.getBoundingClientRect();
   const content=document.querySelector('.provider-content')!.getBoundingClientRect();
   return {height:document.documentElement.scrollHeight,viewport:innerHeight,width:main.width,contentWidth:content.width,shellWidth:shell.width,sidebarWidth:sidebar.width,mainRight:main.right,sidebarLeft:sidebar.left};
  });
  expect(layout.height).toBeLessThanOrEqual(layout.viewport+1);
  if(width>760){
   expect(layout.width).toBeGreaterThan(layout.sidebarWidth);
   expect(Math.abs(layout.mainRight-layout.sidebarLeft)).toBeLessThanOrEqual(1);
   expect(layout.width+layout.sidebarWidth).toBeCloseTo(layout.shellWidth,0);
  }else expect(layout.width).toBeCloseTo(layout.shellWidth,0);
  expect(layout.contentWidth).toBeGreaterThanOrEqual(layout.width-1);
  await page.locator('.provider-content').evaluate(el=>{el.scrollTop=el.scrollHeight});
  await expect(page.locator('.provider-header')).toBeInViewport();
  await expect(page.locator('nav[aria-label="ناوبری اصلی کسب‌وکار"]')).toBeInViewport();
  if(route==='hours'||route==='setup')await expect(page.locator('.save-bar')).toBeInViewport();
  if(route==='services') {
   // A saved catalogue keeps navigation visible without the old idle footer.
   await expect(page.locator('.save-bar')).toHaveCount(0);
   await expect(page.getByRole('heading',{name:'خدمات و قیمت‌ها',level:1})).toHaveCount(1);
  }
  await page.locator('.provider-content').evaluate(el=>{el.scrollTop=0});
  if(width===320)await expect(page.locator('nav[aria-label="ناوبری اصلی کسب‌وکار"] a')).toHaveCount(4);
  await page.screenshot({path:info.outputPath(route+'-'+width+'.png'),fullPage:true,animations:'disabled'});
 }
});

test('client shortcut prefills booking and a time edit is retained on dismiss',async({page})=>{
 await fixture(page);await page.setViewportSize({width:320,height:844});await page.goto('/provider/clients/');
 await page.getByRole('link',{name:'نوبت',exact:true}).click();
 const dialog=page.getByRole('dialog');await expect(dialog.getByRole('combobox',{name:'مشتری',exact:true})).toHaveValue('c1');
 await expect(dialog.getByRole('button',{name:'۴۵ دقیقه',exact:true})).toHaveAttribute('aria-pressed','true');
 await dialog.getByLabel('جست‌وجوی مشتری').fill('علی');
 page.once('dialog',d=>d.dismiss());await page.keyboard.press('Escape');await expect(dialog).toBeVisible();
 page.once('dialog',d=>d.accept());await page.keyboard.press('Escape');await expect(dialog).toHaveCount(0);
});

test('inbox refresh works away from home and unread-write failure does not block the destination',async({page})=>{
 const f=await fixture(page);await page.goto('/provider/services/');await expect(page.getByRole('button',{name:'اعلان‌ها',exact:true})).toBeVisible();f.notice();
 await page.evaluate(()=>window.dispatchEvent(new Event('barbers-notifications-refresh')));
 await expect(page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'})).toBeVisible();
 await page.route('**/v1/provider/notifications?*',r=>r.fulfill({json:{unread_count:1,items:[{id:'n1',kind:'appointment.changed',title:'نوبت تغییر کرد',body:'جزئیات را ببین.',created_at:new Date().toISOString(),href:'/provider/calendar/'}]}}));
 await page.route('**/v1/provider/notifications/read',r=>r.fulfill({status:503,json:{message:'ارتباط برقرار نشد'}}));
 await page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'}).click();await page.getByRole('button',{name:/نوبت تغییر کرد/}).click();
 await expect(page).toHaveURL(/\/provider\/calendar\/$/);await expect(page.getByRole('dialog')).toHaveCount(0);
});

for(const width of [320,1280])test(`public profile services and closed hours fit ${width}px`,async({page},info)=>{
 await fixture(page);await page.setViewportSize({width,height:900});await page.goto('/business/?id=w1');
 await expect(page.getByRole('heading',{name:'آرایشگاه آراد',exact:true})).toBeVisible();
 await page.getByRole('tab',{name:'خدمات',exact:true}).click();
 await page.getByRole('button',{name:'انتخاب کوتاهی مو'}).click();
 await expect(page.locator('.business-actions').getByRole('link', {name:'رزرو نوبت'})).toHaveAttribute('href',/services=s1/);
 await fits(page);await page.screenshot({path:info.outputPath('public-'+width+'.png'),fullPage:true,animations:'disabled'});
 await page.getByRole('tab',{name:'اطلاعات',exact:true}).click();
 await expect(page.locator('.business-hours dl>div').filter({has:page.getByText(/^جمعه/)})).toContainText('تعطیل');
});

test('portfolio and bookings failures cannot masquerade as empty successful reads',async({page})=>{
 await fixture(page);
 await page.route('**/v1/public/content?*',r=>r.fulfill({status:503,json:{code:'service.unavailable',message:'نمونه‌کارها دریافت نشد'}}));
 await page.goto('/business/?id=w1');await expect(page.locator('main .request-state[role=alert]')).toBeVisible();await expect(page.getByText('هنوز نمونه‌کاری منتشر نشده')).toHaveCount(0);
 await page.route('**/v1/customer/bookings',r=>r.fulfill({status:503,json:{code:'service.unavailable',message:'نوبت‌ها دریافت نشد'}}));
 await page.goto('/wallet/');await expect(page.locator('.booking-list [role=alert]')).toBeVisible();await expect(page.getByText('هنوز نوبتی ثبت نکرده‌ای.')).toHaveCount(0);
 await expect(page.getByText('۵۰۰٬۰۰۰ تومان',{exact:true})).toHaveCount(0);
 await page.unroute('**/v1/customer/bookings');await page.locator('.booking-list').getByRole('button',{name:/تلاش|دوباره/}).click();await expect(page.getByText('هنوز نوبتی ثبت نکرده‌ای.')).toBeVisible();
});

test('customer account uses customer OTP without redirecting to provider login',async({page})=>{
 const f=await fixture(page);await page.route('**/v1/customer/profile',r=>r.fulfill({status:401,json:{code:'auth.session_expired',message:'وارد شوید'}}));
 await page.goto('/account/');await expect(page.getByLabel('شمارهٔ موبایل')).toBeVisible();await expect(page).toHaveURL(/\/account\/$/);
 await expect(page.getByRole('link',{name:'نوبت‌های من',exact:true})).toHaveAttribute('href','/wallet/');
 expect(f.calls.filter(p=>p.startsWith('/v1/provider/'))).toEqual([]);
});

test('missing payment and consent links offer recovery instead of endless loading',async({page})=>{
 await fixture(page);await page.goto('/payment/');await expect(page.locator('.request-state[role=alert]')).toContainText('شناسهٔ پرداخت');await expect(page.locator('.loading-skeleton')).toHaveCount(0);await expect(page.getByRole('link',{name:'بازگشت به نوبت‌های من'})).toBeVisible();
 await page.goto('/unsubscribe/');await expect(page.locator('main [role=alert]')).toBeVisible();await expect(page.getByRole('button',{name:'تأیید لغو دریافت'})).toBeDisabled();
});

for(const width of [320,1280])test(`landing has subscription disclosure and a readable layout at ${width}px`,async({page},info)=>{
 await page.setViewportSize({width,height:900});await page.route('**/v1/**',r=>r.fulfill({status:401,json:{code:'auth.session_expired',message:'وارد شوید'}}));await page.goto('/landing/');
 await expect(page.locator('.hero h1')).toBeVisible();await expect(page.locator('main')).not.toContainText(/کمیسیون|کارمزد|۳٪|3%/);
 await expect(page.locator('#landing-pricing-title')).toContainText('اشتراک');
 await expect(page.getByRole('link',{name:'ساخت صفحهٔ کسب‌وکار'}).first()).toHaveAttribute('href','/login/?next=%2Fprovider%2Fsetup%2F');
 await fits(page);await page.screenshot({path:info.outputPath('landing-'+width+'.png'),fullPage:true,animations:'disabled'});
});

for(const width of [320,390,768,1280])test(`portfolio, stories and independent calendar at ${width}px`,async({page},info)=>{
 const f=await fixture(page);await page.setViewportSize({width,height:900});await page.emulateMedia({reducedMotion:'reduce'});
 const items=Array.from({length:6},(_,i)=>({id:'post'+i,media_id:'photo'+i,kind:'post',caption:['کوتاهی و استایل','جزئیات اصلاح','فضای آرایشگاه'][i%3],archived:false,created_at:'2026-10-14T10:00:00Z',expires_at:null,version:1}));
 await page.route('**/v1/public/content?*',r=>r.fulfill({json:{avatar_media_id:'photo0',version:1,items:[...items,{...items[0],id:'story1',kind:'story',caption:'از نزدیک'}]}}));
 await page.route('**/v1/public/media/*',async r=>{const i=Number(new URL(r.request().url()).pathname.at(-1))||0;await r.fulfill({body:await readFile('public/images/'+['cut-fade','cut-classic','shop'][i%3]+'.svg'),contentType:'image/svg+xml'})});
 await page.goto('/business/?id=w1');await expect(page.locator('.business-gallery>button')).toHaveCount(6);
 await expect(page.locator('.public-availability')).toHaveCount(0);expect(f.calls.some(path=>path.endsWith('/availability'))).toBe(false);
 await fits(page);await page.screenshot({path:info.outputPath('portfolio-'+width+'.png'),fullPage:true,animations:'disabled'});
 const post=page.locator('.business-gallery>button').first();await post.click();const viewer=page.getByRole('dialog');await expect(viewer).toBeVisible();await expect(viewer.locator('img')).toBeVisible();
 await viewer.getByRole('button',{name:'نمونه‌کار بعدی'}).click();await expect(viewer.locator('.business-viewer-caption')).toContainText('جزئیات اصلاح');await page.keyboard.press('Escape');await expect(post).toBeFocused();
 await page.getByRole('button',{name:'دیدن استوری‌های کسب‌وکار'}).click();await expect(viewer.getByRole('button',{name:'مکث استوری'})).toBeVisible();await viewer.getByRole('button',{name:'مکث استوری'}).click();await expect(viewer.getByRole('button',{name:'ادامهٔ استوری'})).toBeVisible();await page.keyboard.press('Escape');
 const calendar = page.getByRole('tab',{name:'وقت‌های آزاد',exact:true});
 const infoTab = page.getByRole('tab',{name:'اطلاعات',exact:true});
 await calendar.click();
 const availability = page.locator('.public-availability');
 await availability.getByRole('checkbox', { name: /کوتاهی مو/ }).check();
 const firstDate = availability.locator('.availability-dates button').first();
 await expect(firstDate).toBeVisible();
 await expect(page.locator('.business-gallery')).not.toBeVisible();
 await fits(page);
 await page.screenshot({path:info.outputPath('public-calendar-'+width+'.png'),fullPage:true,animations:'disabled'});
 const firstWindowDate = await firstDate.textContent();
 await availability.getByRole('button',{name:'روزهای بیشتر',exact:true}).click();
 await expect(firstDate).toBeVisible();
 await expect(firstDate).not.toHaveText(firstWindowDate!);
 const nextWindowDate = await firstDate.textContent();
 await calendar.focus();await page.keyboard.press('ArrowLeft');
 await expect(infoTab).toBeFocused();await expect(infoTab).toHaveAttribute('aria-selected','true');
 await calendar.click();await expect(firstDate).toHaveText(nextWindowDate!);
});

test('failed portfolio image has an explicit fallback and a usable viewer',async({page})=>{
 await fixture(page);await page.route('**/v1/public/content?*',r=>r.fulfill({json:{avatar_media_id:'',items:[{id:'p1',media_id:'bad',kind:'post',caption:'تصویر تست',archived:false,created_at:'2026-10-14T10:00:00Z'}]}}));await page.route('**/v1/public/media/bad',r=>r.fulfill({status:404,body:''}));await page.goto('/business/?id=w1');
 await expect(page.locator('.business-gallery .business-image-fallback')).toBeVisible();await page.locator('.business-gallery>button').click();await expect(page.getByRole('dialog').getByText('تصویر در دسترس نیست')).toBeVisible();await page.getByRole('dialog').getByRole('button',{name:'بازخوانی تصویر'}).click();await expect(page.getByRole('dialog')).toBeVisible();
});

test('public profile survives development effect replay',async({page})=>{
 test.skip(process.env.PLAYWRIGHT_EXPORT==='1','Effect replay is exercised against the already-running development frontend.');
 await fixture(page);
 await page.goto('/business/?id=w1');
 await expect(page.getByRole('heading',{name:'آرایشگاه آراد',exact:true})).toBeVisible();
 await expect(page).toHaveURL(/\/business\/@arad$/);
 await expect(page.getByText('هنوز نمونه‌کاری منتشر نشده')).toBeVisible();
});
