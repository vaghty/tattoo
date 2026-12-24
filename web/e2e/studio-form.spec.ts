import {test,expect} from '@playwright/test';
import {premiumFixture,workspace} from './helpers/premium-fixture';
import {addDays} from '../components/calendar/model';
import {today} from '../lib/format';
test('studio editor keeps the reference locked and hides the catalogue',async({page})=>{
 await page.setViewportSize({width:360,height:800});
 await premiumFixture(page);
 const studio={...workspace,business_type:'tattoo',published:false,document:{...workspace.document,name:'استودیو آبی',bio:'',services:[]}};
 await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:studio}));
 await page.goto('/provider/setup/');
 await expect(page.getByRole('heading',{name:'پرسش‌های طراحی'})).toBeVisible({timeout:5000});
 await expect(page.getByText('خدمات',{exact:true})).toHaveCount(0);
 await expect(page.getByText(/تصویر طرح یا نمونه/)).toBeVisible();
 await expect(page.getByRole('button',{name:'انتشار'})).toBeDisabled();
 await page.getByLabel('پرسش‌ها را تأیید می‌کنم').check();
 await expect(page.getByRole('button',{name:'انتشار'})).toBeEnabled();
 if(process.env.STUDIO_SCREENSHOT)await page.screenshot({path:process.env.STUDIO_SCREENSHOT,fullPage:true});
});

for (const outcome of ['committed','unknown','reload','conflict','invalid'] as const) {
 test('studio publication recovery: '+outcome, async ({page}) => {
  await page.setViewportSize({width:320,height:568});
  await premiumFixture(page);
  const initial = {...workspace,business_type:'tattoo',published:false,document:{...workspace.document,name:'استودیو نیلی',services:[]}};
  let server = initial;
  const writes: {key:string; body:string; version:string}[] = [];
  await page.route('**/v1/provider/workspace*', async route => {
   const request = route.request();
   if(request.method()==='POST'){
    const headers=request.headers();
    writes.push({key:headers['idempotency-key'],body:request.postData()!,version:headers['if-match']});
    if(outcome==='invalid')return route.fulfill({status:422,json:{code:'validation.invalid'}});
    if(outcome==='conflict'){
     server={...initial,version:2,document:{...initial.document,name:'نسخهٔ دیگر'}};
     return route.fulfill({status:412,json:{code:'workspace.conflict'}});
    }
    if(outcome==='committed'||writes.length===2)server={...initial,...request.postDataJSON(),version:2};
    if(writes.length===1)return route.abort();
   }
   await route.fulfill({json:server});
  });
  await page.goto('/provider/setup/');
  const field=page.getByLabel('نام استودیو');
  await field.fill('استودیو نیلی');
  await page.getByLabel('پرسش‌ها را تأیید می‌کنم').check();
  await page.getByRole('button',{name:'انتشار',exact:true}).click();
  if(outcome==='reload'){
   await expect(page.getByRole('button',{name:'بررسی دوبارهٔ انتشار'})).toBeEnabled();
   page.once('dialog',dialog=>void dialog.accept());
   await page.reload();
   await expect(field).toBeDisabled();
   expect(writes).toHaveLength(1);
  }
  if(outcome==='unknown'||outcome==='reload'){
   await expect(field).toBeDisabled();
   await page.getByRole('button',{name:'بررسی دوبارهٔ انتشار'}).click();
  }
  if(outcome==='conflict'){
   await expect(page.getByText(/نسخهٔ تازه‌ای/)).toBeVisible();
   await expect(field).toHaveValue('استودیو نیلی');
   await page.getByRole('button',{name:/کنار گذاشتن تغییرات/}).click();
   await expect(field).toHaveValue('نسخهٔ دیگر');
  }else if(outcome==='invalid'){
   await expect(page.getByText(/انتشار انجام نشد/)).toBeVisible();
   await expect(field).toBeEditable();
   await expect(field).toHaveValue('استودیو نیلی');
  }else{
   await expect(page.getByText('صفحه و پرسش‌ها منتشر شدند.')).toBeVisible();
  }
  expect(writes).toHaveLength(outcome==='unknown'||outcome==='reload'?2:1);
  expect(writes[0].key).toBeTruthy();
  expect(writes[0].version).toBe('"1"');
  if(outcome==='unknown'||outcome==='reload')expect(writes[1]).toEqual(writes[0]);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
 });
}

