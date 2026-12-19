import { test, expect, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

// Synthetic private participants and static request interception only.
const receipt = {
  id: 'apt_obligation', realm: 'provider', status: 'confirmed', version: 2,
  starts_at: '2026-11-14T10:00:00+03:30', ends_at: '2026-11-14T10:45:00+03:30', created_at: '2026-11-13T12:00:00Z',
  services: [{ id: 'hair', name: 'کوتاهی مو', duration_minutes: 45, price_rial: '3300000', deposit_percent: 20, archived: false }],
  business: { id: 'business-unpublished', name: 'سالن پیشین', address: 'تهران، خیابان نمونه', username: 'arad' },
  customer: { name: 'مشتری نوبت پیشین', phone: '+989121234567' },
  provider: { name: 'صاحب سالن', phone: '+989129876543' },
  money: { total_rial: '3300000', online_rial: '1000000', offline_rial: '0' },
  calendar: { title: 'کوتاهی مو', description: 'نوبت آزمایشی', location: 'تهران', start: '2026-11-14T10:00:00+03:30', end: '2026-11-14T10:45:00+03:30' },
  delivery: { sms_enabled: false, sms_recovery_enabled: false, push_enabled: false },
  manage_href: '/booking/?realm=provider&id=apt_obligation',
};
const path = '/booking/?realm=provider&id=apt_obligation';

async function fixture(page: Page, options: { anonymous?: boolean; detailStatus?: number; delayFirst?: Promise<void> } = {}) {
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await premiumFixture(page);
  await page.context().addCookies([
    { name: 'provider_csrf', value: 'fixture-provider', domain: '127.0.0.1', path: '/' },
    { name: 'customer_csrf', value: 'fixture-customer', domain: '127.0.0.1', path: '/' },
  ]);
  let actor = options.anonymous ? '' : 'provider-a', reads = 0;
  const requests: { path: string; method: string }[] = [];
  const sockets: string[] = [];
  page.on('websocket', socket => { const url = new URL(socket.url()); if (url.pathname.startsWith('/v1/')) sockets.push(url.pathname); });
  page.on('request', request => { const url = new URL(request.url()); if (url.pathname.startsWith('/v1/')) requests.push({ path: url.pathname, method: request.method() }); });
  await page.route('**/v1/provider/profile', route => actor
    ? route.fulfill({ json: { id: actor, realm: 'provider', name: 'صاحب سالن', phone: '+989120000000', version: 1, csrf_token: 'fixture-provider', memberships: [] } })
    : route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد حساب کسب‌وکار شو.', request_id: 'fixture' } }));
  await page.route('**/v1/provider/auth/refresh', route => route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد حساب کسب‌وکار شو.', request_id: 'fixture' } }));
  await page.route('**/v1/provider/bookings/apt_obligation/details', async route => {
    const owner = actor, first = ++reads === 1;
    if (first && options.delayFirst) await options.delayFirst;
    if (owner !== 'provider-a' || options.detailStatus) return route.fulfill({ status: options.detailStatus ?? 404, json: { code: 'shop.missing', message: 'این نوبت برای حساب فعلی در دسترس نیست.', request_id: 'fixture' } });
    return route.fulfill({ json: receipt });
  });
  return { requests, sockets, switchActor: () => { actor = 'provider-b'; }, revoke: () => { actor = ''; }, detailReads: () => reads };
}

for (const theme of ['light', 'dark'] as const) test(`provider notice opens its receipt at 320px ${theme} without workspace or customer calls`, async ({ page }, info) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
  const { requests } = await fixture(page);
  await page.goto(path);
  await expect(page.getByRole('heading', { name: 'جزئیات نوبت کسب‌وکار', exact: true })).toBeVisible();
  await expect(page.locator('.provider-receipt-party')).toContainText('مشتری نوبت پیشین');
  await expect(page.locator('.provider-receipt-status')).toHaveText('تأیید شده');
  await expect(page.locator('.booking-details')).toContainText('۳۳۰٬۰۰۰ تومان');
  await expect(page.getByRole('link', { name: 'مدیریت، جابه‌جایی یا لغو در تقویم', exact: true })).toHaveAttribute('href', '/provider/calendar/?date=2026-11-14&appointment=apt_obligation');
  await expect(page.getByRole('link', { name: 'افزودن به تقویم', exact: true })).toHaveAttribute('href', '/v1/provider/bookings/apt_obligation/calendar.ics');
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  await page.screenshot({ path: info.outputPath(`provider-receipt-320-${theme}.png`), fullPage: true, animations: 'disabled' });
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
  expect(requests.some(request => request.path.endsWith('/workspace'))).toBe(false);
  expect(requests.filter(request => request.method !== 'GET')).toEqual([]);
});

test('a customer session cannot open a provider link and the provider login preserves the resource', async ({ page }) => {
  const { requests } = await fixture(page, { anonymous: true });
  await page.goto(path);
  await expect(page.getByRole('link', { name: 'ورود به حساب کسب‌وکار', exact: true })).toHaveAttribute('href', '/login/?realm=provider&next=%2Fbooking%2F%3Frealm%3Dprovider%26id%3Dapt_obligation');
  await expect(page.locator('main')).not.toContainText(receipt.customer.name);
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
  expect(requests.some(request => request.path.endsWith('/details'))).toBe(false);
});

for (const status of [403, 404]) test(`provider ${status} stays in the provider realm and never falls back to customer`, async ({ page }) => {
  const { requests } = await fixture(page, { detailStatus: status });
  await page.goto(path);
  await expect(page.locator('main').getByRole('alert')).toContainText('این نوبت برای حساب فعلی در دسترس نیست');
  await expect(page.locator('main')).not.toContainText(receipt.customer.name);
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
  await expect(page.getByRole('button', { name: 'تلاش دوباره', exact: true })).toBeEnabled();
});

for (const query of [
  '?request=a&request=b', '?request=../private', '?id=apt_x&request=req_x', '?custom=1&id=apt_test',
  '?realm=staff&id=apt_obligation', '?realm=&id=apt_obligation',
  '?realm=provider&realm=customer&id=apt_obligation', '?realm=provider&id=apt_obligation&id=other',
  '?realm=provider&business=arad', '?realm=provider&id=../private',
  '?realm=customer&id=apt_obligation&id=other', '?realm=customer&id=',
]) test(`invalid receipt query ${query} does not enter a customer or provider journey`, async ({ page }) => {
  const { requests, sockets } = await fixture(page);
  await page.goto('/booking/' + query);
  await expect(page.getByRole('heading', { name: 'پیوند نوبت معتبر نیست', exact: true })).toBeVisible();
  await page.waitForLoadState('networkidle');
  expect(requests).toEqual([]);
  expect(sockets).toEqual([]);
});

test('account replacement removes the old provider receipt before rechecking ownership', async ({ page }) => {
  const { requests, switchActor } = await fixture(page);
  await page.goto(path);
  await expect(page.locator('.provider-receipt-party')).toContainText(receipt.customer.name);
  switchActor();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(page.locator('main')).not.toContainText(receipt.customer.name);
  await expect(page.locator('main').getByRole('alert')).toContainText('این نوبت برای حساب فعلی در دسترس نیست');
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
});

test('revoking the provider session removes private details and requires provider login', async ({ page }) => {
  const { requests, revoke } = await fixture(page);
  await page.goto(path);
  await expect(page.locator('.provider-receipt-party')).toContainText(receipt.customer.name);
  revoke();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(page.getByRole('link', { name: 'ورود به حساب کسب‌وکار', exact: true })).toBeVisible();
  await expect(page.locator('main')).not.toContainText(receipt.customer.name);
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
});

test('a foreign customer payload from the provider details URL is rejected before rendering', async ({ page }) => {
  const { requests } = await fixture(page);
  await page.route('**/v1/provider/bookings/apt_obligation/details', route => route.fulfill({ json: { ...receipt, realm: 'customer' } }));
  await page.goto(path);
  await expect(page.locator('main').getByRole('alert')).toContainText('جزئیات نوبت دریافت نشد');
  await expect(page.locator('main')).not.toContainText(receipt.customer.name);
  await expect(page.locator('.provider-receipt-party')).toHaveCount(0);
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
});

test('a late receipt from the old provider cannot reappear after account replacement', async ({ page }) => {
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  const { switchActor, detailReads } = await fixture(page, { delayFirst: pending });
  await page.goto(path);
  await expect.poll(detailReads).toBe(1);
  switchActor();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(page.locator('main').getByRole('alert')).toContainText('این نوبت برای حساب فعلی در دسترس نیست');
  release();
  await expect(page.locator('main')).not.toContainText(receipt.customer.name);
  await expect(page.locator('.provider-receipt-party')).toHaveCount(0);
});

test('the default customer route still reads its own customer receipt endpoint', async ({ page }) => {
  const { requests } = await fixture(page);
  await page.route('**/v1/customer/bookings/apt_obligation', route => route.fulfill({ status: 404, json: { code: 'shop.missing', message: 'رسید مشتری دریافت نشد.', request_id: 'fixture' } }));
  await page.goto('/booking/?id=apt_obligation');
  await expect(page.locator('main').getByRole('alert')).toContainText('رسید مشتری دریافت نشد');
  expect(requests.some(request => request.path === '/v1/customer/bookings/apt_obligation')).toBe(true);
  expect(requests.some(request => request.path === '/v1/provider/bookings/apt_obligation/details')).toBe(false);
});
