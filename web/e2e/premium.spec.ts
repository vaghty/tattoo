import { test, expect } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { premiumFixture as fixture, settled, workspace } from './helpers/premium-fixture';

// Deliberately synthetic API data. No server, vendor, private data or live booking.
test.use({ serviceWorkers: 'block' });
for (const width of [320, 360, 390, 430, 768, 1280]) for (const colorScheme of ['light', 'dark'] as const) {
  test(`premium surfaces ${width}px ${colorScheme}`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 844 });
    await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
    await fixture(page);
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    for (const [name, path] of [['profile', '/business/@arad'], ['discover', '/discover/'], ['services', '/booking/?business=arad'], ['today', '/'], ['calendar', '/provider/calendar/'], ['clients', '/provider/clients/']] as const) {
      await page.goto(path);
      await settled(page);
      await expect(page.locator('html')).toHaveAttribute('data-theme', colorScheme);
      await page.screenshot({ path: info.outputPath(`${name}-${width}-${colorScheme}.png`), fullPage: true, animations: 'disabled' });
      if (name === 'services') {
        await page.getByRole('checkbox').first().check();
        await expect(page.locator('.booking-service.selected')).toHaveCount(1);
        await page.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
        await expect(page.getByRole('button', { name: /10:00/ })).toBeVisible();
        await settled(page);
        await page.screenshot({ path: info.outputPath(`slots-${width}-${colorScheme}.png`), fullPage: true, animations: 'disabled' });
      }
    }
    expect(errors).toEqual([]);
  });
}
for (const colorScheme of ['light', 'dark'] as const) test(`secondary surfaces ${colorScheme}`, async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
  await fixture(page);
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  for (const path of ['/provider/services/', '/provider/hours/', '/provider/profile/', '/provider/setup/', '/provider/account/', '/provider/reports/', '/provider/money/', '/provider/campaigns/', '/provider/offers/', '/account/', '/offers/', '/wallet/', '/payment/', '/unsubscribe/', '/landing/', '/pricing/', '/help/', '/terms/', '/privacy/']) {
    await page.goto(path); await settled(page);
    await page.screenshot({ path: info.outputPath(path.replaceAll('/', '-') + colorScheme + '.png'), fullPage: true, animations: 'disabled' });
  }
  expect(errors).toEqual([]);
});
test('theme persists, search survives history and the media viewer restores focus', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 }); await fixture(page);
  await page.goto('/discover/'); await settled(page);
  await page.getByRole('button', { name: 'استفاده از ظاهر تیره' }).click();
  await page.getByLabel('شهر و محله').fill('یوسف‌آباد');
  await page.getByRole('button', { name: 'جست‌وجو', exact: true }).click();
  await expect(page).toHaveURL(/neighborhood=/);
  await page.locator('.discovery-list a').first().click();
  await expect(page.getByRole('heading', { name: 'آرایشگاه آراد', exact: true })).toBeVisible();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
  const post = page.locator('.business-gallery>button').first();
  await post.click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await page.keyboard.press('ArrowLeft');
  await expect(page.locator('.business-viewer-caption')).toContainText('جزئیات اصلاح');
  await page.keyboard.press('Escape');
  await expect(post).toBeFocused();
  await post.click();
  await page.goBack();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await expect(page).toHaveURL(/\/business\/@arad$/);
  await page.goBack();
  await expect(page.getByLabel('شهر و محله')).toHaveValue('یوسف‌آباد');
});

