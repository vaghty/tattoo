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

for (const outcome of ['committed','unknown','conflict','invalid'] as const) {
 test('studio publication recovery: '+outcome, async ({page}) => {
  await page.setViewportSize({width:320,height:568});
  await premiumFixture(page);
  const initial = {...workspace,business_type:'tattoo',published:false,document:{...workspace.document,services:[]}};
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
  if(outcome==='unknown'){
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
  expect(writes).toHaveLength(outcome==='unknown'?2:1);
  expect(writes[0].key).toBeTruthy();
  expect(writes[0].version).toBe('"1"');
  if(outcome==='unknown')expect(writes[1]).toEqual(writes[0]);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
 });
}
