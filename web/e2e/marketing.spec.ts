import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

async function exported(page: Page, tenantEnabled = false) {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const url = new URL(route.request().url());
    if (url.pathname.startsWith('/v1/')) return route.fallback();
    if (url.origin !== 'http://127.0.0.1:3000') return route.abort();
    const suffix = url.pathname.endsWith('/') ? (route.request().headers().rsc ? 'index.txt' : 'index.html') : '';
    const file = resolve('out', '.' + decodeURIComponent(url.pathname) + suffix);
    if (!file.startsWith(resolve('out') + '/')) return route.abort();
    try {
      let body = await readFile(file);
      if (tenantEnabled && extname(file) === '.html') body = Buffer.from(body.toString().replace('</head>', '<script type="application/json" id="vaghty-site">{"apex_origin":"https://vaghty.com","tenant_base_domain":"vaghty.com","request_origin":"https://vaghty.com","tenant":false}</script></head>'));
      await route.fulfill({ body, contentType: ({ '.html': 'text/html', '.txt': 'text/x-component', '.css': 'text/css', '.js': 'text/javascript', '.svg': 'image/svg+xml', '.woff2': 'font/woff2', '.png': 'image/png' } as Record<string, string>)[extname(file)] || 'application/octet-stream' });
    } catch { await route.fulfill({ status: 404, body: '' }); }
  });
}

async function anonymous(page: Page) {
  await page.route('**/v1/**', route => route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'برای ادامه وارد شو.', request_id: 'fixture' } }));
}

for (const width of [320, 390, 768, 1280]) test(`marketing routes stay readable at ${width}px`, async ({ page }, info) => {
  await exported(page); await anonymous(page);
  await page.setViewportSize({ width, height: 900 }); await page.emulateMedia({ reducedMotion: 'reduce' });
  for (const route of ['landing', 'pricing', 'help', 'privacy', 'terms']) {
    await page.goto('/' + route + '/');
    await expect(page.locator('main')).toHaveCount(1); await expect(page.locator('h1')).toHaveCount(1);
    await expect(page.locator('h1')).toBeVisible();
    if (route === 'privacy' || route === 'terms') await expect(page.locator('meta[name="robots"]')).toHaveAttribute('content', /noindex/);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await expect(page.getByRole('navigation', { name: 'دربارهٔ وقتی' }).getByRole('link', { name: 'حریم خصوصی' })).toHaveAttribute('href', '/privacy/');
    if (route === 'landing' || route === 'pricing') await page.screenshot({ path: info.outputPath(route + '-' + width + '.png'), fullPage: true, animations: 'disabled' });
  }
});

test.describe('static first impression', () => {
  test.use({ javaScriptEnabled: false });
  test('hero shows a useful labelled poster and a working start link without JavaScript', async ({ page }) => {
    await exported(page); await page.goto('/landing/');
    await expect(page.locator('.mkt-hero h1')).toContainText('اختیار کار دست تو');
    await expect(page.locator('.mkt-hero .mkt-poster')).toBeVisible();
    await expect(page.locator('.mkt-hero .mkt-poster')).toContainText('نمونهٔ ساختگی');
    await expect(page.locator('.mkt-hero .loading-skeleton')).toHaveCount(0);
    await expect(page.getByRole('link', { name: 'ساخت صفحهٔ رایگان' }).first()).toHaveAttribute('href', '/login/?next=%2Fprovider%2Fsetup%2F');
  });
});