test('provider tabs restore their own scroll and offline chrome fits the viewport', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 640 }); await fixture(page);
  await page.goto('/provider/services/'); await settled(page);
  const nav = page.getByRole('navigation', { name: 'ناوبری اصلی کسب‌وکار' });
  await expect(nav.getByRole('link', { name: 'خدمات', exact: true })).toHaveAttribute('aria-current', 'page');
  await expect(nav.getByRole('link', { name: 'مشتری‌ها', exact: true })).toHaveCount(0);
  const area = page.locator('.provider-content');
  await area.evaluate(el => { const space=document.createElement('div');space.style.height='1600px';el.append(space);el.scrollTop=500; });
  await expect.poll(() => area.evaluate(el => el.scrollTop)).toBe(500);
  await page.getByRole('button', { name: 'تنظیمات و مدیریت' }).click();
  await page.getByRole('navigation', { name: 'مدیریت کسب‌وکار' }).getByRole('link', { name: 'مشتری‌ها', exact: true }).click();
  await expect(page).toHaveURL(/\/provider\/clients\/$/);
  await settled(page);
  await page.goBack();
  await expect(page).toHaveURL(/\/provider\/services\/$/);
  await settled(page);
  // More rows arriving later must not erase the saved position.
  await page.locator('.provider-content').evaluate(el => { const space=document.createElement('div');space.style.height='1600px';el.append(space); });
  await expect(page.locator(".service-catalogue")).toBeVisible();
  await expect.poll(() => page.locator('.provider-content').evaluate(el => el.scrollTop)).toBe(500);
  await offline(page);
  await expect(page.locator('.connection-banner')).toBeVisible();
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollHeight <= innerHeight+1)).toBe(true);
});

test('search failure labels previous results and retries the requested neighborhood', async ({ page }) => {
  await fixture(page); await page.goto('/discover/'); await settled(page);
  const queries: string[] = [];
  await page.route('**/v1/public/businesses?*', route => {
    queries.push(new URL(route.request().url()).searchParams.get('neighborhood') || '');
    return queries.length === 1 ? route.fulfill({ status:503,json:{code:'fixture.offline',message:'جست‌وجو دریافت نشد'} }) : route.fulfill({ json:[workspace] });
  });
  await page.getByLabel('شهر و محله').fill('محلهٔ تازه');
  await page.getByRole('button', { name: 'جست‌وجو', exact:true }).click();
  await expect(page.locator('.discover-refresh-note')).toBeVisible();
  await expect(page.locator('.discover-refresh-note bdi')).toHaveText('همهٔ محله‌ها');
  await page.locator('.request-state').getByRole('button', { name:'تلاش دوباره' }).click();
  await expect(page.locator('.discover-refresh-note')).toHaveCount(0);
  expect(queries).toEqual(['محلهٔ تازه','محلهٔ تازه']);
});
test('small-height sheets retain a keyboard focus trap and guarded drag dismissal', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 540 }); await fixture(page);
  await page.goto('/provider/clients/'); await settled(page);
  await page.getByRole('button', { name: /مشتری تازه|مشتری جدید|افزودن مشتری/ }).first().click();
  const dialog = page.getByRole('dialog'); await expect(dialog).toBeVisible();
  await dialog.getByRole('button', { name: 'بستن پنجره', exact: true }).focus();
  await page.keyboard.press('Shift+Tab');
  expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
  const handle = dialog.locator('.sheet-handle'), box = await handle.boundingBox();
  await page.mouse.move(box!.x + box!.width / 2, box!.y + box!.height / 2);
  await page.mouse.down(); await page.mouse.move(box!.x + box!.width / 2, box!.y + 140, { steps: 8 }); await page.mouse.up();
  await expect(dialog).toHaveCount(0);
  await page.getByRole('button', { name: 'افزودن مشتری', exact: true }).click();
  await page.getByLabel('نام مشتری', { exact: true }).fill('پیش‌نویس محفوظ');
  page.once('dialog', prompt => prompt.dismiss());
  const dirtyHandle = await dialog.locator('.sheet-handle').boundingBox();
  await page.mouse.move(dirtyHandle!.x + dirtyHandle!.width / 2, dirtyHandle!.y + 15);
  await page.mouse.down(); await page.mouse.move(dirtyHandle!.x + dirtyHandle!.width / 2, dirtyHandle!.y + 140, { steps: 8 }); await page.mouse.up();
  await expect(dialog).toBeVisible();
  await expect(page.getByLabel('نام مشتری', { exact: true })).toHaveValue('پیش‌نویس محفوظ');
  page.once('dialog', prompt => prompt.accept());
  await dialog.getByRole('button', { name: 'بستن', exact: true }).click();
  await expect(dialog).toHaveCount(0);
});
test('offline banner is explicit and appearance has accessible contrast', async ({ page }) => {
  await fixture(page); await page.goto('/discover/'); await settled(page);
  await offline(page);
  await expect(page.locator('.connection-banner')).toContainText('برای ذخیره به اینترنت نیاز داری');
  for (const theme of ['light', 'dark']) {
    await page.evaluate(theme => { document.documentElement.dataset.theme = theme; }, theme);
    const palette = await page.evaluate(() => {
      const style = getComputedStyle(document.documentElement);
      return ['--background', '--foreground', '--card', '--muted-foreground', '--primary', '--primary-foreground'].map(key => style.getPropertyValue(key).trim());
    });
    const luminance = (hex: string) => {
      const normalized = hex.length === 4 ? '#' + [...hex.slice(1)].map(char => char + char).join('') : hex;
      const rgb = normalized.slice(1).match(/.{1,2}/g)!.map(part => parseInt(part, 16) / 255).map(value => value <= .04045 ? value / 12.92 : ((value + .055) / 1.055) ** 2.4);
      return rgb[0] * .2126 + rgb[1] * .7152 + rgb[2] * .0722;
    };
    const ratio = (a: string, b: string) => (Math.max(luminance(a), luminance(b)) + .05) / (Math.min(luminance(a), luminance(b)) + .05);
    expect(ratio(palette[0], palette[1])).toBeGreaterThanOrEqual(4.5);
    expect(ratio(palette[2], palette[3])).toBeGreaterThanOrEqual(4.5);
    expect(ratio(palette[4], palette[5])).toBeGreaterThanOrEqual(4.5);
  }
});

