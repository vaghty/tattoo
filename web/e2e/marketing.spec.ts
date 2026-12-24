import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

async function exported(page: Page, tenantEnabled = false) {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  const origin = new URL(test.info().project.use.baseURL ?? 'http://127.0.0.1:3000').origin;
  await page.route('**/*', async route => {
    const url = new URL(route.request().url());
    if (url.pathname.startsWith('/v1/')) return route.fallback();
    if (url.origin !== origin) return route.abort();
    const suffix = url.pathname.endsWith('/') ? (route.request().headers().rsc ? 'index.txt' : 'index.html') : '';
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(url.pathname) + suffix);
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    try {
      let body = await readFile(file);
      if (tenantEnabled && extname(file) === '.html') body = Buffer.from(body.toString().replace('</head>', '<script type="application/json" id="vaghty-site">{"apex_origin":"https://vaghty.com","tenant_base_domain":"vaghty.com","request_origin":"https://vaghty.com","tenant":false}</script></head>'));
      await route.fulfill({ body, contentType: ({ '.html': 'text/html', '.txt': 'text/x-component', '.css': 'text/css', '.js': 'text/javascript', '.svg': 'image/svg+xml', '.woff2': 'font/woff2', '.png': 'image/png', '.webp': 'image/webp', '.avif': 'image/avif' } as Record<string, string>)[extname(file)] || 'application/octet-stream' });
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
    await expect(page.locator('.mkt-hero h1')).toContainText('وقتت برای مشتری‌هات؛ نه هماهنگی نوبت‌ها.');
    await expect(page.locator('.mkt-hero .mkt-poster')).toBeVisible();
    await expect(page.locator('.mkt-hero .mkt-poster')).toContainText('صفحهٔ نمایشی');
    await expect(page.locator('.mkt-hero .loading-skeleton')).toHaveCount(0);
    await expect(page.getByRole('link', { name: 'ساخت صفحهٔ کسب‌وکار' }).first()).toHaveAttribute('href', '/login/?next=%2Fprovider%2Fsetup%2F');
  });
});

test('anonymous interest preserves the plan through login without registering it', async ({ page }) => {
  await exported(page); await anonymous(page); const writes: string[] = [];
  page.on('request', request => { if (request.method() !== 'GET' && request.url().includes('/plan-interest')) writes.push(request.url()); });
  await page.goto('/pricing/?plan=pro');
  for (const plan of ['pro', 'enterprise']) {
    const legacy = page.locator('#' + plan);
    if (plan === 'pro') await expect(legacy).toHaveAttribute('open', '');
    else await legacy.locator('summary').click();
    await expect(legacy.getByRole('link', { name: 'ورود برای مدیریت علاقه‌مندی' })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3D' + plan);
  }
  expect(writes).toEqual([]);
});

async function interestFixture(page: Page, loseFirstResponse = false) {
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await page.context().addCookies([{ name: 'provider_csrf', value: 'fixture-csrf', domain: '127.0.0.1', path: '/' }]);
  let actor = 'provider-a', lost = false;
  const states: Record<string, Record<string, boolean>> = { 'provider-a': { pro: true, enterprise: false }, 'provider-b': { pro: false, enterprise: false } };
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
  const withdraw = pro.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true });
  await expect(withdraw).toBeFocused();
  expect(fixture.attempts).toHaveLength(0);
  await withdraw.click();
  await expect(pro.getByRole('status')).toContainText('لغو شد');
  expect(fixture.attempts[0]).toMatchObject({ interested: false, csrf: 'fixture-csrf' });
  expect(fixture.attempts[0].key).toBeTruthy();
  fixture.switchActor(); await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(pro).toContainText('علاقه‌مندی فعالی برای این طرح نداری');
  expect(fixture.attempts).toHaveLength(1);
});

test('an uncertain interest save retries its original key and desired value', async ({ page }) => {
  await exported(page); const fixture = await interestFixture(page, true); await page.goto('/pricing/?plan=pro');
  const pro = page.locator('#pro'); await pro.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true }).click();
  await expect(pro.getByRole('alert')).toContainText('نتیجهٔ درخواست روشن نیست');
  await pro.getByRole('button', { name: 'بررسی نتیجهٔ درخواست' }).click();
  await expect(pro.getByRole('status')).toContainText('لغو شد');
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
  await page.getByRole('button', { name: 'پایان تجربهٔ آزمایشی' }).click();
  await expect(page.getByRole('dialog')).toContainText('این، مسیر یک نوبت بود'); expect(writes).toEqual([]);
});

