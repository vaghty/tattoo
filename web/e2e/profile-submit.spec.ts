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
