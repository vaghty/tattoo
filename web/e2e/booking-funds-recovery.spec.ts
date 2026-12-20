import { test, expect, type Page } from '@playwright/test';
import { resolve, extname } from 'node:path';
import { readFile } from 'node:fs/promises';

test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try {
      await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' });
    } catch {
      await route.fulfill({ status: 404, body: '' });
    }
  });
});

async function fixture(page: Page) {
  const state = { fail: '' as '' | 'money', settlement: false, online: '200000', walletReads: 0, moneyReads: 0, receiptReads: 0 };
  const mutations: string[] = [];
  const quote = {
    business_id: 'biz_fixture', username: 'arad', business_name: 'آرایشگاه آراد', address: 'نشانی نمونه', workspace_version: 1,
    services: [{ id: 'hair', name: 'کوتاهی مو', price_rial: '1000000', duration_minutes: 30, deposit_percent: 20, archived: false }],
    date: '2026-10-17', start: '10:00', starts_at: '2026-10-17T06:30:00Z', ends_at: '2026-10-17T07:00:00Z', duration_minutes: 30,
    total_rial: '1000000', deposit_rial: '200000', prepayment_rial: '200000', guarantee_rial: '0', due_now_rial: '200000', remaining_rial: '800000',
    policy_version: 'free-wallet-v1', expires_at: '2026-10-17T07:00:00Z', token: 'synthetic-quote', mock_payment: false,
  };
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname;
    if (route.request().method() !== 'GET') mutations.push(path);
    const send = (json: unknown, status = 200) => route.fulfill({ status, json });
    const unavailable = () => send({ code: 'money.unavailable', message: 'خواندن اطلاعات پرداخت انجام نشد.', request_id: 'fixture-read' }, 503);
    if (path === '/v1/customer/profile') return send({ id: 'customer_fixture', realm: 'customer', name: 'علی', phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: true });
    if (path === '/v1/customer/bookings/apt_fixture') {
      state.receiptReads++;
      // The receipt status and body deliberately remain identical on refresh.
      return send({ id: 'apt_fixture', status: 'completed', quote, hold_expires_at: null, payment_mode: 'wallet', payment_status: 'paid', created_at: '2026-10-17T06:00:00Z' });
    }
    if (path === '/v1/customer/wallet') {
      state.walletReads++;
      return send({ available_rial: '2000000', held_rial: '0', transactions: [], payments: [], outgoing: [], payments_enabled: true, refunds_enabled: true });
    }
    if (path === '/v1/customer/bookings/apt_fixture/money') {
      state.moneyReads++;
      return state.fail === 'money' ? unavailable() : send({ total_rial: '1000000', online_rial: state.online, offline_rial: '0', settlement_requested: state.settlement, available_rial:'2000000', payments_enabled:true, refunds_enabled:true, pending_payment:null });
    }
    return send({ code: 'request.not_found', message: 'پیدا نشد', request_id: 'fixture' }, 404);
  });
  return { state, mutations };
}

for (const failure of ['money'] as const) {
  test(`${failure} read failure ends loading and an explicit retry restores booking funds`, async ({ page }, info) => {
    const f = await fixture(page);
    f.state.fail = failure;
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/booking/?id=apt_fixture');
    const funds = page.locator('.booking-funds');
    await expect(funds.getByRole('alert')).toContainText('خواندن اطلاعات پرداخت انجام نشد.');
    await expect(funds.getByText('در حال بررسی سوابق…', { exact: true })).toHaveCount(0);
    const retry = funds.getByRole('button', { name: 'تلاش دوباره', exact: true });
    await expect(retry).toBeVisible();
    await expect(funds.getByRole('button', { name: 'تأیید پرداخت از کیف پول', exact: true })).toHaveCount(0);
    await page.screenshot({ path: info.outputPath(`booking-${failure}-failed.png`), fullPage: true });

    f.state.fail = '';
    await retry.click();
    await expect(funds.getByRole('alert')).toHaveCount(0);
    await expect(funds.getByText('در حال بررسی سوابق…', { exact: true })).toHaveCount(0);
    await expect(funds.locator('.money-row').filter({ hasText: 'پرداخت آنلاین' })).toContainText('۲۰٬۰۰۰ تومان');
    await expect(funds.getByRole('link', { name: 'مشاهدهٔ نوبت‌های من' })).toBeVisible();
    expect(f.state.walletReads).toBe(0);
    expect(f.state.moneyReads).toBe(2);
    expect(f.mutations).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  });
}

test('refreshing an unchanged completed receipt reveals a new settlement request', async ({ page }, info) => {
  const f = await fixture(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/booking/?id=apt_fixture');
  const funds = page.locator('.booking-funds');
  await expect(funds.getByText('پرداخت آنلاین', { exact: true })).toBeVisible();
  await expect(funds.getByRole('button', { name: 'تأیید پرداخت از کیف پول', exact: true })).toHaveCount(0);
  expect(f.state.moneyReads).toBe(1);

  f.state.settlement = true;
  f.state.online = '300000';
  await page.getByRole('button', { name: 'به‌روزرسانی وضعیت', exact: true }).click();
  await expect(funds.getByRole('button', { name: 'تأیید پرداخت از کیف پول', exact: true })).toHaveCount(0);
  await expect(funds.locator('.money-row').filter({ hasText: 'پرداخت آنلاین' })).toContainText('۳۰٬۰۰۰ تومان');
  await expect(funds.getByText('پرداخت آنلاین برای این نوبت فعال نیست.')).toBeVisible();
  expect(f.state.receiptReads).toBe(2);
  expect(f.state.moneyReads).toBe(2);
  expect(f.mutations).toEqual([]);
  await page.screenshot({ path: info.outputPath('completed-receipt-new-settlement.png'), fullPage: true });
});

test('failed refresh removes stale payment history until its explicit retry succeeds', async ({ page }) => {
  const f = await fixture(page);
  f.state.settlement = true;
  await page.goto('/booking/?id=apt_fixture');
  const funds = page.locator('.booking-funds');
  const pay = funds.getByRole('button', { name: 'تأیید پرداخت از کیف پول', exact: true });
  await expect(funds.getByText('پرداخت آنلاین', { exact: true })).toBeVisible();
  await expect(pay).toHaveCount(0);

  f.state.fail = 'money';
  await page.getByRole('button', { name: 'به‌روزرسانی وضعیت', exact: true }).click();
  await expect(funds.getByRole('alert')).toBeVisible();
  await expect(pay).toHaveCount(0);
  await expect(funds.getByText('در حال بررسی سوابق…', { exact: true })).toHaveCount(0);

  f.state.fail = '';
  f.state.online = '400000';
  await funds.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(funds.getByRole('alert')).toHaveCount(0);
  await expect(funds.getByText('پرداخت آنلاین', { exact: true })).toBeVisible();
  await expect(pay).toHaveCount(0);
  await expect(funds.getByText('پرداخت آنلاین برای این نوبت فعال نیست.')).toBeVisible();
  expect(f.mutations).toEqual([]);
});