type Persona = 'published' | 'draft' | 'new' | 'unpublished' | 'customer' | 'both';
async function marketingSession(page: Page, persona: Persona) {
  const calls: string[] = [];
  let actor = 'provider-a';
  const workspace = {
    id: persona === 'new' ? '' : 'business-a', version: 1,
    published: persona === 'published' || persona === 'both', username: 'arad-studio',
    document: { name: 'آراد استودیو', owner_name: 'آراد', address: 'تهران، یوسف‌آباد', neighborhood: 'یوسف‌آباد',
      services: persona === 'draft' || persona === 'new' ? [] : [{ id: 'hair', name: 'کوتاهی مو', duration_minutes: 45, price_rial: '3500000', deposit_percent: 0, archived: false }],
      week: [{ day: 6, intervals: [{ start: '09:00', end: '18:00' }] }], exceptions: [] },
  };
  await page.route('**/v1/**', route => {
    const request = route.request(), url = new URL(request.url()); calls.push(url.pathname);
    if (url.pathname === '/v1/provider/profile' && persona !== 'customer') return route.fulfill({ json: { id: actor, realm: 'provider', name: actor === 'provider-a' ? 'آراد' : 'سامان', phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [] } });
    if (url.pathname === '/v1/customer/profile' && (persona === 'customer' || persona === 'both')) return route.fulfill({ json: { id: 'customer-a', realm: 'customer', name: 'نیما', phone: '+989130000000', version: 1, csrf_token: 'fixture', memberships: [] } });
    if (url.pathname === '/v1/provider/workspace') return route.fulfill({ json: { ...workspace, username: actor === 'provider-a' ? 'arad-studio' : 'saman-studio' } });
    if (url.pathname === '/v1/provider/plan-interest') return route.fulfill({ json: { items: [{ plan: 'pro', interested: false }, { plan: 'enterprise', interested: false }] } });
    return route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد شوید', request_id: 'fixture' } });
  });
  return { calls, switchActor: () => { actor = 'provider-b'; } };
}

for (const [persona, label, href] of [
  ['published', 'رفتن به دفتر من', '/'], ['both', 'رفتن به دفتر من', '/'],
  ['draft', 'ادامهٔ تکمیل صفحه', '/provider/setup/'], ['new', 'شروع ساخت صفحه', '/provider/setup/'],
  ['unpublished', 'بازبینی و انتشار صفحه', '/provider/setup/'], ['customer', 'نوبت‌های من', '/wallet/'],
] as const) test(`marketing session ${persona} has the correct direct action on every page`, async ({ page }) => {
  await exported(page); const fixture = await marketingSession(page, persona);
  for (const route of ['/landing/', '/pricing/', '/help/']) {
    fixture.calls.length = 0;
    await page.goto(route);
    if (route === '/pricing/') {
      const workspace = page.locator('.mkt-header .mkt-workspace-link');
      await expect(workspace).toHaveText(persona === 'customer' ? 'نوبت‌های من' : 'دفتر من');
      await expect(workspace).toHaveAttribute('href', persona === 'customer' ? '/wallet/' : '/');
    } else {
      await expect(page.locator('[data-marketing-primary]').first()).toHaveText(label);
      await expect(page.locator('[data-marketing-primary]').first()).toHaveAttribute('href', href);
    }
    await expect(page.locator('.mkt-header a[href^="/login/"]')).toHaveCount(0);
    if (persona !== 'customer') await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
    expect(fixture.calls.filter(path => path === '/v1/provider/profile')).toHaveLength(1);
    expect(fixture.calls.filter(path => path === '/v1/provider/workspace')).toHaveLength(persona === 'customer' ? 0 : 1);
  }
});