for(const width of [320,390,1440]){
 test('studio opens daily operations without a service catalogue at '+width,async({page})=>{
  await page.setViewportSize({width,height:width===320?568:900});
  await premiumFixture(page);
  const studio={...workspace,business_type:'tattoo',document:{...workspace.document,name:'استودیو نیلی',services:[]}};
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:studio}));
  await page.goto('/provider/');
  const nav=page.getByRole('navigation',{name:'ناوبری اصلی کسب‌وکار'});
  await expect(nav.getByRole('link',{name:'امروز'})).toHaveAttribute('aria-current','page');
  await expect(nav.getByRole('link',{name:'درخواست‌ها'})).toHaveAttribute('href','/provider/calendar/?request=list');
  await expect(page.locator('.studio-editor')).toHaveCount(0);
  await expect(page.locator('#next-heading')).toBeVisible();
  if(process.env.TODAY_SHOT)await page.screenshot({path:process.env.TODAY_SHOT+width+'.png'});
  await expect(page.getByText('خدمات',{exact:true})).toHaveCount(0);
  await page.locator('.provider-menu-trigger').click();
  await expect(page.getByRole('dialog').getByText('خدمات',{exact:true})).toHaveCount(0);
  await expect(page.getByRole('dialog').getByRole('link',{name:'صفحه و پرسش‌های استودیو'})).toHaveAttribute('href','/provider/setup/');
  expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
 });
}

test('discard studio draft restores the published form without a mutation',async({page})=>{
 await premiumFixture(page);
 const studio={...workspace,business_type:'tattoo',document:{...workspace.document,name:'استودیو نیلی',services:[]}};
 let writes=0;
 await page.route('**/v1/provider/workspace*',route=>{
  if(route.request().method()==='POST')writes++;
  return route.fulfill({json:studio});
 });
 await page.goto('/provider/setup/');
 const name=page.getByLabel('نام استودیو');
 await name.fill('نسخهٔ محلی');
 await expect.poll(()=>page.evaluate(()=>Object.keys(sessionStorage).some(k=>k.startsWith('draft:studio:')))).toBe(true);
 await page.reload();
 await expect(name).toHaveValue('نسخهٔ محلی');
 page.once('dialog',dialog=>dialog.accept());
 await page.getByRole('button',{name:'حذف پیش‌نویس استودیو'}).click();
 await expect(name).toHaveValue(studio.document.name);
 await page.reload();
 await expect(name).toHaveValue(studio.document.name);
 expect(writes).toBe(0);
});

