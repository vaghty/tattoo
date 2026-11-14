import { test, expect, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

// Synthetic API fixtures and intercepted static exports only; no app process,
// subscription, payment, promotion activation or external request is created.
const catalogue = {
  catalogue_version: 'basic-2026-11-14-v1', sales_enabled: false,
  terms: [
    { id: 'basic-1m', plan: 'basic', paid_months: 1, price_rial: '3300000' },
    { id: 'basic-3m', plan: 'basic', paid_months: 3, price_rial: '9900000' },
    { id: 'basic-6m', plan: 'basic', paid_months: 6, price_rial: '19800000' },
    { id: 'basic-12m', plan: 'basic', paid_months: 12, price_rial: '39600000' },
  ],
  promotion: { status: 'pending_policy', matching_months: true },
  pro: { status: 'future', purchasable: false },
};

async function fixture(page: Page, options: { enterprise?: boolean; loseWithdrawal?: boolean; anonymous?: boolean } = {}) {
  // Container networking is disabled; these intercepted fixtures model a
  // connected client so intentional preference writes reach their fixture.
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await premiumFixture(page);
  await page.context().addCookies([{ name: 'provider_csrf', value: 'fixture', domain: '127.0.0.1', path: '/' }]);
  if (options.anonymous) await page.route('**/v1/**', route => route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد شو.', request_id: 'fixture' } }));
  await page.route('**/v1/public/plans', route => route.fulfill({ json: catalogue }));
  const interests: Record<string, boolean> = { pro: false, enterprise: options.enterprise ?? false };
  const writes: { plan: string; interested: boolean; key: string; csrf: string }[] = [];
  let lost = false;
  if (!options.anonymous) await page.route('**/v1/provider/plan-interest**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname;
    if (request.method() === 'GET') return route.fulfill({ json: { items: Object.entries(interests).map(([plan, interested]) => ({ plan, interested, updated_at: null })) } });
    const plan = path.split('/').at(-1)!;
    const { interested } = request.postDataJSON();
    writes.push({ plan, interested, key: request.headers()['idempotency-key'], csrf: request.headers()['x-csrf-token'] });
    interests[plan] = interested;
    if (options.loseWithdrawal && plan === 'enterprise' && !lost) { lost = true; return route.abort(); }
    return route.fulfill({ json: { plan, interested, updated_at: '2026-11-14T12:00:00Z' } });
  });
  return { writes };
}

for (const width of [320, 1280]) for (const theme of ['light', 'dark'] as const) {
  test(`Basic catalogue is readable and purchase remains unavailable at ${width}px ${theme}`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
    const { writes } = await fixture(page);
    const purchaseWrites: string[] = [];
    page.on('request', request => { if (request.method() !== 'GET' && /\/v1\/(?:public\/plans|.*(?:subscriptions|payments|checkout|purchases))/.test(request.url())) purchaseWrites.push(request.url()); });
    await page.goto('/pricing/');
    await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
    await expect(page.locator('.mkt-term')).toHaveCount(4);
    await expect(page.locator('.mkt-term-price')).toHaveText(['۳۳۰٬۰۰۰ تومان', '۹۹۰٬۰۰۰ تومان', '۱٬۹۸۰٬۰۰۰ تومان', '۳٬۹۶۰٬۰۰۰ تومان']);
    await expect(page.locator('.mkt-term h3')).toHaveText(['۱ ماه اشتراک پایه', '۳ ماه اشتراک پایه', '۶ ماه اشتراک پایه', '۱۲ ماه اشتراک پایه']);
    for (const button of await page.locator('.mkt-term button').all()) await expect(button).toBeDisabled();
    await expect(page.locator('.mkt-launch-note')).toContainText('هنوز فعال نیست');
    await expect(page.locator('.mkt-launch-note')).toContainText('شرایط شمول');
    await expect(page.locator('#pro')).toContainText('برای آینده؛ قابل خرید نیست');
    await expect(page.locator('#pro .mkt-term-price')).toHaveCount(0);
    await expect(page.locator('main')).not.toContainText('رایگان');
    await page.evaluate(() => document.fonts.ready);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
    await page.screenshot({ path: info.outputPath(`pricing-${width}-${theme}.png`), fullPage: true, animations: 'disabled' });
    expect(purchaseWrites).toEqual([]); expect(writes).toEqual([]);
  });
}