test('anonymous interest preserves the plan through login without registering it', async ({ page }) => {
  await exported(page); await anonymous(page); const writes: string[] = [];
  page.on('request', request => { if (request.method() !== 'GET' && request.url().includes('/plan-interest')) writes.push(request.url()); });
  await page.goto('/pricing/?plan=pro');
  await expect(page.locator('#pro').getByRole('link', { name: 'ورود برای ثبت علاقه‌مندی' })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3Dpro');
  await expect(page.locator('#enterprise').getByRole('link', { name: 'ورود برای ثبت علاقه‌مندی' })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3Denterprise');
  expect(writes).toEqual([]);
  await expect(page.locator('main')).toContainText('اجازهٔ ارسال پیامک تبلیغاتی عمومی نیست');
  await expect(page.locator('main')).not.toContainText('username.vaghty.com');
});

test('subdomain promise is shown only when trusted site capability is present', async ({ page }) => {
  await exported(page, true); await anonymous(page); await page.goto('/pricing/');
  await expect(page.locator('main')).toContainText('username.vaghty.com');
});

async function interestFixture(page: Page, loseFirstResponse = false) {
  await page.context().addCookies([{ name: 'provider_csrf', value: 'fixture-csrf', domain: '127.0.0.1', path: '/' }]);
  let actor = 'provider-a', lost = false;
  const states: Record<string, Record<string, boolean>> = { 'provider-a': { pro: false, enterprise: false }, 'provider-b': { pro: false, enterprise: false } };
  const attempts: { plan: string; interested: boolean; key: string; csrf: string }[] = [];
  await page.route('**/v1/**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname;
    if (path === '/v1/provider/profile') return route.fulfill({ json: { id: actor, realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'fixture-csrf', memberships: [] } });
    if (path === '/v1/provider/plan-interest') return route.fulfill({ json: { items: ['pro', 'enterprise'].map(plan => ({ plan, interested: states[actor][plan], updated_at: states[actor][plan] ? '2026-10-18T00:00:00Z' : null })) } });
    if (request.method() === 'PUT' && path.startsWith('/v1/provider/plan-interest/')) {
      const plan = path.split('/').at(-1)!; const { interested } = request.postDataJSON();
      attempts.push({ plan, interested, key: request.headers()['idempotency-key'], csrf: request.headers()['x-csrf-token'] });
      states[actor][plan] = interested;
      if (loseFirstResponse && !lost) { lost = true; return route.abort(); }
      return route.fulfill({ json: { plan, interested, updated_at: '2026-10-18T00:00:00Z' } });
    }
    return route.fulfill({ status: 404, json: { code: 'not_found', message: 'یافت نشد', request_id: '' } });
  });
  return { attempts, switchActor: () => { actor = 'provider-b'; } };
}

test('interest requires an explicit click and supports withdrawal and account isolation', async ({ page }) => {
  await exported(page); const fixture = await interestFixture(page); await page.goto('/pricing/?plan=pro');
  const pro = page.locator('#pro');
  await expect(pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true })).toBeEnabled(); expect(fixture.attempts).toHaveLength(0);
  await expect(pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true })).toBeFocused();
  await pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true }).click();
  await expect(pro.getByRole('status')).toContainText('علاقه‌مندی‌ات ثبت شد'); expect(fixture.attempts).toHaveLength(1);
  expect(fixture.attempts[0].csrf).toBe('fixture-csrf'); expect(fixture.attempts[0].key).toBeTruthy();
  await page.reload(); await expect(pro.getByRole('button', { name: 'لغو علاقه‌مندی' })).toBeVisible();
  await pro.getByRole('button', { name: 'لغو علاقه‌مندی' }).click(); await expect(pro.getByRole('status')).toContainText('لغو شد');
  expect(fixture.attempts[1].key).not.toBe(fixture.attempts[0].key);
  await pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true }).click(); await expect(pro.getByRole('button', { name: 'لغو علاقه‌مندی' })).toBeVisible();
  fixture.switchActor(); await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true })).toBeEnabled();
  expect(fixture.attempts).toHaveLength(3);
});

test('an uncertain interest save retries its original key and desired value', async ({ page }) => {
  await exported(page); const fixture = await interestFixture(page, true); await page.goto('/pricing/');
  const pro = page.locator('#pro'); await pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true }).click();
  await expect(pro.getByRole('alert')).toContainText('نتیجهٔ درخواست روشن نیست');
  await pro.getByRole('button', { name: 'بررسی نتیجهٔ درخواست' }).click();
  await expect(pro.getByRole('button', { name: 'لغو علاقه‌مندی' })).toBeVisible();
  expect(fixture.attempts).toHaveLength(2); expect(fixture.attempts[1]).toEqual(fixture.attempts[0]);
});

test('the labelled demo works with keyboard tabs and creates no real booking', async ({ page }) => {
  await exported(page); await anonymous(page); const writes: string[] = [];
  page.on('request', request => { if (request.url().includes('/v1/') && request.method() !== 'GET') writes.push(request.url()); });
  await page.goto('/landing/'); await page.locator('#demo').scrollIntoViewIfNeeded();
  const demo = page.locator('.profile-stage'); await expect(demo).toBeVisible();
  await demo.getByRole('tab', { name: 'نمونه‌کار', exact: true }).focus(); await page.keyboard.press('ArrowLeft');
  await expect(demo.getByRole('tab', { name: 'خدمات', exact: true })).toBeFocused();
  await demo.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
  await demo.locator('.time-options button').first().click(); await demo.getByRole('button', { name: 'دیدن جزئیات رزرو' }).click();
  await expect(page.getByRole('dialog')).toContainText('رزرو آزمایشی است');
  await page.getByRole('button', { name: 'پایان تجربه‌ی آزمایشی' }).click();
  await expect(page.getByRole('dialog')).toContainText('این، مسیر یک نوبت بود'); expect(writes).toEqual([]);
});