test('homepage stays visible when the session request stalls or fails', async ({ page }) => {
  await exported(page);
  await anonymous(page);
  let finish!: () => void;
  const stalled = new Promise<void>(resolve => { finish = resolve; });
  await page.route('**/v1/provider/profile', async route => {
    await stalled;
    await route.abort('timedout');
  }, { times: 2 });

  await page.goto('/', { waitUntil: 'commit' });
  const heading = page.locator('.mkt-hero h1');
  const primary = page.locator('.mkt-hero [data-marketing-primary]').first();
  const login = page.locator('.marketing a[href^="/login/"]');
  await expect(heading).toBeVisible();
  await expect(primary).toBeDisabled();
  await expect(login).toHaveCount(0);
  finish();

  const retry = page.locator('.mkt-hero').getByRole('button', { name: 'تلاش دوباره', exact: true });
  await expect(retry).toBeVisible();
  await expect(heading).toBeVisible();
  await expect(login).toHaveCount(0);
  await expect(page.getByRole('navigation', { name: 'ناوبری اصلی کسب‌وکار' })).toHaveCount(0);
  await retry.click();
  await expect(primary).toHaveAttribute('href', /^\/login\//);
});

test('marketing keeps login hidden while checking identity and does not infer logout from a server error', async ({ page }) => {
  await exported(page);
  let release!: () => void; const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/**', async route => { await pending; await route.fulfill({ status: 503, json: { code: 'unavailable', message: 'ارتباط برقرار نشد.', request_id: 'fixture' } }); });
  await page.goto('/landing/');
  await expect(page.locator('.mkt-hero h1')).toBeVisible();
  await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
  await expect(page.locator('[data-marketing-primary]').first()).toBeDisabled();
  release();
  await expect(page.locator('.mkt-hero').getByRole('button', { name: 'تلاش دوباره', exact: true })).toBeVisible();
  await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
});

test('direct login never displays the OTP form before an existing session is resolved', async ({ page }) => {
  await exported(page); const fixture = await marketingSession(page, 'new');
  let release!: () => void; const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/provider/profile', async route => { await pending; await route.fallback(); });
  await page.goto('/login/?next=%2Fprovider%2Fsetup%2F');
  await expect(page.locator('.session-loading')).toBeVisible();
  await expect(page.getByRole('button', { name: 'دریافت کد ورود', exact: true })).toHaveCount(0);
  release();
  await expect(page).toHaveURL(/\/provider\/setup\//);
  expect(fixture.calls.some(path => path.includes('/otp/'))).toBe(false);
});

test('every demo thumbnail opens its own photo with six distinct haircut samples', async ({ page }) => {
  await exported(page); await anonymous(page); await page.goto('/landing/#demo');
  const cards = page.locator('.post-grid button'); await expect(cards).toHaveCount(6);
  const sources = await cards.locator('img').evaluateAll(nodes => nodes.map(node => node.getAttribute('src')));
  expect(new Set(sources).size).toBe(6);
  for (let i = 0; i < 6; i++) {
    const alt = await cards.nth(i).locator('img').getAttribute('alt');
    await cards.nth(i).click();
    await expect(page.getByRole('dialog').locator('img')).toHaveAttribute('alt', alt!);
    await page.keyboard.press('Escape');
  }
});

test('a failed workspace read retains authenticated entry and offers a scoped retry', async ({ page }) => {
  await exported(page); await marketingSession(page, 'published');
  let fail = true;
  await page.route('**/v1/provider/workspace', route => fail ? route.fulfill({ status: 503, json: { code: 'unavailable', message: 'صفحه دریافت نشد.', request_id: 'fixture' } }) : route.fallback());
  await page.goto('/landing/');
  await expect(page.locator('.mkt-hero [data-marketing-primary]')).toHaveAttribute('href', '/');
  await expect(page.locator('.mkt-hero').getByRole('button', { name: 'بررسی دوبارهٔ صفحه' })).toBeVisible();
  await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
  fail = false; await page.locator('.mkt-hero').getByRole('button', { name: 'بررسی دوبارهٔ صفحه' }).click();
  await expect(page.locator('.mkt-hero').getByRole('link', { name: 'دیدن صفحهٔ من' })).toHaveAttribute('href', '/business/@arad-studio');
});

test('marketing clears a previous account and public page during a cross-tab identity change', async ({ page }) => {
  await exported(page); const fixture = await marketingSession(page, 'published'); await page.goto('/landing/');
  await expect(page.locator('.mkt-hero').getByRole('link', { name: 'دیدن صفحهٔ من' })).toHaveAttribute('href', '/business/@arad-studio');
  let release!: () => void; const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/provider/profile', async route => { await pending; await route.fallback(); });
  fixture.switchActor();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(page.locator('.marketing a[href="/business/@arad-studio"]')).toHaveCount(0);
  await expect(page.locator('.mkt-account')).not.toContainText('آراد');
  await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
  release();
  await expect(page.locator('.mkt-account')).toContainText('سامان');
  await expect(page.locator('.mkt-hero').getByRole('link', { name: 'دیدن صفحهٔ من' })).toHaveAttribute('href', '/business/@saman-studio');
});

test('marketing renews an expired access session without login or OTP', async ({ page }) => {
  await exported(page); await marketingSession(page, 'published');
  await page.context().addCookies([{ name: 'provider_csrf', value: 'fixture', domain: '127.0.0.1', path: '/' }]);
  let profileReads = 0; const writes: string[] = [];
  page.on('request', request => { if (request.method() === 'POST') writes.push(new URL(request.url()).pathname); });
  const renewed = { id: 'provider-a', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'renewed-fixture', memberships: [], test_mode: true };
  await page.route('**/v1/provider/profile', route => ++profileReads <= 2 ? route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'منقضی', request_id: 'fixture' } }) : route.fulfill({json:renewed}));
  await page.route('**/v1/provider/auth/refresh', route => route.fulfill({ json: renewed, headers: { 'Set-Cookie': 'provider_csrf=renewed-fixture; Path=/; SameSite=Lax' } }));
  await page.goto('/landing/');
  await expect(page.locator('.mkt-hero [data-marketing-primary]')).toHaveText('رفتن به دفتر من');
  await expect(page.locator('.marketing a[href^="/login/"]')).toHaveCount(0);
  expect(writes).toEqual(['/v1/provider/auth/refresh']);
});

