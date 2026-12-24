import { test, expect } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { resolve, extname } from 'node:path';

test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const suffix = path.endsWith('/') ? (route.request().headers().rsc ? 'index.txt' : 'index.html') : '';
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + suffix);
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/x-component', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.woff2': 'font/woff2' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
});

test('anonymous entry never paints protected navigation while identity is pending', async ({ page }, info) => {
  let release!: () => void;
  const pending = new Promise<void>(r => { release = r; });
  await page.route('**/v1/**', async route => { await pending; await route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد شوید' } }); });
  await page.goto('/');
  await expect(page.locator('.provider-sidebar')).toHaveCount(0);
  await expect(page.locator('.hero h1')).toBeVisible();
  await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
  await page.screenshot({ path: info.outputPath('public-home-pending.png') });
  release();
  await expect(page.locator('.hero')).toBeVisible();
  await expect(page.locator('.provider-shell')).toHaveCount(0);
});

async function chooseManagement(page: import('@playwright/test').Page, label: string) {
  await page.getByRole('button', { name: 'تنظیمات و مدیریت' }).click();
  await page.getByRole('navigation', { name: 'مدیریت کسب‌وکار' }).getByRole('link', { name: label, exact: true }).click();
}

test('single-click navigation reuses session and workspace across provider routes', async ({ page }) => {
  const calls: string[] = [];
  await page.route('**/v1/**', route => {
    const path = new URL(route.request().url()).pathname;
    calls.push(path);
    if (path.endsWith('/profile')) return route.fulfill({ json: { id: 'p1', realm: 'provider', name: 'آراد', phone: '+989120000000', memberships: [], version: 1, csrf_token: 'fixture-csrf' } });
    if (path.endsWith('/workspace')) return route.fulfill({ json: { id: 'w1', version: 1, published: false, document: { name: 'آراد', owner_name: 'آراد', neighborhood: 'تهران', address: 'تهران', services: [], week: [], exceptions: [] } } });
    if (path.endsWith('/calendar/range')) return route.fulfill({ json: { days: [{date: new URL(route.request().url()).searchParams.get('from'), spans:[{start:'00:00',end:'24:00',state:'closed'}]}] } });
    return route.fulfill({ json: { items: [], next_cursor: '' } });
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/provider/services/');
  await expect(page.getByRole('heading', { name: 'خدمات و قیمت‌ها', exact: true })).toBeVisible();
  await page.evaluate(() => { (window as Window & { navigationSentinel?: boolean }).navigationSentinel = true; });
  await page.getByRole('link', { name: 'صفحهٔ من', exact: true }).click();
  await chooseManagement(page, 'ساعت کاری');
  await expect(page.locator('.weekly-editor')).toBeVisible();
  await page.getByRole('link', { name: 'صفحهٔ من', exact: true }).click();
  await chooseManagement(page, 'خدمات');
  await expect(page.getByRole('heading', { name: 'خدمات و قیمت‌ها', exact: true })).toBeVisible();
  expect(await page.evaluate(() => (window as Window & { navigationSentinel?: boolean }).navigationSentinel)).toBe(true);
  expect(calls.filter(p => p === '/v1/provider/profile')).toHaveLength(1);
  expect(calls.filter(p => p === '/v1/provider/workspace')).toHaveLength(1);
});

async function providerFixture(page: import('@playwright/test').Page) {
  const calls: string[] = [];
  let workspaceWrites = 0;
  let signedIn = true;
  let version = 1;
  let name = 'آرایشگاه آراد';
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname;
    calls.push(path);
    if (!signedIn) return route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد شوید' } });
    if (path.endsWith('/profile')) return route.fulfill({ json: { id: 'p1', realm: 'provider', name: 'آراد', phone: '+989120000000', memberships: [], version: 1, csrf_token: 'fixture-csrf' } });
    if (path.endsWith('/workspace')) {
      if (route.request().method() === 'POST') { name = route.request().postDataJSON().document.name; version++; workspaceWrites++; }
      return route.fulfill({ json: { id: 'w1', version, published: false, document: { name, owner_name: 'آراد', neighborhood: 'تهران', address: 'تهران', services: [], week: [], exceptions: [] } } });
    }
    if (path.endsWith('/calendar/range')) return route.fulfill({ json: { days: [{date: new URL(route.request().url()).searchParams.get('from'), spans:[{start:'00:00',end:'24:00',state:'closed'}]}] } });
    if (path.endsWith('/content')) return route.fulfill({ json: { items: [], avatar_media_id: '', version: 1 } });
    return route.fulfill({ json: { items: [], next_cursor: '' } });
  });
  return { calls, get workspaceWrites() { return workspaceWrites; }, expire: () => { signedIn = false; } };
}

test('calendar renders without requesting unused statistics', async ({ page }) => {
  const fixture = await providerFixture(page);
  await page.route('**/v1/provider/stats?*', route => route.abort());
  await page.goto('/provider/calendar/');
  await expect(page.locator('.schedule-scroll')).toBeVisible();
  expect(fixture.calls).not.toContain('/v1/provider/stats');
});

test('tab privacy preserves an unsaved draft and revalidates before revealing it', async ({ page }) => {
  const fixture = await providerFixture(page);
  await page.goto('/provider/setup/');
  await page.getByRole('button', { name: 'آرایشگاه تو', exact: false }).click();
  const name = page.getByLabel('نام آرایشگاه (ضروری)', { exact: true });
  await name.fill('پیش‌نویس من');
  await page.evaluate(() => { Object.defineProperty(document, 'hidden', { configurable: true, value: true }); document.dispatchEvent(new Event('visibilitychange')); });
  await expect(name).not.toBeVisible();
  let release!: () => void;
  const pending = new Promise<void>(r => { release = r; });
  await page.route('**/v1/provider/profile', async route => { await pending; await route.fallback(); });
  const revalidation = page.waitForRequest('**/v1/provider/profile');
  await page.evaluate(() => { Object.defineProperty(document, 'hidden', { configurable: true, value: false }); document.dispatchEvent(new Event('visibilitychange')); });
  await revalidation;
  await expect(name).not.toBeVisible();
  release();
  await expect(name).toBeVisible();
  await expect(name).toHaveValue('پیش‌نویس من');
  expect(fixture.workspaceWrites).toBe(0);
});

test('saved workspace is shared across navigation without replaying stale cached data', async ({ page }) => {
  await providerFixture(page);
  await page.goto('/provider/setup/');
  await page.getByRole('button', { name: 'آرایشگاه تو', exact: false }).click();
  await page.getByLabel('نام آرایشگاه (ضروری)', { exact: true }).fill('نام تازه');
  await page.getByRole('button', { name: 'ادامه', exact: true }).click();
  await expect(page.locator('.autosave-toast')).toBeVisible();
  await page.getByRole('link', { name: 'صفحهٔ من', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'نام تازه', exact: true })).toBeVisible();
});

test('customer session broadcasts do not reset the provider; provider expiry clears it', async ({ page }) => {
  const fixture = await providerFixture(page);
  await page.goto('/provider/services/');
  await expect(page.locator('.workspace-editor')).toBeVisible();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'customer' } })));
  await page.getByRole('link', { name: 'صفحهٔ من', exact: true }).click();
  await chooseManagement(page, 'ساعت کاری');
  await expect(page.locator('.weekly-editor')).toBeVisible();
  expect(fixture.calls.filter(path => path === '/v1/provider/profile')).toHaveLength(1);
  fixture.expire();
  await page.evaluate(() => { const channel = new BroadcastChannel('barbers-session'); channel.postMessage({ realm: 'provider' }); channel.close(); });
  await expect(page).toHaveURL(/\/login\//);
  await expect(page.locator('.provider-shell')).toHaveCount(0);
});

