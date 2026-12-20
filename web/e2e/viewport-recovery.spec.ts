import { test, expect, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

async function openSearch(page:Page,width:number) {
  await page.setViewportSize({width,height:820});
  await premiumFixture(page);
  await page.goto('/discover/');
  await expect.poll(()=>page.evaluate(()=>document.documentElement.style.getPropertyValue('--keyboard-inset'))).toBe('0px');
  const field=page.getByRole('searchbox',{name:'شهر و محله'});
  await field.fill('تهران');
  return field;
}

for(const width of [320,390,640,641,760,761,1440]){
  test('keyboard clearance and zoom at '+width,async({page})=>{
    const field=await openSearch(page,width);
    const nav=page.locator('.customer-nav');
    await page.evaluate(()=>{
      const view=window.visualViewport!;
      Object.defineProperties(view,{
        height:{configurable:true,value:520},offsetTop:{configurable:true,value:20},
      });
      view.dispatchEvent(new Event('resize'));
    });
    await expect.poll(()=>page.evaluate(()=>document.documentElement.style.getPropertyValue('--keyboard-inset'))).toBe('280px');
    if(width<=760)await expect(nav).toBeHidden();
    else await expect(nav).toBeVisible();
    await expect(field).toBeFocused();
    await page.evaluate(()=>{
      const view=window.visualViewport!;
      Object.defineProperty(view,'scale',{configurable:true,value:2});
      view.dispatchEvent(new Event('resize'));
    });
    await expect(nav).toBeVisible();
    await expect(page.locator('body')).not.toHaveAttribute('data-keyboard-open','');
    await field.blur();
    await expect(field).toHaveValue('تهران');
  });
}

test('layout-only resize and rotation restore navigation without VisualViewport',async({page})=>{
  await page.addInitScript(()=>Object.defineProperty(window,'visualViewport',{value:undefined}));
  const field=await openSearch(page,390);
  await page.setViewportSize({width:390,height:490});
  await expect(page.locator('.customer-nav')).toBeHidden();
  await page.setViewportSize({width:700,height:390});
  await expect(page.locator('.customer-nav')).toBeVisible();
  await expect(field).toHaveValue('تهران');
});