async function offline(page: import('@playwright/test').Page) {
  await page.route('**/logo.svg', route => route.request().method() === 'HEAD' ? route.abort() : route.fallback());
  await page.evaluate(() => {
    Object.defineProperty(navigator, 'onLine', { configurable: true, value: false });
    window.dispatchEvent(new Event('offline'));
  });
}

for (const colorScheme of ['light', 'dark'] as const) test(`offline document ${colorScheme} is branded and honest`, async ({ page }, info) => {
  await fixture(page); await page.emulateMedia({ colorScheme }); await page.setViewportSize({ width: 320, height: 640 });
  await page.goto('/offline.html');
  await expect(page.locator('html')).toHaveAttribute('data-theme', colorScheme);
  await expect(page.locator('main')).toContainText('وضعیت همان پرداخت را بررسی کن');
  await expect(page.locator('main .brand svg')).toBeVisible();
  await page.evaluate(() => dispatchEvent(new Event('online')));
  await expect(page.getByRole('status')).toContainText('برای دریافت وضعیت تازه');
  await settled(page);
  await page.screenshot({ path: info.outputPath('offline-' + colorScheme + '.png'), fullPage: true });
});

for (const colorScheme of ['light', 'dark'] as const) test(`entry and recovery surfaces ${colorScheme}`, async ({ page }, info) => {
  await fixture(page); await page.emulateMedia({ colorScheme, reducedMotion:'reduce' }); await page.setViewportSize({ width:320,height:640 });
  await page.route('**/v1/provider/profile', route => route.fulfill({ status:401,json:{code:'auth.session_expired',message:'وارد شوید'} }));
  await page.route('**/v1/provider/auth/otp/request', route => route.fulfill({ json:{challenge_id:'fixture-challenge',test_mode:true,resend_at:new Date(Date.now()+60000).toISOString(),expires_at:new Date(Date.now()+120000).toISOString()} }));
  await page.goto('/login/'); await expect(page.getByLabel('شمارهٔ موبایل')).toBeVisible(); await settled(page);
  await page.screenshot({ path:info.outputPath('login-'+colorScheme+'.png'),fullPage:true });
  await page.getByLabel('شمارهٔ موبایل').fill('09120000000');
  await page.getByRole('button',{name:'دریافت کد ورود'}).click();
  await expect(page.getByLabel('کد شش‌رقمی')).toBeFocused();
  await page.screenshot({ path:info.outputPath('otp-'+colorScheme+'.png'),fullPage:true });
  await page.route('**/missing-page/', async route => route.fulfill({status:404,body:await readFile(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '404.html')),contentType:'text/html'}));
  await page.goto('/missing-page/'); await settled(page);
  await page.screenshot({path:info.outputPath('404-'+colorScheme+'.png'),fullPage:true});
  await page.route('**/v1/public/businesses/arad', route => route.fulfill({status:503,json:{code:'fixture.unavailable',message:'صفحه موقتاً در دسترس نیست'}}));
  await page.goto('/business/@arad'); await expect(page.locator('.request-state')).toBeVisible(); await settled(page);
  await expect(page.getByRole('link',{name:'دیدن کسب‌وکارها',exact:true})).toBeVisible();
  await page.screenshot({path:info.outputPath('profile-error-'+colorScheme+'.png'),fullPage:true});
});

