import {test,expect} from '@playwright/test';
import {premiumFixture,workspace} from './helpers/premium-fixture';
for (const width of [320, 390, 1440]) {
 for (const [index, destination] of ['input[name=name]', '.service-catalogue-heading'].entries()) {
  test(`dirty checklist Edit ${index} stays local at ${width}px`, async ({page}) => {
   await page.setViewportSize({width, height: width === 320 ? 568 : 844});
   await premiumFixture(page);
   const writes: string[] = [];
   page.on('request', request => {
    if (new URL(request.url()).pathname.startsWith('/v1/provider/') &&
        !['GET', 'HEAD', 'OPTIONS'].includes(request.method())) writes.push(request.url());
   });
   await page.addInitScript(document => {
    const key = 'draft:setup:identity-fixture:premium-fixture:1';
    if (!sessionStorage.getItem(key)) sessionStorage.setItem(key, JSON.stringify({schema:1,key:key.slice(6),at:Date.now(),value:document}));
   }, {...workspace.document, name:'تغییر محلی'});
   await page.goto('/provider/setup/');
   const preview = page.locator('.publish-preview h2');
   await expect(preview).toHaveText('تغییر محلی');
   const edit = page.locator('.completion-list button').nth(index);
   await edit.focus();
   await edit.press('Enter');
   await expect(page.locator(destination)).toBeVisible();
   await page.keyboard.press('Tab');
   page.on('dialog', dialog => dialog.accept());
   await page.reload();
   await expect(preview).toHaveText('تغییر محلی');
   expect(writes).toEqual([]);
  });
 }

 test(`profile changes stay local across blur and reload until step submit at ${width}px`,async({page})=>{
 await page.setViewportSize({width, height: width === 320 ? 568 : 844});
 await premiumFixture(page);
 let writes=0;
 const model={...workspace,published:false,document:{...workspace.document,address:''}};
 await page.route('**/v1/provider/workspace*',route=>{
  const request=route.request();
  if(request.method()==='POST'){
   writes++;
   model.document=request.postDataJSON().document;
   model.version++;
  }
  return route.fulfill({json:model});
 });
 await page.goto('/provider/setup/');
 const name=page.locator('input[name=name]');
 await name.fill('آبی');
 await name.press('Tab');
 await page.waitForTimeout(800);
 expect(writes).toBe(0);
 page.on('dialog',d=>d.accept());
 await page.reload();
 await expect(name).toHaveValue('آبی');
 await page.locator('[name=address]').fill('تهران، کوچه تست');
 await name.focus();
 await page.waitForTimeout(800);
 expect(writes).toBe(0);
 await page.getByRole('button',{name:'ادامه',exact:true}).click();
 await expect.poll(()=>writes).toBe(1);
 await page.waitForTimeout(800);
 expect(writes).toBe(1);
 expect(model.document.name).toBe('آبی');
});

}

test('storage denial and duplicate Continue clicks do not autosave or duplicate a step',async({page})=>{
 await page.addInitScript(()=>{
  Object.defineProperty(window,'sessionStorage',{get(){throw new DOMException('Denied','SecurityError')}});
 });
 await premiumFixture(page);
 const model={...workspace,published:false,document:{...workspace.document,address:''}};
 let writes=0;
 await page.route('**/v1/provider/workspace*',async route=>{
  if(route.request().method()==='POST'){
   writes++;
   await new Promise(resolve=>setTimeout(resolve,300));
   model.document=route.request().postDataJSON().document;
   model.version++;
  }
  return route.fulfill({json:model});
 });
 await page.goto('/provider/setup/');
 const address=page.locator('[name=address]');
 await address.fill('تهران، کوچه دوم');
 await address.blur();
 await page.locator('input[name=name]').focus();
 await page.waitForTimeout(800);
 expect(writes).toBe(0);
 await page.getByRole('button',{name:'ادامه',exact:true}).evaluate(button=>{
  (button as HTMLButtonElement).click();
  (button as HTMLButtonElement).click();
 });
 await expect.poll(()=>model.document.address).toBe('تهران، کوچه دوم');
 expect(writes).toBe(1);
});

test('discard removes local workspace edits without submitting or resurrecting them',async({page})=>{
 await premiumFixture(page);
 let writes=0;
 const model={...workspace,published:false,document:{...workspace.document,address:''}};
 await page.route('**/v1/provider/workspace*',route=>{
  if(route.request().method()==='POST')writes++;
  return route.fulfill({json:model});
 });
 await page.goto('/provider/setup/');
 const name=page.locator('input[name=name]');
 await name.fill('نسخهٔ موقت');
 const discard=page.getByRole('button',{name:'حذف پیش‌نویس این صفحه'});
 page.once('dialog',dialog=>dialog.dismiss());
 await discard.click();
 await expect(name).toHaveValue('نسخهٔ موقت');
 page.once('dialog',dialog=>dialog.accept());
 await discard.click();
 await expect(name).toHaveValue(model.document.name);
 await expect(discard).toHaveCount(0);
 await page.reload();
 await expect(name).toHaveValue(model.document.name);
 expect(writes).toBe(0);
});