test('changing demo services clears the previous time and reset restores the portfolio', async ({ page }) => {
  await exported(page); await anonymous(page); await page.goto('/landing/#demo');
  const demo = page.locator('.profile-stage'); await demo.getByRole('tab', { name: 'خدمات', exact: true }).click();
  await demo.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
  await demo.locator('.time-options button').first().click();
  await expect(demo.getByRole('button', { name: 'دیدن جزئیات رزرو' })).toBeEnabled();
  await demo.getByRole('tab', { name: 'خدمات', exact: true }).click();
  await demo.getByRole('button', { name: /اصلاح و فرم‌دهی ریش/ }).click();
  await demo.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
  await expect(demo.getByRole('button', { name: 'دیدن جزئیات رزرو' })).toBeDisabled();
  await demo.getByRole('button', { name: 'شروع دوبارهٔ نمونه' }).click();
  await expect(demo.getByRole('tab', { name: 'نمونه‌کار', exact: true })).toHaveAttribute('aria-selected', 'true');
});

for (const width of [320, 430, 1280]) test(`photographic landing is readable in dark mode at ${width}px`, async ({ page }, info) => {
  await exported(page); await anonymous(page); await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'reduce' });
  await page.setViewportSize({ width, height: 900 }); await page.goto('/landing/');
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
  await expect(page.locator('.mkt-hero [data-marketing-primary]')).toHaveAttribute('href', '/login/?next=%2Fprovider%2Fsetup%2F');
  const style = await page.locator('.mkt-hero .mkt-poster').evaluate(node => ({ color: getComputedStyle(node).color, surface: getComputedStyle(node).backgroundColor }));
  expect(style.surface).not.toBe('rgb(255, 255, 255)'); expect(style.color).not.toBe(style.surface);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath('landing-dark-' + width + '.png'), fullPage: true, animations: 'disabled' });
});