test('discovery retries the failed page with its submitted query and deduplicates overlaps', async ({page}) => {
  await fixture(page);
  const first = Array.from({length:20}, (_, i) => ({...workspace, id:'row'+i}));
  const attempts:string[][] = [];
  await page.route('**/v1/public/businesses?*', route => {
    const params = new URL(route.request().url()).searchParams;
    const cursor = params.get('cursor') || '';
    if (!cursor) return route.fulfill({json:first});
    attempts.push([params.get('neighborhood') || '', cursor]);
    return attempts.length === 1
      ? route.fulfill({status:503, json:{code:'fixture.offline', message:'ادامه دریافت نشد'}})
      : route.fulfill({json:[first[19], {...workspace, id:'row20'}]});
  });
  await page.goto('/discover/?neighborhood=ونک');
  await expect(page.locator('.discover-card')).toHaveCount(20);
  await page.getByLabel('شهر و محله').fill('تجریش');
  await page.getByRole('button',{name:'نمایش بیشتر', exact:true}).click();
  await expect(page.locator('.discover-refresh-note')).toContainText('ادامه');
  await page.locator('.request-state').getByRole('button',{name:'تلاش دوباره'}).click();
  await expect(page.locator('.discover-card')).toHaveCount(21);
  expect(attempts).toEqual([['ونک','row19'],['ونک','row19']]);
  await expect(page.getByLabel('شهر و محله')).toHaveValue('تجریش');
});

test('Back restores the second discovery page and scroll with fresh cursors for the original filter', async ({page})=>{
  await page.setViewportSize({width:390,height:780});
  await fixture(page);
  let generation=0;
  const reads:string[]=[];
  await page.route('**/v1/public/businesses?*',route=>{
    const params=new URL(route.request().url()).searchParams;
    if(params.get('neighborhood')!=='ونک')return route.fulfill({json:[]});
    const cursor=params.get('cursor')||'';
    if(!cursor)generation++;
    reads.push(cursor);
    return route.fulfill({json:Array.from({length:cursor?10:20},(_,i)=>({
      ...workspace,id:generation+'-'+(i+(cursor?20:0))
    }))});
  });
  await page.goto('/discover/?neighborhood=ونک');
  await page.getByRole('button',{name:'نمایش بیشتر'}).click();
  const cards=page.locator('.discover-card');
  await expect(cards).toHaveCount(30);
  await page.evaluate(()=>document.fonts.ready);
  await cards.nth(25).evaluate(node=>node.scrollIntoView({block:'center',behavior:'instant'}));
  const y=await page.evaluate(()=>scrollY);
  await cards.nth(25).click();
  await expect(page).toHaveURL(/business\/@arad/);
  await page.goBack();
  await expect(cards).toHaveCount(30);
  await expect(cards.nth(25)).toBeInViewport();
  // Font substitution on a fresh document may shift the row by a few CSS pixels.
  await expect.poll(async()=>Math.abs(await page.evaluate(()=>scrollY)-y)).toBeLessThanOrEqual(4);
  expect(reads).toEqual(['','1-19','','2-19']);
  await expect(page.getByRole('searchbox')).toHaveValue('ونک');
});