for (const outcome of ['confirmed','malformed','conflict'] as const) {
 test('studio manual appointment stays service-free, explicit and recoverable: '+outcome,async({page})=>{
  await page.setViewportSize({width:320,height:820});
  await premiumFixture(page);
  const day=addDays(today(),2);
  const studio={...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[]}};
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:studio}));
  const writes:{key:string;body:unknown}[]=[];
  const receipt={id:'apt_studio',kind:'tattoo_manual',client_id:'client1',client_name:'علی رضایی',
   service_id:'',service_name:'جلسه تتو',services:[],price_rial:'',payment_mode:'none',status:'confirmed',version:1,customer_booking:false,online_rial:'0',offline_rial:'0',
   starts_at:new Date(day+'T10:00:00+03:30').toISOString(),ends_at:new Date(day+'T10:30:00+03:30').toISOString()};
  await page.route('**/v1/provider/appointments',async route=>{
   const request=route.request();
   writes.push({key:request.headers()['idempotency-key'],body:request.postDataJSON()});
   if(outcome==='malformed'&&writes.length===1)return route.fulfill({json:{id:'not-a-confirmation'}});
   if(outcome==='conflict')return route.fulfill({status:409,json:{code:'shop.schedule_conflict'}});
   return route.fulfill({json:receipt});
  });
  await page.goto('/provider/calendar/?book=1&date='+day+'&start=10:00&client=client1');
  const dialog=page.getByRole('dialog');
  await expect(dialog.getByRole('heading',{name:'نوبت دستی تازه'})).toBeVisible();
  await expect(dialog.getByLabel('خدمت',{exact:true})).toHaveCount(0);
  expect(writes).toHaveLength(0);
  await dialog.getByRole('button',{name:'ثبت نوبت',exact:true}).click();
  if (outcome==='malformed') {
   await expect(page.getByRole('status').filter({hasText:'نوبت ثبت شد.'})).toHaveCount(0);
   await expect(dialog.getByRole('button',{name:'بررسی نتیجهٔ همان درخواست'})).toBeEnabled();
   await expect(dialog.getByLabel('مدت دلخواه (دقیقه)')).toBeDisabled();
   await dialog.getByRole('button',{name:'بررسی نتیجهٔ همان درخواست'}).click();
  }
  if(outcome==='conflict'){
   await expect(dialog.getByText('این بازه دیگر آزاد نیست یا با ساعت کاری تداخل دارد. زمان دیگری انتخاب کن.')).toBeVisible();
   await expect(page.getByRole('status').filter({hasText:'نوبت ثبت شد.'})).toHaveCount(0);
   await expect(dialog.getByLabel('مدت دلخواه (دقیقه)')).toBeEditable();
  } else {
   await expect(page.getByRole('status').filter({hasText:'نوبت ثبت شد.'})).toBeVisible();
   await expect(dialog).toHaveCount(0);
   const calendar=page.locator('.calendar-workspace');
   await expect(calendar.getByRole('link',{name:'درخواست‌ها',exact:true})).toHaveAttribute('href','/provider/calendar/?request=list');
   await expect(calendar.getByRole('link',{name:'ویرایش ساعت کاری'})).toHaveAttribute('href','/provider/setup/');
   await expect(calendar.getByRole('button',{name:'نوبت دستی'})).toBeEnabled();
  }
  expect(writes).toHaveLength(outcome==='malformed'?2:1);
  expect(writes[0].key).toBeTruthy();
  expect(writes[0].body).toEqual({kind:'tattoo_manual',date:day,start:'10:00',duration_minutes:30,client_id:'client1'});
  if(outcome==='malformed')expect(writes[1]).toEqual(writes[0]);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBeLessThanOrEqual(321);
 });
}

test('studio without working hours cannot start a manual appointment but still reaches requests',async({page})=>{
 await premiumFixture(page);
 const studio={...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[],week:workspace.document.week.map(day=>({...day,intervals:[]}))}};
 await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:studio}));
 await page.goto('/provider/calendar/?book=1&start=10:00&client=client1');
 const calendar=page.locator('.calendar-workspace');
 await expect(calendar.getByRole('link',{name:'درخواست‌ها',exact:true})).toHaveAttribute('href','/provider/calendar/?request=list');
 await expect(calendar.getByRole('button',{name:'نوبت دستی'})).toBeDisabled();
 await expect(page.getByRole('dialog')).toHaveCount(0);
});

test('studio edits survive cancelled navigation and discard clears the guard',async({page})=>{
 await premiumFixture(page);
 const studio={...workspace,business_type:'tattoo',published:false,document:{...workspace.document,services:[]}};
 let writes=0;
 await page.route('**/v1/provider/workspace*',route=>{
  if(route.request().method()==='POST')writes++;
  return route.fulfill({json:studio});
 });
 await page.goto('/provider/setup/');
 const name=page.getByLabel('نام استودیو');
 await name.fill('استودیو موقت');
 const link=page.getByRole('link',{name:'تقویم',exact:true});
 let prompts=0;
 page.on('dialog',async dialog=>{
  prompts++;
  if(prompts===2)await dialog.accept();else await dialog.dismiss();
 });
 await link.click();
 expect(prompts).toBe(1);
 await expect(name).toHaveValue('استودیو موقت');
 await page.getByRole('button',{name:'حذف پیش‌نویس استودیو'}).click();
 await expect(name).toHaveValue(studio.document.name);
 await link.click();
 await expect(page).toHaveURL(/provider\/calendar\//);
 expect(prompts).toBe(2);
 expect(writes).toBe(0);
});

for(const [path,width] of [['setup',320],['services',390],['profile',1440]] as const){
 test('studio editor uses one workspace landmark at '+path,async({page})=>{
  await page.setViewportSize({width,height:844});
  await premiumFixture(page);
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:{
   ...workspace,business_type:'tattoo',document:{...workspace.document,services:[]}
  }}));
  await page.goto('/provider/'+path+'/');
  await expect(page.getByRole('form',{name:'پرسش‌های طراحی'})).toBeVisible();
  await expect(page.getByRole('main')).toHaveCount(1);
  await expect(page.getByRole('heading',{level:1})).toHaveCount(1);
  const nav=page.getByRole('navigation',{name:'ناوبری اصلی کسب‌وکار'});
  await expect(nav.getByRole('link',{name:'صفحهٔ من'})).toHaveAttribute('aria-current','page');
  await expect(nav.getByRole('link',{name:'خدمات'})).toHaveCount(0);
  await page.evaluate(()=>document.documentElement.style.fontSize='200%');
  const name=page.getByLabel('نام استودیو');
  await name.fill('Ink ۱۲ تهران');
  await expect(name).toHaveCSS('direction','ltr');
  await name.fill('تهران Ink ۱۲');
  await expect(name).toHaveCSS('direction','rtl');
  expect(await page.locator('.studio-editor').evaluate(el=>el.scrollWidth-el.clientWidth)).toBeLessThanOrEqual(1);
 });
}

