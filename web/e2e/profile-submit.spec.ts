import {test,expect} from '@playwright/test';
import {premiumFixture,workspace} from './helpers/premium-fixture';
test('profile changes stay local across blur and reload until step submit',async({page})=>{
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