test('failed filter during paging ignores late rows and Back restores the original query', async ({page}) => {
  await fixture(page);
  const rows = Array.from({length:20}, (_,i) => ({...workspace,id:'row'+i}));
  let release!: () => void;
  const delayed = new Promise<void>(resolve => { release = resolve; });
  let attempts = 0;
  await page.route('**/v1/public/businesses?*', async route => {
    const params = new URL(route.request().url()).searchParams;
    if (params.get('cursor')) {
      await delayed;
      return route.fulfill({json:[{...workspace,id:'late'}]});
    }
    if (params.get('neighborhood') === 'ونک') return route.fulfill({json:rows});
    if (++attempts === 1) return route.fulfill({status:503,json:{code:'fixture.offline'}});
    return route.fulfill({json:[workspace]});
  });
  await page.goto('/discover/?neighborhood=ونک');
  const cards = page.locator('.discover-card');
  const input = page.getByRole('searchbox');
  const pending = page.waitForRequest(r => r.url().includes('cursor=row19'));
  await page.getByRole('button',{name:'نمایش بیشتر'}).click();
  await pending;
  try {
    await input.fill('تجریش');
    await input.press('Enter');
    await expect(page.locator('.discover-refresh-note bdi')).toHaveText('ونک');
    await expect(input).toBeFocused();
    await expect(cards).toHaveCount(20);
    await page.locator('.request-state').getByRole('button',{name:'تلاش دوباره'}).click();
    await expect(page.locator('#discover-results-title')).toBeFocused();
    await expect(cards).toHaveCount(1);
  } finally { release(); }
  await page.goBack();
  await expect(input).toHaveValue('ونک');
  await expect(cards).toHaveCount(20);
  await expect(page.locator('.discover-refresh-note')).toHaveCount(0);
  expect(attempts).toBe(2);
});

test('scroll input during a delayed Back read cancels automatic paging', async ({page})=>{
  await fixture(page);
  let reads=0;
  let release!:()=>void;
  const wait=new Promise<void>(resolve=>{release=resolve});
  await page.route('**/v1/public/businesses?*',async route=>{
    const params=new URL(route.request().url()).searchParams;
    if(params.get('neighborhood')!=='ونک')return route.fulfill({json:[]});
    if(++reads===3)await wait;
    const second=!!params.get('cursor');
    return route.fulfill({json:Array.from({length:second?5:20},(_,i)=>({...workspace,id:String(i+(second?20:0))}))});
  });
  await page.goto('/discover/?neighborhood=ونک');
  await page.getByRole('button',{name:'نمایش بیشتر'}).click();
  const cards=page.locator('.discover-card');
  await expect(cards).toHaveCount(25);
  const input=page.getByRole('searchbox');
  await input.fill('تجریش');
  await input.press('Enter');
  await expect(page.locator('.discover-empty')).toBeVisible();
  await page.goBack();
  await expect.poll(()=>reads).toBe(3);
  await page.evaluate(()=>window.dispatchEvent(new WheelEvent('wheel',{deltaY:100})));
  release();
  await expect(cards).toHaveCount(20);
  await expect(page.getByRole('button',{name:'نمایش بیشتر'})).toBeEnabled();
  await page.getByRole('button',{name:'نمایش بیشتر'}).click();
  await expect(cards).toHaveCount(25);
  expect(reads).toBe(4);
});

test('Back after an offline filter failure restores the original result ownership',async({page})=>{
  await fixture(page);
  const seen:string[]=[];
  await page.route('**/v1/public/businesses?*',route=>{
    const term=new URL(route.request().url()).searchParams.get('neighborhood')||'';
    seen.push(term);
    if(term==='تجریش')return route.abort('internetdisconnected');
    return route.fulfill({json:[workspace]});
  });
  await page.goto('/discover/?neighborhood=ونک');
  await expect(page.locator('.discover-card')).toHaveCount(1);
  const input=page.getByRole('searchbox');
  await input.fill('تجریش');
  await input.press('Enter');
  await expect(page.locator('.discover-refresh-note bdi')).toHaveText('ونک');
  await expect(input).toBeFocused();
  await page.goBack();
  await expect(input).toHaveValue('ونک');
  await expect(page.locator('.discover-refresh-note')).toHaveCount(0);
  await expect(page.locator('.discover-card')).toHaveCount(1);
  expect(seen).toEqual(['ونک','تجریش','ونک']);
});