for (const width of [320, 390, 430]) test(`mobile first impression and complete demo stay usable at ${width}px`, async ({ page }, info) => {
  await exported(page); await anonymous(page); await page.setViewportSize({ width, height: 900 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  const writes: string[] = [], errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => { if (request.url().includes('/v1/') && request.method() !== 'GET') writes.push(request.url()); });
  await page.goto('/landing/'); await page.evaluate(() => document.fonts.ready);
  const photos = page.locator('.mkt-hero .mkt-poster-photos');
  await expect.poll(() => photos.locator('img').evaluateAll(images => images.length === 3 && images.every(image => (image as HTMLImageElement).naturalWidth > 0))).toBe(true);
  const photoBox = (await photos.boundingBox())!, serviceBox = (await page.locator('.mkt-hero .mkt-poster-service').boundingBox())!;
  expect(photoBox.y + photoBox.height).toBeLessThan(900);
  expect(photoBox.y + photoBox.height).toBeLessThanOrEqual(serviceBox.y);
  await page.screenshot({ path: info.outputPath('hero-mobile-' + width + '.png'), animations: 'disabled' });
  for (const control of [page.locator('.mkt-header .theme-toggle'), page.locator('.mkt-header .mkt-login')]) expect((await control.boundingBox())!.height).toBeGreaterThanOrEqual(44);
  await page.locator('.mkt-hero').getByRole('link', { name: 'رزرو نمونه را امتحان کن' }).click();
  const demo = page.locator('.profile-stage'); await expect(demo).toBeVisible();
  for (const control of await demo.locator('.profile-top button, .profile-tabs button, .demo-counts button').all()) {
    const box = (await control.boundingBox())!; expect(box.width).toBeGreaterThanOrEqual(44); expect(box.height).toBeGreaterThanOrEqual(44);
  }
  await demo.locator('.post-grid button').first().click();
  const media = page.getByRole('dialog'); await expect(media.locator('img')).toBeVisible();
  expect((await media.boundingBox())!.width).toBeLessThanOrEqual(width);
  await page.keyboard.press('Escape'); await expect(demo.locator('.post-grid button').first()).toBeFocused();
  await demo.getByRole('tab', { name: 'خدمات', exact: true }).click();
  await demo.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
  await demo.locator('.time-options button').first().click(); await demo.getByRole('button', { name: 'دیدن جزئیات رزرو' }).click();
  await page.getByRole('button', { name: 'پایان تجربهٔ آزمایشی' }).click();
  await expect(page.getByRole('dialog').getByRole('link', { name: 'ساخت صفحهٔ کسب‌وکار' })).toHaveAttribute('href', '/login/?next=%2Fprovider%2Fsetup%2F');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  expect(writes).toEqual([]); expect(errors).toEqual([]);
});

test('mobile account menu keeps its full accessible name and stays within the screen', async ({ page }) => {
  await exported(page); await marketingSession(page, 'published'); await page.setViewportSize({ width: 320, height: 740 });
  const name = 'آراد رحیمی، آرایشگر و صاحب استودیو';
  await page.route('**/v1/provider/profile', route => route.fulfill({ json: { id: 'provider-a', realm: 'provider', name, phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [] } }));
  await page.goto('/landing/');
  const account = page.getByRole('button', { name: 'حساب ' + name, exact: true }); await expect(account).toBeVisible();
  expect((await account.boundingBox())!.height).toBeGreaterThanOrEqual(44);
  await account.click(); await expect(page.getByRole('navigation', { name: 'حساب کاربری' })).toBeVisible();
  const popup = (await page.locator('.mkt-account .profile-popover').boundingBox())!;
  expect(popup.x).toBeGreaterThanOrEqual(0); expect(popup.x + popup.width).toBeLessThanOrEqual(320);
  await page.keyboard.press('Escape'); await expect(account).toBeFocused();
  await expect(page.locator('.mkt-header a[href^="/login/"]')).toHaveCount(0);
});

test('a failed demo download retains the static walkthrough and can be retried without reloading', async ({ page }) => {
  await exported(page); await anonymous(page); await page.setViewportSize({ width: 390, height: 700 });
  const scripts = new Set<string>();
  page.on('request', request => { if (request.resourceType() === 'script') scripts.add(new URL(request.url()).pathname); });
  await page.goto('/landing/');
  await expect(page.locator('.mkt-hero [data-marketing-primary]')).toHaveAttribute('href', '/login/?next=%2Fprovider%2Fsetup%2F');
  const initial = new Set(scripts); let fail = true;
  await page.route('**/_next/static/chunks/*.js', route => fail && !initial.has(new URL(route.request().url()).pathname) ? route.abort() : route.fallback());
  await page.locator('#demo').scrollIntoViewIfNeeded();
  await expect(page.locator('#demo').getByRole('alert')).toContainText('پیش‌نمایش آماده نشد');
  await expect(page.locator('#demo [data-demo-walkthrough]')).toBeVisible();
  fail = false; await page.getByRole('button', { name: 'تلاش دوبارهٔ پیش‌نمایش' }).click();
  await expect(page.locator('.profile-stage .post-grid button')).toHaveCount(6);
});

test('landing A11: RTL tabs control real panels and keep one roving tab stop', async ({ page }) => {
  await exported(page); await anonymous(page);
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.setViewportSize({ width: 320, height: 720 });
  await page.goto('/landing/#demo');
  const stage = page.locator('.profile-stage');
  const tabs = stage.getByRole('tab');
  await expect(tabs).toHaveCount(4);
  expect(await stage.evaluate(node => getComputedStyle(node).direction)).toBe('rtl');
  for (const tab of await tabs.all()) {
    const control = await tab.getAttribute('aria-controls');
    const id = await tab.getAttribute('id');
    expect(control).toMatch(/^demo-panel-/);
    await expect(stage.locator('[id="' + control + '"]')).toHaveAttribute('aria-labelledby', id!, { timeout: 2000 });
  }
  await tabs.nth(0).focus();
  for (const [key, index] of [['ArrowLeft', 1], ['End', 3], ['ArrowLeft', 0], ['ArrowRight', 3], ['Home', 0]] as const) {
    await page.keyboard.press(key);
    await expect(tabs.nth(index)).toBeFocused();
    await expect(tabs.nth(index)).toHaveAttribute('aria-selected', 'true');
    await expect(stage.locator('[role="tab"][tabindex="0"]')).toHaveCount(1);
    const panel = stage.getByRole('tabpanel');
    await expect(panel).toHaveCount(1);
    await expect(panel).toHaveAttribute('id', (await tabs.nth(index).getAttribute('aria-controls'))!);
  }
  await page.keyboard.press('Tab');
  await expect(stage.getByRole('tabpanel')).toBeFocused();
  expect(await stage.getByRole('tabpanel').evaluate(node => getComputedStyle(node).animationName)).toBe('none');
});

test('landing A11: keyboard booking holds modal focus and restores a useful control', async ({ page }) => {
  await exported(page); await anonymous(page);
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.setViewportSize({ width: 390, height: 720 });
  await page.goto('/landing/#demo');
  const stage = page.locator('.profile-stage');
  const services = stage.getByRole('tab', { name: 'خدمات', exact: true });
  const calendar = stage.getByRole('tab', { name: 'تقویم', exact: true });
  const photo = stage.locator('.post-grid button').first();
  await photo.press('Enter');
  const media = page.getByRole('dialog');
  await expect(media).toHaveAccessibleDescription(/نمایشی/);
  await page.keyboard.press('Escape');
  await expect(photo).toBeFocused();
  await page.keyboard.press('Enter');
  await media.getByRole('button', { name: 'دیدن خدمات این صفحه' }).press('Enter');
  await expect(services).toBeFocused({ timeout: 2000 });
  await stage.getByRole('button', { name: 'انتخاب زمان', exact: true }).press('Enter');
  await expect(calendar).toBeFocused();
  await stage.locator('.time-options button').first().press('Enter');
  const review = stage.getByRole('button', { name: 'دیدن جزئیات رزرو' });
  await review.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'مرور نوبت نمونه' });
  await expect(dialog).toBeFocused();
  await expect(dialog).toHaveAccessibleDescription(/پرداخت یا نوبت واقعی ثبت نمی‌شود/);
  for (const key of ['Tab', 'Tab', 'Tab', 'Tab', 'Shift+Tab', 'Shift+Tab', 'Shift+Tab', 'Shift+Tab']) {
    await page.keyboard.press(key);
    expect(await dialog.evaluate(node => node.contains(document.activeElement))).toBe(true);
  }
  await page.keyboard.press('Escape');
  await expect(review).toBeFocused();
  await review.press('Enter');
  await dialog.getByRole('button', { name: 'پایان تجربهٔ آزمایشی' }).press('Enter');
  const complete = page.getByRole('dialog', { name: 'این، مسیر یک نوبت بود.' });
  await expect(complete).toBeFocused();
  await complete.getByRole('button', { name: 'شروع دوبارهٔ نمونه' }).press('Enter');
  await expect(stage.getByRole('tab', { name: 'نمونه‌کار' })).toBeFocused();
});