for(const recovery of ['reapply','discard','stale'] as const){
 test('workspace revision conflict '+recovery,async({page})=>{
  await page.setViewportSize({width:320,height:568});
  await premiumFixture(page);
  const original={...workspace,published:false,document:{...workspace.document,address:''}};
  const current={...original,version:2,document:{...original.document,bio:'معرفی تازه'}};
  const writes:Array<{version:string,document:typeof original.document}>=[];
  let stale=recovery==='stale';
  await page.route('**/v1/provider/workspace*',route=>{
   const request=route.request();
   if(request.method()==='POST'){
    writes.push({version:request.headers()['if-match'],document:request.postDataJSON().document});
    if(writes.length===1)return route.fulfill({status:412,json:{code:'workspace.conflict'}});
    return route.fulfill({json:{...current,version:3,document:writes[1].document}});
   }
   return route.fulfill({json:writes.length&&!stale?current:original});
  });
  await page.goto('/provider/setup/');
  const address=page.locator('[name=address]');
  await address.fill('تهران، کوچه دوم');
  const submit=page.getByRole('button',{name:'ادامه',exact:true});
  await submit.click();
  const panel=page.locator('.conflict-panel').first();
  if(stale){
   await expect(page.getByRole('button',{name:'بررسی دوبارهٔ نسخهٔ ذخیره‌شده'})).toBeVisible();
   stale=false;
   await page.getByRole('button',{name:'بررسی دوبارهٔ نسخهٔ ذخیره‌شده'}).click({timeout:5000});
  }
  await expect(panel).toBeVisible();
  await expect(submit).toHaveCount(0);
  await expect(panel.getByRole('heading')).toBeFocused();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
  if(process.env.CONFLICT_SCREENSHOT&&recovery==='reapply')await page.screenshot({path:process.env.CONFLICT_SCREENSHOT});
  await panel.getByRole('button',{name:recovery==='discard'?'استفاده از نسخهٔ تازه':'نگه داشتن پیش‌نویس برای ذخیره'}).click();
  expect(writes).toHaveLength(1);
  if(recovery==='discard'){
   await expect(address).toHaveValue('');
   expect(await page.evaluate(()=>sessionStorage.getItem('draft:setup:identity-fixture:premium-fixture:1'))).toBeNull();
   return;
  }
  await expect(address).toHaveValue('تهران، کوچه دوم');
  await submit.click();
  await expect.poll(()=>writes.length).toBe(2);
  expect(writes[1]).toEqual({version:'"2"',document:{...current.document,address:'تهران، کوچه دوم'}});
 });
}

for(const removed of [false,true]){
 test('service conflict protects identity after '+(removed?'removal':'reorder'),async({page})=>{
  await premiumFixture(page);
  const [first,second]=workspace.document.services;
  const fresh={...workspace,version:2,published:false,document:{...workspace.document,services:removed?[second]:[second,first]}};
  const writes:Array<typeof workspace>=[];
  await page.route('**/v1/provider/workspace*',route=>{
   const request=route.request();
   if(request.method()==='POST'){
    writes.push(request.postDataJSON());
    if(writes.length===1)return route.fulfill({status:412,json:{code:'workspace.conflict'}});
    return route.fulfill({json:{...fresh,...writes[1],version:3}});
   }
   return route.fulfill({json:writes.length?fresh:workspace});
  });
  await page.goto('/provider/services/');
  await page.getByRole('button',{name:'ویرایش '+first.name}).click();
  const dialog=page.getByRole('dialog');
  await dialog.getByLabel(/نام خدمت/).fill('خدمت ویرایش‌شده');
  const submit=dialog.getByRole('button',{name:'ادامه',exact:true});
  await submit.click();
  await expect(dialog.getByText('اطلاعات این صفحه تغییر کرده است')).toBeVisible();
  const keep=dialog.getByRole('button',{name:'نگه داشتن پیش‌نویس برای ذخیره'});
  if(removed){
   await expect(keep).toHaveCount(0);
   await dialog.getByRole('button',{name:'استفاده از نسخهٔ تازه'}).click();
   await expect(dialog).toHaveCount(0);
   expect(writes).toHaveLength(1);
   return;
  }
  await keep.click();
  expect(writes).toHaveLength(1);
  await submit.click();
  await expect.poll(()=>writes.length).toBe(2);
  expect(writes[1].published).toBe(false);
  expect(writes[1].document.services).toEqual([second,{...first,name:'خدمت ویرایش‌شده'}]);
 });
}

test('workspace drafts and pending offer keys cannot follow a provider change or logout',async({page})=>{
 await premiumFixture(page);
 let actor='provider-a',writes=0;
 const model={...workspace,published:false,document:{...workspace.document,address:''}};
 await page.route('**/v1/provider/profile',route=>actor?
  route.fulfill({json:{id:actor,realm:'provider',name:'آراد',phone:'+989120000000',version:1,csrf_token:'fixture-secret',memberships:[],test_mode:true}}):
  route.fulfill({status:401,json:{code:'auth.session_expired',message:'ورود لازم است'}}));
 await page.route('**/v1/provider/workspace*',route=>{
  if(route.request().method()!=='GET')writes++;
  return route.fulfill({json:model});
 });
 const change=async(id:string)=>{
  actor=id;
  await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'provider'}})));
 };
 const saved=()=>page.evaluate(()=>JSON.stringify({...sessionStorage}));
 const name=page.locator('input[name=name]');
 await page.goto('/provider/setup/');
 await name.fill('local-edit-a');
 await expect.poll(saved).toContain('local-edit-a');
 expect(await saved()).not.toContain('fixture-secret');
 await page.evaluate(()=>sessionStorage.setItem('vaghty:offer:v1:fixture','pending-a'));
 await change('provider-b');
 await expect(name).toHaveValue(model.document.name);
 expect(await saved()).not.toMatch(/local-edit-a|pending-a/);
 await name.fill('local-edit-b');
 await expect.poll(saved).toContain('local-edit-b');
 await change('');
 await expect(name).toHaveCount(0);
 await expect.poll(saved).not.toContain('local-edit-b');
 expect(writes).toBe(0);
});