test('rejected studio edits leave the published questionnaire intact at 200% text',async({page})=>{
  await page.setViewportSize({width:320,height:680});
  await premiumFixture(page);
  const original='اندازه تقریبی';
  const edit='پرسش منتشر نشده';
  const questions=Array.from({length:16},(_,i)=>({
    id:'size'+i,kind:'short',label:i?'پرسش بلند درباره طرح '+i:original,required:true
  }));
  const studio={...workspace,business_type:'tattoo',document:{...workspace.document,services:[],
    studio_form:{version:6,confirmed:true,questions}}};
  const submitted:string[]=[];
  await page.route('**/v1/provider/workspace*',route=>{
    if(route.request().method()==='GET')return route.fulfill({json:studio});
    submitted.push(route.request().postDataJSON().document.studio_form.questions[0].label);
    return route.fulfill({status:422,json:{code:'validation.invalid'}});
  });
  await page.route('**/v1/public/businesses/arad',route=>route.fulfill({json:studio}));
  await page.goto('/provider/setup/');
  await page.evaluate(()=>document.documentElement.style.fontSize='200%');
  const field=page.getByLabel('پرسش ۱',{exact:true});
  await field.fill(edit);
  await expect(field).toBeFocused();
  await field.press('End');
  await field.press('ArrowLeft');
  await expect(field).toBeFocused();
  expect(submitted).toHaveLength(0);
  await expect(page.getByRole('button',{name:'انتشار',exact:true})).toBeDisabled();
  await page.getByLabel('پرسش‌ها را تأیید می‌کنم').check();
  const publish=page.getByRole('button',{name:'انتشار',exact:true});
  await publish.focus();
  await expect(publish).toBeInViewport();
  await publish.press('Enter');
  await expect(page.getByText(/انتشار انجام نشد/)).toBeVisible();
  expect(submitted).toEqual([edit]);
  await expect(field).toHaveValue(edit);
  expect(await page.locator('.studio-editor').evaluate(el=>el.scrollWidth-el.clientWidth)).toBeLessThanOrEqual(1);
  page.on('dialog',dialog=>dialog.accept());
  await page.goto('/business/@arad');
  await page.getByRole('link',{name:'ارسال طرح'}).click();
  await expect(page.getByLabel(new RegExp(original))).toBeVisible();
  await expect(page.getByLabel(new RegExp(edit))).toHaveCount(0);
});