test.describe('landing A11 static reading order', () => {
  test.use({ javaScriptEnabled: false });
  test('landing A11: no-JS skip link bypasses navigation and reaches the next main control', async ({ page }) => {
    await exported(page); await page.setViewportSize({ width: 320, height: 720 });
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await page.goto('/landing/');
    await expect(page.locator('html')).toHaveAttribute('lang', 'fa');
    await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
    await page.keyboard.press('Tab');
    await expect(page.getByRole('link', { name: 'رفتن به محتوای اصلی' })).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(page.getByRole('main')).toBeFocused();
    await page.keyboard.press('Tab');
    await expect(page.getByRole('main').getByRole('link', { name: 'ساخت صفحهٔ کسب‌وکار' }).first()).toBeFocused();
  });
});

for (const [width, height] of [[568, 320], [640, 360], [320, 400]]) {
  test(`landing A11 reflow: keyboard can finish demo at ${width}×${height}`, async ({ page }) => {
    await exported(page); await anonymous(page);
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await page.setViewportSize({ width, height });
    const writes: string[] = [];
    page.on('request', request => {
      if (request.url().includes('/v1/') && request.method() !== 'GET') writes.push(request.url());
    });
    await page.goto('/landing/#demo');
    const stage = page.locator('.profile-stage');
    await stage.getByRole('tab', { name: 'خدمات', exact: true }).press('Enter');
    await stage.getByRole('button', { name: 'انتخاب زمان', exact: true }).press('Enter');
    await stage.locator('.time-options button').first().press('Enter');
    const review = stage.getByRole('button', { name: 'دیدن جزئیات رزرو' });
    await review.press('Enter');
    const dialog = page.getByRole('dialog', { name: 'مرور نوبت نمونه' });
    await expect(dialog).toBeFocused();
    const close = dialog.getByRole('button', { name: 'بستن', exact: true });
    const submit = dialog.getByRole('button', { name: 'پایان تجربهٔ آزمایشی' });
    await expect(close).toBeInViewport({ ratio: 1 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    const scrollRegion = dialog.getByRole('region', { name: 'محتوای پنجره' });
    expect(await scrollRegion.evaluate(node => node.scrollHeight > node.clientHeight)).toBe(true);
    for (let i = 0; i < 6 && !(await submit.evaluate(node => document.activeElement === node)); i++) {
      await page.keyboard.press('Tab');
      expect(await dialog.evaluate(node => node.contains(document.activeElement))).toBe(true);
    }
    await expect(submit).toBeFocused();
    await expect(submit).toBeInViewport({ ratio: 1 });
    await expect(close).toBeInViewport({ ratio: 1 });
    await page.keyboard.press('Enter');
    await expect(page.getByRole('dialog', { name: 'این، مسیر یک نوبت بود.' })).toBeFocused();
    await page.keyboard.press('Escape');
    await expect(review).toBeFocused();
    expect(writes).toEqual([]);
  });
}

for(const width of [320,360,390])test('provider entry stays readable and keyboard reachable at '+width,async({page})=>{
 await exported(page);await anonymous(page);
 await page.setViewportSize({width,height:640});
 await page.goto('/landing/');
 const login=page.locator('.mkt-header a.mkt-login');
 await expect(login).toHaveAccessibleName('ورود کسب‌وکار');
 await page.evaluate(()=>document.fonts.ready);
 if(process.env.HEADER_SHOT)await page.screenshot({path:process.env.HEADER_SHOT+width+'.png'});
 const lines=await login.evaluate(node=>{
  const range=document.createRange();
  range.selectNodeContents(node.firstChild!);
  return new Set([...range.getClientRects()].map(r=>Math.round(r.top))).size;
 });
 expect(lines).toBe(1);
 await page.locator('.mkt-header .mkt-brand').focus();
 await page.keyboard.press('Tab');
 await expect(page.locator('.mkt-header .theme-toggle')).toBeFocused();
 await page.keyboard.press('Tab');
 await expect(login).toBeFocused();
 await page.keyboard.press('Tab');
 await expect(page.locator('.mkt-menu-trigger')).toBeFocused();
 await page.evaluate(()=>{document.documentElement.style.fontSize='200%'});
 await expect(login).toBeInViewport();
 expect(await page.locator('.mkt-header').evaluate(node=>node.scrollWidth-node.clientWidth)).toBeLessThanOrEqual(1);
});
