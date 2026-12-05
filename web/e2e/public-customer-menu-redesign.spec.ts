import { expect, test, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

const customerMenu = 'حساب و تنظیمات مشتری';
const providerMenu = 'تنظیمات و مدیریت';
const toProvider = 'رفتن به پنل کسب‌وکار';
const toCustomer = 'رفتن به حساب مشتری';
const profiles = {
  customer: { id: 'switch-customer', realm: 'customer', name: 'مشتری آزمایشی' },
  provider: { id: 'switch-provider', realm: 'provider', name: 'کسب‌وکار آزمایشی' },
} as const;
type Realm = keyof typeof profiles;

async function fixture(page: Page) {
  await premiumFixture(page);
  const state = { provider: 200, customer: 200, holdProvider: false };
  const reads: Realm[] = [];
  const writes: string[] = [];
  let release = () => {};
  const wait = new Promise<void>(done => { release = done; });
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if (path.startsWith('/v1/') && !['GET', 'HEAD'].includes(request.method())) writes.push(request.method() + ' ' + path);
  });
  await page.route(/\/v1\/(provider|customer)\/profile$/, async route => {
    const realm = new URL(route.request().url()).pathname.split('/')[2] as Realm;
    if (route.request().method() !== 'GET') return route.abort();
    reads.push(realm);
    const status = state[realm];
    if (realm === 'provider' && state.holdProvider) await wait;
    try {
      return await route.fulfill({ status, json: status === 200
        ? { ...profiles[realm], phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: true }
        : { code: 'auth.session_expired', message: 'وارد شو.', request_id: 'menu-fixture' },
      });
    } catch (error) { if (!state.holdProvider) throw error; }
  });
  return { state, reads, writes, release };
}

