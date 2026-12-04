import { expect, test } from '@playwright/test';
import { premiumFixture, workspace } from './helpers/premium-fixture';

test('same portfolio posts remain in the main tab and service viewer navigation is scoped',async({page})=>{
  await premiumFixture(page);
  await page.setViewportSize({width:320,height:844});
  const [hair,beard]=workspace.document.services;
  const items=[
    {id:'one',media_id:'photo1',kind:'post',caption:'مدل مشترک',archived:false,version:1},
    {id:'two',media_id:'photo2',kind:'post',caption:'پست مستقل',archived:false,version:1},
    {id:'three',media_id:'photo3',kind:'post',caption:'مدل مو',archived:false,version:1},
  ];
  await page.route('**/v1/public/content?*',route=>route.fulfill({json:{
    avatar_media_id:'',version:1,items,service_portfolios:[
      {service_id:'hair',post_ids:['three','one'],cover_post_id:'one'},
      {service_id:'beard',post_ids:['one'],cover_post_id:'one'},
    ],
  }}));
  await page.goto('/business/@arad');
  const posts=page.getByRole('tabpanel',{name:'نمونه‌کارها'});
  await expect(posts.getByRole('button',{name:'مدل مشترک'})).toBeVisible();
  await expect(posts.getByRole('button',{name:'پست مستقل'})).toBeVisible();
  await page.getByRole('tab',{name:'خدمات'}).click();
  const hairButton=page.getByRole('button',{name:'نمونه‌کارهای '+hair.name});
  const beardButton=page.getByRole('button',{name:'نمونه‌کارهای '+beard.name});
  await expect(hairButton.locator('xpath=..').locator('img')).toHaveAttribute('src','/v1/public/media/photo1');
  await hairButton.click();
  const dialog=page.getByRole('dialog');
  await expect(dialog.getByRole('heading',{name:'نمونه‌کارهای '+hair.name})).toBeVisible();
  await expect(dialog.getByRole('img',{name:'مدل مو'})).toBeVisible();
  await page.keyboard.press('ArrowLeft');
  await expect(dialog.getByRole('img',{name:'مدل مشترک'})).toBeVisible();
  await page.keyboard.press('ArrowLeft');
  await expect(dialog.getByRole('img',{name:'مدل مشترک'})).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(hairButton).toBeFocused();
  await beardButton.click();
  await expect(dialog.getByRole('heading',{name:'نمونه‌کارهای '+beard.name})).toBeVisible();
  await expect(dialog.getByRole('img',{name:'مدل مشترک'})).toBeVisible();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
});