test('account name saves on submit and a rejected edit stays focused',async({page})=>{
  await providerFixture(page);
  const attempts:string[]=[];
  let name='آراد',version=1;
  await page.route('**/v1/provider/profile',route=>{
    if(route.request().method()==='PATCH'){
      const next=route.request().postDataJSON().name;
      attempts.push(next);
      if(next==='نام نامعتبر')return route.fulfill({status:422,json:{code:'profile.invalid',message:'نام معتبر وارد کن.',request_id:'profile-test'}});
      name=next;version++;
    }
    return route.fulfill({json:{id:'p1',realm:'provider',name,phone:'+989120000000',memberships:[],version,csrf_token:'csrf'}});
  });
  await page.goto('/provider/account/');
  const input=page.getByLabel('نام و نام خانوادگی',{exact:true});
  await input.fill('نام تازه');await input.blur();
  expect(attempts).toEqual([]);
  await page.getByRole('button',{name:'ذخیره نام',exact:true}).click();
  await expect(page.getByRole('status')).toContainText('نام ذخیره شد');
  expect(name).toBe('نام تازه');
  await input.fill('نام نامعتبر');await input.blur();
  expect(attempts).toEqual(['نام تازه']);
  await page.getByRole('button',{name:'ذخیره نام',exact:true}).click();
  await expect(page.locator('.request-state[role=alert]')).toContainText('نام معتبر وارد کن');
  expect(attempts).toEqual(['نام تازه','نام نامعتبر']);
  await expect(input).toHaveValue('نام نامعتبر');await expect(input).toBeFocused();
});