test('catalogue loading and failure do not show invented prices and retry reads the API again', async ({ page }) => {
  await fixture(page);
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/public/plans', async route => { await pending; return route.fulfill({ status: 503, json: { code: 'plans.unavailable', message: 'تعرفه‌ها موقتاً در دسترس نیستند.', request_id: 'fixture' } }); });
  await page.goto('/pricing/');
  await expect(page.locator('.mkt-catalogue').getByRole('status')).toContainText('در حال دریافت تعرفه‌های اشتراک');
  await expect(page.locator('.mkt-term')).toHaveCount(0);
  release();
  await expect(page.locator('.mkt-catalogue').getByRole('alert')).toContainText('تعرفه‌ها موقتاً در دسترس نیستند');
  await expect(page.locator('.mkt-term')).toHaveCount(0);
  await page.route('**/v1/public/plans', route => route.fulfill({ json: catalogue }));
  await page.locator('.mkt-catalogue').getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.locator('.mkt-term')).toHaveCount(4);
  await expect(page.locator('.mkt-catalogue')).toHaveAttribute('aria-busy', 'false');
});

for (const [name, invalid] of [
  ['null response', null],
  ['missing period', { ...catalogue, terms: catalogue.terms.slice(1) }],
  ['duplicate identifiers', { ...catalogue, terms: catalogue.terms.map(term => ({ ...term, id: 'duplicate' })) }],
  ['invalid amount', { ...catalogue, terms: catalogue.terms.map(term => ({ ...term, price_rial: '-10' })) }],
  ['unsupported sale activation', { ...catalogue, sales_enabled: true }],
  ['unsupported Pro sale', { ...catalogue, pro: { status: 'future', purchasable: true } }],
] as const) test(`a ${name} fails closed without purchasable terms`, async ({ page }) => {
  await fixture(page);
  await page.route('**/v1/public/plans', route => route.fulfill({ contentType: 'application/json', body: JSON.stringify(invalid) }));
  await page.goto('/pricing/');
  await expect(page.locator('.mkt-catalogue').getByRole('alert')).toContainText('تعرفه‌ها دریافت نشدند');
  await expect(page.locator('.mkt-term')).toHaveCount(0);
  await expect(page.locator('.mkt-catalogue').getByRole('button', { name: 'تلاش دوباره', exact: true })).toBeEnabled();
});

test('future Pro interest still needs an explicit action and can be withdrawn', async ({ page }) => {
  const { writes } = await fixture(page);
  await page.goto('/pricing/?plan=pro');
  const pro = page.locator('#pro');
  await expect(pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true })).toBeFocused();
  expect(writes).toEqual([]);
  await pro.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true }).click();
  await expect(pro.getByRole('status')).toContainText('هنوز اشتراکی خریداری نشده است');
  await pro.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true }).click();
  await expect(pro.getByRole('status')).toContainText('لغو شد');
  expect(writes.map(({ plan, interested }) => ({ plan, interested }))).toEqual([{ plan: 'pro', interested: true }, { plan: 'pro', interested: false }]);
});

test('legacy Enterprise withdrawal retains its original command after a lost response and restores focus', async ({ page }) => {
  const { writes } = await fixture(page, { enterprise: true, loseWithdrawal: true });
  await page.goto('/pricing/?plan=enterprise');
  const legacy = page.locator('#enterprise');
  await expect(legacy).toHaveAttribute('open', '');
  await expect(legacy.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true })).toBeFocused();
  expect(writes).toEqual([]);
  await legacy.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true }).click();
  await expect(legacy.getByRole('alert')).toContainText('نتیجهٔ درخواست روشن نیست');
  await legacy.getByRole('button', { name: 'بررسی نتیجهٔ درخواست', exact: true }).click();
  await expect(legacy.getByRole('status')).toContainText('لغو شد');
  await expect(legacy.getByRole('status')).toBeFocused();
  await expect(legacy.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true })).toHaveCount(0);
  expect(writes).toHaveLength(2); expect(writes[1]).toEqual(writes[0]);
  expect(writes[0]).toMatchObject({ plan: 'enterprise', interested: false, csrf: 'fixture' });
  expect(writes[0].key).toBeTruthy();
  await page.reload();
  await expect(legacy).toContainText('علاقه‌مندی فعالی برای این طرح نداری');
  await expect(legacy.getByRole('button')).toHaveCount(0);
});

test('an anonymous visitor can reach legacy preference management without registering interest', async ({ page }) => {
  await fixture(page, { anonymous: true });
  const writes: string[] = [];
  page.on('request', request => { if (request.method() !== 'GET' && request.url().includes('/plan-interest')) writes.push(request.url()); });
  await page.goto('/pricing/');
  const legacy = page.locator('#enterprise');
  await legacy.locator('summary').click();
  await expect(legacy.getByRole('link', { name: 'ورود برای مدیریت علاقه‌مندی', exact: true })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3Denterprise');
  await expect(page.locator('#pro').getByRole('link', { name: 'ورود برای ثبت علاقه‌مندی', exact: true })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3Dpro');
  expect(writes).toEqual([]);
});