for (const width of [320, 390]) {
  test(`hamburger and both active accounts can switch without login at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 780 });
    await page.emulateMedia({ colorScheme: width === 320 ? 'dark' : 'light', reducedMotion: 'reduce' });
    const data = await fixture(page);
    await page.goto('/discover/');
    const tabs = page.getByRole('navigation', { name: 'منوی مشتری', exact: true });
    const trigger = page.getByRole('button', { name: 'منوی مشتری', exact: true });
    await expect(tabs.getByRole('link')).toHaveCount(4);
    await expect(tabs.getByRole('link', { name: 'آرایشگاه‌ها' })).toHaveAttribute('aria-current', 'page');
    await expect(trigger).toBeVisible();
    expect((await trigger.boundingBox())!.height).toBeGreaterThanOrEqual(44);
    expect((await trigger.boundingBox())!.width).toBeGreaterThanOrEqual(44);
    expect(data.reads).toEqual([]);

    await trigger.focus();
    await page.keyboard.press('Enter');
    const customer = page.getByRole('dialog', { name: customerMenu });
    await expect(customer).toBeVisible();
    expect(await customer.evaluate(node => node.contains(document.activeElement))).toBe(true);
    await expect(customer.getByRole('link', { name: 'درخواست‌های نوبت من' })).toHaveAttribute('href', '/booking/?request=list');
    await expect(customer.getByRole('link', { name: 'راهنمای وقتی' })).toHaveAttribute('href', '/help/');
    await expect(customer.getByRole('link', { name: toProvider })).toHaveAttribute('href', '/');
    expect(data.reads).toEqual(['customer', 'provider']);
    expect(await customer.evaluate(node => node.scrollWidth <= node.clientWidth + 1)).toBe(true);
    await expect(customer.getByText(profiles.provider.name, { exact: true })).toHaveCount(0);

    await page.keyboard.press('Escape');
    await expect(customer).toHaveCount(0);
    await expect(trigger).toBeFocused();
    await trigger.click();
    await customer.getByRole('link', { name: toProvider }).click();
    await expect(page).toHaveURL(url => url.pathname === '/');
    const providerTrigger = page.getByRole('button', { name: providerMenu });
    await expect(providerTrigger).toBeVisible();
    const before = data.reads.slice();
    await providerTrigger.click();
    const business = page.getByRole('dialog', { name: providerMenu });
    await expect(business.getByRole('link', { name: toCustomer })).toHaveAttribute('href', '/account/');
    // ProviderGate already owns a verified profile; opening settings adds
    // just the other-realm read, not another lookup of the current identity.
    expect(data.reads.slice(before.length)).toEqual(['customer']);
    await business.getByRole('link', { name: toCustomer }).click();
    await expect(page).toHaveURL(/\/account\/$/);
    await expect(page.getByRole('textbox', { name: 'نام و نام خانوادگی' })).toHaveValue(profiles.customer.name);
    await expect(page.getByRole('button', { name: 'منوی مشتری', exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
    expect(data.writes).toEqual([]);
  });
}

for (const current of ['customer', 'provider'] as const) {
  test(`an expired other session stays hidden from the ${current} menu and is not refreshed`, async ({ page }) => {
    const data = await fixture(page);
    const other = current === 'customer' ? 'provider' : 'customer';
    data.state[other] = 401;
    await page.goto(current === 'customer' ? '/discover/' : '/provider/profile/');
    // Stale CSRF cookie alone must not show a switch or initiate a refresh.
    await page.evaluate(realm => { document.cookie = realm + '_csrf=synthetic-expired; path=/'; }, other);
    const title = current === 'customer' ? customerMenu : providerMenu;
    const rejected = page.waitForResponse(response => response.status() === 401 &&
      new URL(response.url()).pathname === '/v1/' + other + '/profile');
    await page.getByRole('button', { name: current === 'customer' ? 'منوی مشتری' : providerMenu, exact: true }).click();
    const menu = page.getByRole('dialog', { name: title });
    const link = menu.getByRole('link', { name: current === 'customer' ? toProvider : toCustomer });
    await expect(menu.getByRole('link', { name: 'حساب و تنظیمات', exact: true })).toBeVisible();
    await rejected;
    expect(data.reads.filter(realm => realm === other)).toHaveLength(1);
    await expect(link).toHaveCount(0);
    expect(data.writes).toEqual([]);
  });
}

test('anonymous discovery menu does not ask for provider identity', async ({ page }) => {
  const data = await fixture(page);
  data.state.customer = 401;
  await page.goto('/discover/');
  await page.getByRole('button', { name: 'منوی مشتری', exact: true }).click();
  const menu = page.getByRole('dialog', { name: customerMenu });
  await expect(menu.getByRole('link', { name: 'حساب و تنظیمات', exact: true })).toBeVisible();
  await expect.poll(() => data.reads.length).toBe(1);
  expect(data.reads).toEqual(['customer']);
  await expect(menu.getByRole('link', { name: toProvider })).toHaveCount(0);
  expect(data.writes).toEqual([]);
});

test('a late availability check cannot restore a switch after the other session changes', async ({ page }) => {
  const data = await fixture(page);
  data.state.holdProvider = true;
  await page.goto('/discover/');
  const trigger = page.getByRole('button', { name: 'منوی مشتری', exact: true });
  const switchLink = page.getByRole('link', { name: toProvider });
  await trigger.click();
  await expect.poll(() => data.reads.filter(realm => realm === 'provider').length).toBe(1);
  await expect(switchLink).toHaveCount(0);
  const aborted = page.waitForEvent('requestfailed', { predicate: request =>
    new URL(request.url()).pathname === '/v1/provider/profile',
  });
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  data.release();
  await aborted;
  await expect(switchLink).toHaveCount(0);
  await page.keyboard.press('Escape');
  await trigger.click();
  await expect(switchLink).toBeVisible();
  expect(data.writes).toEqual([]);
});

test('an offline event removes the switch but leaves customer help reachable', async ({ page }) => {
  const data = await fixture(page);
  await page.route('**/logo.svg', route => route.request().method() === 'HEAD'
    ? route.abort('internetdisconnected') : route.fallback());
  await page.goto('/discover/');
  await page.getByRole('button', { name: 'منوی مشتری', exact: true }).click();
  const menu = page.getByRole('dialog', { name: customerMenu });
  const switchLink = menu.getByRole('link', { name: toProvider });
  await expect(switchLink).toBeVisible();
  const before = data.reads.length;
  await page.evaluate(() => {
    Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => false });
    window.dispatchEvent(new Event('offline'));
  });
  await expect(switchLink).toHaveCount(0);
  await expect(menu.getByRole('link', { name: 'راهنمای وقتی' })).toBeVisible();
  expect(data.reads).toHaveLength(before);
  expect(data.writes).toEqual([]);
});
