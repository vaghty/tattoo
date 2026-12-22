import {test,expect} from '@playwright/test';
import {premiumFixture,workspace} from './helpers/premium-fixture';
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

test('studio calendar ignores catalogue booking links and offers requests instead',async({page})=>{
 await page.setViewportSize({width:320,height:568});
 await premiumFixture(page);
 const studio={...workspace,business_type:'tattoo',published:true,document:{...workspace.document,services:[]}};
 await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:studio}));
 await page.goto('/provider/calendar/?book=1&start=10:00');
 const calendar=page.locator('.calendar-workspace');
 await expect(calendar.getByRole('link',{name:'درخواست‌ها',exact:true})).toHaveAttribute('href','/provider/calendar/?request=list');
 await expect(calendar.getByRole('link',{name:'ویرایش ساعت کاری'})).toHaveAttribute('href','/provider/setup/');
 await expect(page.getByRole('dialog')).toHaveCount(0);
 await expect(calendar.getByRole('button',{name:'نوبت دستی'})).toHaveCount(0);
 await expect(calendar.locator('.setup-nudge')).toHaveCount(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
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
