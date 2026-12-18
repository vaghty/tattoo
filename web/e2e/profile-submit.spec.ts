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