test('failed logout verifies the same account and exposes a retry',async({page})=>{
 await providerFixture(page);await page.route('**/v1/provider/auth/logout',route=>route.abort('failed'));
 await page.goto('/provider/account/');const input=page.getByLabel('نام و نام خانوادگی',{exact:true});await expect(input).toBeVisible();
 await page.getByRole('button',{name:'خروج از حساب',exact:true}).click();
 await expect(input).toBeVisible();await expect(input).toHaveValue('آراد');
 await expect(page.getByRole('button',{name:'خروج از حساب',exact:true})).toBeEnabled();
 await expect(page.locator('.auth-panel').getByRole('alert')).toBeVisible();
});
test('a committed name edit with a lost response reconciles the owned profile',async({page})=>{
 await providerFixture(page);let name='آراد',version=1,patches=0;
 await page.route('**/v1/provider/profile',route=>{if(route.request().method()==='PATCH'){patches++;name=route.request().postDataJSON().name;version++;return route.abort('failed')}return route.fulfill({json:{id:'p1',realm:'provider',name,phone:'+989120000000',memberships:[],version,csrf_token:'csrf'}})});
 await page.goto('/provider/account/');const input=page.getByLabel('نام و نام خانوادگی',{exact:true});await input.fill('نام بازیابی‌شده');await input.blur();await page.getByRole('button',{name:'ذخیره نام',exact:true}).click();
 await expect(page.getByRole('status').filter({hasText:'نام ذخیره شد'})).toBeVisible();await expect(input).toHaveValue('نام بازیابی‌شده');expect(patches).toBe(1);
});

test('successful provider logout clears provider drafts only',async({page})=>{
 await providerFixture(page);
 await page.route('**/v1/provider/auth/logout',route=>route.fulfill({status:204}));
 await page.goto('/provider/account/');
 const logout=page.getByRole('button',{name:'خروج از حساب',exact:true});
 await expect(logout).toBeVisible();
 await page.evaluate(()=>{
  for(const key of ['enroll:p1:1','setup:p1:b:1','setup:p1:b:1:new','studio:b:2','username:p1:b:3','provider:name:p1:2','customer:name:c:1'])sessionStorage.setItem('draft:'+key,'{}');
  sessionStorage.setItem('unrelated','keep');
 });
 await logout.click();
 await expect.poll(()=>page.evaluate(()=>Object.keys(sessionStorage).filter(key=>key.startsWith('draft:')).sort())).toEqual(['draft:customer:name:c:1']);
 expect(await page.evaluate(()=>sessionStorage.getItem('unrelated'))).toBe('keep');
});

test('account version conflict needs explicit review before a second PATCH',async({page})=>{
 await providerFixture(page);
 const profile={id:'p1',realm:'provider',name:'آراد',phone:'+989120000000',memberships:[],version:1,csrf_token:'csrf'};
 const versions:string[]=[];
 await page.route('**/v1/provider/profile',route=>{
  const request=route.request();
  if(request.method()==='PATCH'){
   versions.push(request.headers()['if-match']);
   profile.version++;
   if(versions.length===1){
    profile.name='نام تازه در حساب';
    return route.fulfill({status:412,json:{code:'profile.conflict'}});
   }
   profile.name=request.postDataJSON().name;
  }
  return route.fulfill({json:profile});
 });
 await page.goto('/provider/account/');
 const name=page.getByLabel('نام و نام خانوادگی',{exact:true});
 await name.fill('نام پیشنهادی');
 await name.press('Tab');
 await name.press('Shift+Tab');
 expect(versions).toEqual([]);
 const submit=page.getByRole('button',{name:'ذخیره نام',exact:true});
 await submit.click();
 const review=page.getByRole('button',{name:'ادامه با نام پیشنهادی'});
 await expect(review).toBeVisible();
 await expect(name).toHaveValue('نام پیشنهادی');
 await expect(submit).toBeDisabled();
 await review.click();
 expect(versions).toEqual(['"1"']);
 await submit.click();
 await expect(page.getByRole('status')).toContainText('نام ذخیره شد');
 expect(versions).toEqual(['"1"','"2"']);
 expect(await page.evaluate(()=>Object.keys(sessionStorage).filter(k=>k.startsWith('draft:provider:name:')))).toEqual([]);
});