const manualDay=addDays(today(),2);
test('manual tattoo: grid-aligned start error points to time control, rather than valid duration',async({page})=>{
  await page.setViewportSize({width:320,height:820});
  await premiumFixture(page);
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:{...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[]}}}));
  const writes:string[]=[];
  await page.route('**/v1/provider/appointments',r=>{if(r.request().method()==='POST')writes.push(r.request().postData()??'');return r.fulfill({status:422,json:{code:'validation.invalid'}});});
  await page.goto('/provider/calendar/?book=1&date='+manualDay+'&start=10:07&client=client1');
  const dialog=page.getByRole('dialog',{name:'نوبت دستی تازه'});
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole('button',{name:'ساعت شروع',exact:true})).toContainText('10:07');
  await expect(dialog.getByLabel('مدت دلخواه (دقیقه)')).toHaveValue('30');
  await dialog.getByRole('button',{name:'ثبت نوبت',exact:true}).click();
  await expect(dialog.getByRole('alert')).toContainText('گام‌های ۵ دقیقه‌ای');
  expect(writes).toEqual([]);
  await expect(dialog.getByRole('button',{name:'ساعت شروع',exact:true})).toBeFocused({timeout:1500});
});

test('manual tattoo dialog at enlarged text retains reachable submit and no horizontal reflow overflow',async({page})=>{
  await page.setViewportSize({width:320,height:680});
  await premiumFixture(page);
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:{...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[]}}}));
  await page.goto('/provider/calendar/?book=1&date='+manualDay+'&start=10:00&client=client1');
  const dialog=page.getByRole('dialog',{name:'نوبت دستی تازه'});
  await expect(dialog).toBeVisible();
  await page.evaluate(()=>document.documentElement.style.fontSize='200%');
  const submit=dialog.getByRole('button',{name:'ثبت نوبت',exact:true});
  await submit.scrollIntoViewIfNeeded();
  await expect(submit).toBeInViewport();
  await expect(submit).toBeEnabled();
  const sizes=await dialog.evaluate(el=>({dialogOverflow:el.scrollWidth-el.clientWidth,pageOverflow:document.documentElement.scrollWidth-innerWidth,dir:getComputedStyle(el).direction}));
  expect(sizes.dir).toBe('rtl'); expect(sizes.pageOverflow).toBeLessThanOrEqual(1); expect(sizes.dialogOverflow).toBeLessThanOrEqual(1);
});

test('manual tattoo keyboard focus stays in sheet and restores opener without writes',async({page})=>{
  await page.setViewportSize({width:320,height:680});
  await page.emulateMedia({reducedMotion:'reduce'});
  await premiumFixture(page);
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:{...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[]}}}));
  let writes=0;
  page.on('request',req=>{if(req.method()!=='GET'&&new URL(req.url()).pathname==='/v1/provider/appointments')writes++;});
  await page.goto('/provider/calendar/?date='+manualDay);
  const opener=page.getByRole('button',{name:'نوبت دستی',exact:true});
  await opener.focus(); await page.keyboard.press('Enter');
  const dialog=page.getByRole('dialog',{name:'نوبت دستی تازه'});
  await expect(dialog).toBeVisible();
  for(const key of ['Tab','Shift+Tab']) for(let i=0;i<18;i++){
   await page.keyboard.press(key);
   expect(await dialog.evaluate(el=>el.contains(document.activeElement))).toBe(true);
  }
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(opener).toBeFocused();
  expect(writes).toBe(0);
});

test('new manual tattoo detail does not mislead with online or in-person payment totals',async({page})=>{
  await page.setViewportSize({width:320,height:680}); await premiumFixture(page);
  await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:{...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[]}}}));
  const apt={id:'apt_typed',kind:'tattoo_manual',client_id:'client1',client_name:'علی رضایی',service_id:'',service_name:'جلسه تتو',services:[],price_rial:'',payment_mode:'none',online_rial:'0',offline_rial:'0',status:'confirmed',version:1,starts_at:new Date(manualDay+'T10:00:00+03:30').toISOString(),ends_at:new Date(manualDay+'T10:30:00+03:30').toISOString()};
  await page.route('**/v1/provider/calendar/range?*',route=>route.fulfill({json:{days:[{date:manualDay,spans:[{state:'booked',start:'10:00',end:'10:30'}],appointments:[apt]}]}}));
  await page.goto('/provider/calendar/?date='+manualDay+'&appointment='+apt.id);
  const dialog=page.getByRole('dialog',{name:'جزئیات نوبت'});
  await expect(dialog.getByText('بدون پرداخت در وقتی')).toBeVisible();
  await expect(dialog.getByText(/آنلاین:.*حضوری:/)).toHaveCount(0,{timeout:1500});
});
