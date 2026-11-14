import { test, expect } from '@playwright/test';
import { premiumFixture as fixture, settled } from './helpers/premium-fixture';

for (const [theme, color] of [['light', '#fff9f5'], ['dark', '#1c171e']] as const) test(`browser chrome and offline materials use the ${theme} relaunch palette`, async ({ page }) => {
  await fixture(page); await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
  await page.goto('/account/'); await settled(page);
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
  await expect.poll(() => page.locator('meta[name="theme-color"]').evaluateAll(nodes => nodes.length > 0 && nodes.every(node => node.getAttribute('content')?.toLowerCase() === getComputedStyle(document.documentElement).getPropertyValue('--background').trim().toLowerCase()))).toBe(true);
  expect(await page.locator('meta[name="theme-color"]').first().getAttribute('content')).toMatch(new RegExp('^' + color + '$', 'i'));
  const manifest = await page.evaluate(() => fetch('/manifest.webmanifest').then(response => response.json()));
  expect(manifest.background_color.toLowerCase()).toBe('#fff9f5');
  expect(manifest.theme_color.toLowerCase()).toBe('#fff9f5');
  expect(manifest.description).toContain('کسب‌وکارهای نوبتی');
  await page.goto('/offline.html');
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
  await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute('content', new RegExp('^' + color + '$', 'i'));
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--canvas').trim().toLowerCase())).toBe(color);
});

test('system appearance follows the device and an explicit choice survives routes and reload', async ({ page }) => {
  await fixture(page); await page.emulateMedia({ colorScheme:'dark' });
  await page.goto('/account/'); await settled(page);
  const root=page.locator('html');
  await expect(root).toHaveAttribute('data-appearance','system');
  await expect(root).toHaveAttribute('data-theme','dark');
  await expect(page.getByRole('radio',{name:'همراه دستگاه',exact:true})).toBeChecked();
  await page.getByRole('radio',{name:'روشن',exact:true}).check();
  await expect(root).toHaveAttribute('data-theme','light');
  await page.emulateMedia({colorScheme:'light'}); await page.emulateMedia({colorScheme:'dark'});
  await expect(root).toHaveAttribute('data-theme','light');
  await page.reload(); await settled(page);
  await expect(page.getByRole('radio',{name:'روشن',exact:true})).toBeChecked();
  await page.getByRole('radio',{name:'همراه دستگاه',exact:true}).check();
  await expect(root).toHaveAttribute('data-theme','dark');
  await page.emulateMedia({colorScheme:'light'});
  await expect(root).toHaveAttribute('data-theme','light');
  await page.goto('/provider/account/'); await settled(page);
  await expect(page.getByRole('radio',{name:'همراه دستگاه',exact:true})).toBeChecked();
});

test('rapid switches are immediate, interruptible and preserve search state without identity reads', async ({ page }) => {
  await fixture(page); await page.emulateMedia({colorScheme:'light'}); await page.goto('/discover/'); await settled(page);
  await page.getByLabel('شهر و محله').fill('یوسف‌آباد');
  const reads:string[]=[];
  page.on('request',request=>{if(new URL(request.url()).pathname.endsWith('/profile'))reads.push(request.url())});
  const result=await page.evaluate(()=>{
    const button=document.querySelector<HTMLButtonElement>('.theme-toggle')!;
    for(let index=0;index<12;index++)button.click();
    const even=document.documentElement.dataset.theme;
    button.click();
    return {even,odd:document.documentElement.dataset.theme,persisted:localStorage.getItem('vaghty-appearance')};
  });
  expect(result).toEqual({even:'light',odd:'dark',persisted:'dark'});
  await expect(page.locator('html')).not.toHaveAttribute('data-theme-transition','');
  await expect(page.getByLabel('شهر و محله')).toHaveValue('یوسف‌آباد');
  expect(reads).toEqual([]);
  await page.goto('/business/@arad'); await settled(page);
  await expect(page.locator('html')).toHaveAttribute('data-theme','dark');
});

test('appearance is synchronized between tabs on the same client', async ({ page, context }) => {
  await fixture(page); await page.emulateMedia({colorScheme:'light'}); await page.goto('/account/'); await settled(page);
  const other=await context.newPage(); await fixture(other); await other.emulateMedia({colorScheme:'light'});
  await other.goto('/discover/'); await settled(other);
  await other.getByRole('button',{name:'استفاده از ظاهر تیره'}).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme','dark');
  await expect(page.getByRole('radio',{name:'تیره',exact:true})).toBeChecked();
  await other.evaluate(()=>localStorage.removeItem('vaghty-appearance'));
  await expect(page.locator('html')).toHaveAttribute('data-appearance','system');
  await expect(page.locator('html')).toHaveAttribute('data-theme','light');
  await other.close();
});

test('storage denial keeps a usable in-memory choice and reduced motion skips the transition', async ({ page }) => {
  await page.addInitScript(()=>{
    const read=Storage.prototype.getItem,write=Storage.prototype.setItem;
    Storage.prototype.getItem=function(key){if(key==='vaghty-appearance')return null;return read.call(this,key)};
    Storage.prototype.setItem=function(key,value){if(key==='vaghty-appearance')throw new DOMException('Storage unavailable','QuotaExceededError');return write.call(this,key,value)};
  });
  await fixture(page); await page.emulateMedia({colorScheme:'light',reducedMotion:'reduce'});
  await page.goto('/discover/'); await settled(page);
  await page.getByRole('button',{name:'استفاده از ظاهر تیره'}).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme','dark');
  await expect(page.locator('html')).not.toHaveAttribute('data-theme-transition','');
  await page.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));
  await expect(page.locator('html')).toHaveAttribute('data-theme','dark');
  await expect(page.getByRole('button',{name:'استفاده از ظاهر روشن'})).toBeVisible();
});

test('an external theme change retains a dirty modal, focus and pending workflow state', async ({ page }) => {
  await fixture(page); await page.setViewportSize({width:390,height:844});
  await page.goto('/provider/clients/'); await settled(page);
  await page.getByRole('button',{name:'افزودن مشتری',exact:true}).click();
  const input=page.getByLabel('نام مشتری',{exact:true}); await input.fill('پیش‌نویس محفوظ');
  const writes:string[]=[];page.on('request',request=>{if(request.method()!=='GET')writes.push(request.url())});
  await page.evaluate(()=>{localStorage.setItem('vaghty-appearance','dark');dispatchEvent(new StorageEvent('storage',{key:'vaghty-appearance',newValue:'dark'}))});
  await expect(page.locator('html')).toHaveAttribute('data-theme','dark');
  await expect(page.getByRole('dialog')).toBeVisible();
  await expect(input).toHaveValue('پیش‌نویس محفوظ'); await expect(input).toBeFocused();
  expect(writes).toEqual([]);
});
