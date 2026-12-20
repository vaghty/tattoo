import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

async function fixture(page: Page) {
  test.skip(process.env.PLAYWRIGHT_EXPORT !== '1', 'Static export with intercepted APIs only.');
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/plain', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
  // Fail closed if a fixture accidentally tries to navigate to the PSP.
  await page.route('https://ipg.vandar.io/**', route => route.abort());
  const state = { actor: 'actor_A', delayA: false, delayB: false, failB: false, receiptFailure: false, receiptAFailure: false, delayReceiptA: false, delayProfileA: false, delayProfileB: false, refundFailure: false, walletReceipt: false, delayCancel: false, receiptStatus: 'confirmed' };
  const reads: { path: string; actor: string }[] = [], mutations: string[] = [];
  const commands: { path: string; body: unknown; key: string | undefined }[] = [];
  let releaseA = () => {}, releaseB = () => {}, finishA = () => {};
  const a = new Promise<void>(resolve => { releaseA = resolve; }), b = new Promise<void>(resolve => { releaseB = resolve; });
  const doneA = new Promise<void>(resolve => { finishA = resolve; });
  let releaseReceiptA = () => {}, finishReceiptA = () => {};
  const receiptA = new Promise<void>(resolve => { releaseReceiptA = resolve; }), doneReceiptA = new Promise<void>(resolve => { finishReceiptA = resolve; });
  let releaseProfileA = () => {}, finishProfileA = () => {};
  const profileA = new Promise<void>(resolve => { releaseProfileA = resolve; }), doneProfileA = new Promise<void>(resolve => { finishProfileA = resolve; });
  let releaseProfileB = () => {};
  const profileB = new Promise<void>(resolve => { releaseProfileB = resolve; });
  let releaseCancel = () => {}, finishCancel = () => {};
  const cancel = new Promise<void>(resolve => { releaseCancel = resolve; }), doneCancel = new Promise<void>(resolve => { finishCancel = resolve; });
  const quote = (id: string) => ({
    business_id: 'biz_' + id, username: id, business_name: id === 'apt_A' ? 'آرایشگاه اول' : 'آرایشگاه دوم', address: 'نشانی نمونه', workspace_version: 1,
    services: [{ id: 'hair', name: 'کوتاهی مو', price_rial: '1000000', duration_minutes: 30, deposit_percent: 20, archived: false }],
    date: '2026-10-17', start: '10:00', starts_at: '2026-10-17T06:30:00Z', ends_at: '2026-10-17T07:00:00Z', duration_minutes: 30,
    total_rial: '1000000', deposit_rial: '200000', prepayment_rial: '200000', guarantee_rial: '0', due_now_rial: '200000', remaining_rial: '800000',
    policy_version: 'free-wallet-v1', expires_at: '2026-10-17T07:00:00Z', token: 'fixture-quote', mock_payment: true,
  });
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname, actor = state.actor;
    const send = (json: unknown, status = 200) => route.fulfill({ json, status });
    if (route.request().method() !== 'GET') {
      mutations.push(path);
      commands.push({ path, body: route.request().postDataJSON(), key: route.request().headers()['idempotency-key'] });
    }
    reads.push({ path, actor });
    if (/^\/v1\/(customer|provider)\/profile$/.test(path)) {
      if (actor === 'actor_A' && state.delayProfileA) await profileA;
      if (actor === 'actor_B' && state.delayProfileB) await profileB;
      try { return await send({ id: actor, realm: path.includes('/provider/') ? 'provider' : 'customer', name: actor, phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: true }); }
      catch (error) { if (!(actor === 'actor_A' && state.delayProfileA)) throw error; }
      finally { if (actor === 'actor_A' && state.delayProfileA) finishProfileA(); }
      return;
    }
    if (path === '/v1/provider/workspace') return send({ id: 'biz_' + actor, username: 'fixture', version: 1, published: true, document: { name: 'آرایشگاه نمونه', services: [], week: [], exceptions: [] } });
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path === '/v1/provider/notifications') return send({ items: [], unread_count: 0, next_cursor: '' });
    if (path === '/v1/customer/bookings') return send({ items: [] });
    if (path === '/v1/customer/wallet') return send({ available_rial: '5000000', held_rial: '0', transactions: [], payments: [], outgoing: [], kyc: { state: 'missing', iban_last4: '', error_code: '' }, payments_enabled: true, refunds_enabled: true, payouts_enabled: false, kyc_enabled: false });
    if (path === '/v1/customer/wallet/refunds') return state.refundFailure ? send({ code: 'money.unavailable', message: 'نتیجهٔ بازگشت وجه مشخص نیست.', request_id: 'fixture-refund' }, 503) : send({ items: [] });
    if (path === '/v1/customer/bookings/apt_A/money') return send({ total_rial: '1000000', online_rial: '200000', offline_rial: '0', settlement_requested: false, available_rial:'5000000', payments_enabled:true, refunds_enabled:true, pending_payment:null });
    if (path === '/v1/customer/bookings/apt_A/cancel') {
      if (state.delayCancel) await cancel;
      try { return await send({ id: 'apt_A', status: 'cancelled' }); }
      finally { finishCancel(); }
    }
    if (/^\/v1\/(customer|provider)\/payments\/pay_[AB]$/.test(path)) {
      const id = path.endsWith('pay_A') ? 'pay_A' : 'pay_B';
      if (id === 'pay_A' && state.delayA) await a;
      if (id === 'pay_B' && state.delayB) await b;
      try {
        if (actor !== 'actor_A') return await send({ code: 'payment.not_owned', message: 'این پرداخت متعلق به حساب فعلی نیست.', request_id: 'fixture-owner' }, 403);
        if (id === 'pay_B' && state.failB) return await send({ code: 'payment.unavailable', message: 'خواندن پرداخت دوم انجام نشد.', request_id: 'fixture-payment' }, 503);
        return await send({ id, purpose: path.includes('/provider/') ? 'sms' : 'wallet', amount_rial: id === 'pay_A' ? '111110' : '222220', state: 'ready', booking_id: '', redirect_url: 'https://ipg.vandar.io/v4/' + id, created_at: '2026-10-17T06:00:00Z' });
      } catch (error) {
        // A resource change may correctly abort the deliberately delayed read.
        if (!(id === 'pay_A' && state.delayA) && !(id === 'pay_B' && state.delayB)) throw error;
      } finally { if (id === 'pay_A' && state.delayA) finishA(); }
      return;
    }
    if (path === '/v1/customer/bookings/apt_A' || path === '/v1/customer/bookings/apt_B') {
      const id = path.endsWith('apt_A') ? 'apt_A' : 'apt_B';
      if (id === 'apt_A' && state.delayReceiptA && actor === 'actor_A') await receiptA;
      if (actor !== 'actor_A') return send({ code: 'booking.not_found', message: 'نوبت پیدا نشد.', request_id: 'fixture-owner' }, 404);
      if (id === 'apt_A' && state.receiptAFailure) return send({ code: 'booking.unavailable', message: 'خواندن نوبت فعلی انجام نشد.', request_id: 'fixture-receipt' }, 503);
      if (id === 'apt_B' && state.receiptFailure) return send({ code: 'booking.unavailable', message: 'خواندن نوبت دوم انجام نشد.', request_id: 'fixture-receipt' }, 503);
      try { return await send({ id, status: state.receiptStatus, quote: { ...quote(id), mock_payment: !state.walletReceipt }, hold_expires_at: null, payment_mode: state.walletReceipt ? 'wallet' : 'mock', payment_status: state.walletReceipt ? 'paid' : 'simulated_succeeded', created_at: '2026-10-17T06:00:00Z' }); }
      catch (error) { if (!state.delayReceiptA) throw error; }
      finally { if (id === 'apt_A' && actor === 'actor_A' && state.delayReceiptA) finishReceiptA(); }
      return;
    }
    return send({ code: 'fixture.unexpected', message: 'درخواست خارج از سناریو است.', request_id: 'fixture' }, 404);
  });
  return { state, reads, mutations, commands, releaseA, releaseB, doneA, releaseReceiptA, doneReceiptA, releaseProfileA, doneProfileA, releaseProfileB, releaseCancel, doneCancel };
}

async function sameRoute(page: Page, href: string) {
  await page.evaluate(value => window.history.pushState(null, '', value), href);
  await expect(page).toHaveURL(new URL(href, page.url()).href);
}

async function customerChanged(page: Page) {
  await page.evaluate(() => { const channel = new BroadcastChannel('barbers-session'); channel.postMessage({ realm: 'customer' }); channel.close(); });
}

for (const realm of ['customer', 'provider']) {
  test(`${realm} payment A is hidden while payment B is slow and after its error`, async ({ page }, info) => {
    const f = await fixture(page); f.state.delayB = true; f.state.failB = true;
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/payment/?realm=' + realm + '&id=pay_A');
    const panel = page.locator('.money-payment'), gateway = panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true });
    await expect(panel.getByText('۱۱٬۱۱۱ تومان', { exact: true })).toBeVisible();
    if(realm==="provider") await expect(gateway).toHaveAttribute('href', 'https://ipg.vandar.io/v4/pay_A');
    else await expect(gateway).toHaveCount(0);
    await sameRoute(page, '/payment/?realm=' + realm + '&id=pay_B');
    await expect.poll(() => f.reads.some(r => r.path === '/v1/' + realm + '/payments/pay_B')).toBe(true);
    try {
      await expect(panel.getByText('۱۱٬۱۱۱ تومان', { exact: true })).toHaveCount(0);
      await expect(gateway).toHaveCount(0);
    } finally { f.releaseB(); }
    await expect(panel.getByRole('alert')).toContainText('خواندن پرداخت دوم انجام نشد.');
    await expect(panel.locator('.money-amount')).toHaveCount(0);
    await expect(gateway).toHaveCount(0);
    expect(f.mutations).toEqual([]);
    await page.screenshot({ path: info.outputPath(realm + '-payment-B-error-390.png'), fullPage: true });
  });
}

test('a late payment A response cannot replace the current payment B', async ({ page }) => {
  const f = await fixture(page); f.state.delayA = true;
  await page.goto('/payment/?id=pay_A');
  await expect.poll(() => f.reads.some(r => r.path.endsWith('/payments/pay_A'))).toBe(true);
  await sameRoute(page, '/payment/?id=pay_B');
  const panel = page.locator('.money-payment');
  await expect(panel.getByText('۲۲٬۲۲۲ تومان', { exact: true })).toBeVisible();
  f.releaseA(); await f.doneA;
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  await expect(panel.locator('.money-amount')).toBeVisible();
  await expect(panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true })).toHaveCount(0);
  await expect(panel.getByText('۱۱٬۱۱۱ تومان', { exact: true })).toHaveCount(0);
  expect(f.mutations).toEqual([]);
});

test('a customer actor change cannot inherit the previous payment amount or gateway', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/payment/?id=pay_A');
  const panel = page.locator('.money-payment');
  await expect(panel.locator('.money-amount')).toBeVisible();
  await expect(panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true })).toHaveCount(0);
  f.state.actor = 'actor_B';
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
  await expect(panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true })).toHaveCount(0);
  await expect(panel.locator('.money-amount')).toHaveCount(0);
  await expect(panel.getByRole('alert')).toContainText('این پرداخت متعلق به حساب فعلی نیست.');
  expect(f.mutations).toEqual([]);
});

test('online account revalidation hides payment A while the new actor profile is delayed', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/payment/?id=pay_A');
  const panel = page.locator('.money-payment'), gateway = panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true });
  await expect(panel.getByText('۱۱٬۱۱۱ تومان', { exact: true })).toBeVisible();
  await expect(gateway).toHaveCount(0);
  f.state.actor = 'actor_B'; f.state.delayProfileB = true;
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  try {
    await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
    await expect(page.locator('.money-amount')).not.toBeVisible();
    await expect(gateway).not.toBeVisible();
  } finally { f.releaseProfileB(); }
  await expect(panel.getByRole('alert')).toContainText('این پرداخت متعلق به حساب فعلی نیست.');
  await expect(panel.locator('.money-amount')).toHaveCount(0);
  await expect(gateway).toHaveCount(0);
  expect(f.mutations).toEqual([]);
});

test('a second online event validates the new actor without joining the old delayed profile', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/payment/?id=pay_A');
  const panel = page.locator('.money-payment');
  await expect(panel.getByText('۱۱٬۱۱۱ تومان', { exact: true })).toBeVisible();
  f.state.delayProfileA = true;
  const profileReads = f.reads.filter(r => r.path === '/v1/customer/profile').length;
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  await expect.poll(() => f.reads.filter(r => r.path === '/v1/customer/profile').length).toBe(profileReads + 1);
  f.state.actor = 'actor_B';
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  try {
    await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
    await expect(panel.getByRole('alert')).toContainText('این پرداخت متعلق به حساب فعلی نیست.');
  } finally { f.releaseProfileA(); }
  await f.doneProfileA;
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  await expect(panel.locator('.money-amount')).toHaveCount(0);
  await expect(panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true })).toHaveCount(0);
  expect(f.mutations).toEqual([]);
});

test('customer reconnect never replays retired refund commands', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/wallet/');
  await expect(page.locator('#bookings')).toBeVisible();
  const before = f.reads.filter(r => r.path === '/v1/customer/profile').length;
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  await expect.poll(() => f.reads.filter(r => r.path === '/v1/customer/profile').length).toBeGreaterThan(before);
  await expect(page.locator('#bookings')).toBeVisible();
  expect(f.reads.some(r => r.path.includes('/wallet'))).toBe(false);
  expect(f.commands).toEqual([]);
});

test('a delayed CustomerAuth profile cannot replace the new account after a local session event', async ({ page }) => {
  const f = await fixture(page); f.state.delayProfileA = true;
  let initial = true;
  await page.route('**/v1/customer/profile', async route => {
    if (!initial) return route.fallback();
    initial = false;
    return route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'برای ادامه وارد شوید.', request_id: 'fixture-anonymous' } });
  });
  await page.goto('/account/');
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_A')).toBe(true);
  await expect(page.locator('.booking-auth')).toBeVisible();
  f.state.actor = 'actor_B';
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'customer' } })));
  try {
    await expect(page.getByLabel('نام و نام خانوادگی', { exact: true })).toHaveValue('actor_B');
  } finally { f.releaseProfileA(); }
  await f.doneProfileA;
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  await expect(page.getByLabel('نام و نام خانوادگی', { exact: true })).toHaveValue('actor_B');
  await expect(page.locator('.booking-verified')).toHaveCount(0);
  expect(f.mutations).toEqual([]);
});

test('a provider session event does not replace the customer payment identity', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/payment/?id=pay_A');
  const panel = page.locator('.money-payment');
  await expect(panel.getByText('۱۱٬۱۱۱ تومان', { exact: true })).toBeVisible();
  const profileReads = f.reads.filter(r => r.path === '/v1/customer/profile').length;
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(panel.locator('.money-amount')).toBeVisible();
  await expect(panel.getByRole('link', { name: 'ادامه در درگاه امن پرداخت', exact: true })).toHaveCount(0);
  expect(f.reads.filter(r => r.path === '/v1/customer/profile')).toHaveLength(profileReads);
  expect(f.mutations).toEqual([]);
});

test('a failed receipt B read clears receipt A and retries B instead of A', async ({ page }) => {
  const f = await fixture(page); f.state.receiptFailure = true;
  await page.goto('/booking/?id=apt_A');
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  await sameRoute(page, '/booking/?id=apt_B');
  const main = page.getByRole('main');
  await expect(main.getByRole('alert')).toContainText('خواندن نوبت دوم انجام نشد.');
  await expect(page.locator('.booking-success bdi')).toHaveCount(0);
  await expect(main.getByRole('heading', { name: 'آرایشگاه اول', exact: true })).toHaveCount(0);
  f.state.receiptFailure = false;
  await main.getByRole('button', { name: /^بررسی/ }).click();
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_B');
  await expect(main.getByRole('heading', { name: 'آرایشگاه دوم', exact: true })).toBeVisible();
  expect(f.mutations).toEqual([]);
});

test('an actor change removes the previous customer receipt and private quote', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/booking/?id=apt_A');
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  f.state.actor = 'actor_B';
  await customerChanged(page);
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/bookings/apt_A' && r.actor === 'actor_B')).toBe(true);
  await expect(page.locator('.booking-success')).toHaveCount(0);
  await expect(page.getByRole('main').getByRole('heading', { name: 'آرایشگاه اول', exact: true })).toHaveCount(0);
  await expect(page.locator('.booking-details')).toHaveCount(0);
  await expect.soft(page.locator('.client-topbar')).not.toContainText('آرایشگاه اول');
  await page.getByRole('button', { name: 'بازگشت', exact: true }).click();
  await expect(page).toHaveURL(/\/wallet\/$/);
  expect(f.mutations).toEqual([]);
});

test('a delayed successful cancel callback cannot replace the new actor receipt validation', async ({ page }) => {
  const f = await fixture(page); f.state.walletReceipt = true; f.state.delayCancel = true;
  await page.goto('/booking/?id=apt_A');
  const funds = page.locator('.booking-funds');
  await funds.getByRole('button', { name: 'لغو نوبت', exact: true }).click();
  await funds.getByRole('button', { name: 'تأیید لغو نوبت', exact: true }).click();
  await expect.poll(() => f.commands.length).toBe(1);
  f.state.actor = 'actor_B'; f.state.delayProfileB = true;
  await customerChanged(page);
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
  f.releaseCancel(); await f.doneCancel;
  try {
    await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
    expect(f.reads.filter(r => r.path === '/v1/customer/bookings/apt_A' && r.actor === 'actor_B')).toHaveLength(0);
  } finally { f.releaseProfileB(); }
  await expect(page.getByRole('main').getByRole('alert')).toContainText('نوبت پیدا نشد.');
  await expect(page.getByRole('button', { name: 'بررسی دوبارهٔ حساب', exact: true })).toBeEnabled();
  await expect(page.getByText('در حال خواندن اطلاعات…', { exact: true })).toHaveCount(0);
  await expect(page.locator('.booking-success')).toHaveCount(0);
  await expect(page.locator('.booking-details')).toHaveCount(0);
  expect(f.commands).toHaveLength(1);
  expect(f.commands[0]).toMatchObject({ path: '/v1/customer/bookings/apt_A/cancel', body: {} });
  expect(f.commands[0].key).toBeTruthy();
});

test('an actor change during the initial receipt read suppresses the late old-actor receipt', async ({ page }) => {
  const f = await fixture(page); f.state.delayReceiptA = true;
  await page.goto('/booking/?id=apt_A');
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/bookings/apt_A' && r.actor === 'actor_A')).toBe(true);
  f.state.actor = 'actor_B'; await customerChanged(page);
  try {
    await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
    await expect(page.getByRole('main').getByRole('alert')).toContainText('نوبت پیدا نشد.');
  } finally { f.releaseReceiptA(); }
  await f.doneReceiptA;
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  await expect(page.locator('.booking-success')).toHaveCount(0);
  await expect(page.locator('.booking-details')).toHaveCount(0);
  await expect(page.locator('.client-topbar')).not.toContainText('آرایشگاه اول');
  await expect(page.getByRole('button', { name: 'بررسی دوبارهٔ حساب', exact: true })).toBeEnabled();
  expect(f.mutations).toEqual([]);
});

test('an established actor A then actor B404 ends loading with safe receipt recovery', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/booking/?id=apt_A');
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  await customerChanged(page);
  await expect.poll(() => f.reads.filter(r => r.path === '/v1/customer/bookings/apt_A' && r.actor === 'actor_A').length).toBe(2);
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  f.state.actor = 'actor_B'; await customerChanged(page);
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/bookings/apt_A' && r.actor === 'actor_B')).toBe(true);
  await expect(page.getByRole('main').getByRole('alert')).toContainText('نوبت پیدا نشد.');
  await expect(page.getByRole('button', { name: 'بررسی دوبارهٔ حساب', exact: true })).toBeEnabled();
  await expect(page.getByText('در حال خواندن اطلاعات…', { exact: true })).toHaveCount(0);
  await expect(page.locator('.client-topbar')).not.toContainText('آرایشگاه اول');
  await expect(page.locator('.booking-details')).toHaveCount(0);
  expect(f.mutations).toEqual([]);
});

test('a new actor receipt read does not join the previous delayed profile revalidation', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/booking/?id=apt_A');
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  f.state.delayProfileA = true; await customerChanged(page);
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_A')).toBe(true);
  f.state.actor = 'actor_B'; await customerChanged(page);
  try {
    await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
    await expect(page.getByRole('main').getByRole('alert')).toContainText('نوبت پیدا نشد.');
    await expect(page.getByRole('button', { name: 'بررسی دوبارهٔ حساب', exact: true })).toBeEnabled();
  } finally { f.releaseProfileA(); }
  await f.doneProfileA;
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  await expect(page.locator('.booking-success')).toHaveCount(0);
  await expect(page.locator('.booking-details')).toHaveCount(0);
  await expect(page.locator('.client-topbar')).not.toContainText('آرایشگاه اول');
  expect(f.mutations).toEqual([]);
});

test('local customer events recover a delayed receipt without BroadcastChannel and ignore provider events', async ({ page }) => {
  await page.addInitScript(() => { Reflect.deleteProperty(window, 'BroadcastChannel'); });
  const f = await fixture(page); f.state.delayReceiptA = true;
  await page.goto('/booking/?id=apt_A');
  await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/bookings/apt_A' && r.actor === 'actor_A')).toBe(true);
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  expect(f.reads.filter(r => r.path === '/v1/customer/profile')).toHaveLength(0);
  f.state.actor = 'actor_B';
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'customer' } })));
  try {
    await expect.poll(() => f.reads.some(r => r.path === '/v1/customer/profile' && r.actor === 'actor_B')).toBe(true);
    await expect(page.getByRole('main').getByRole('alert')).toContainText('نوبت پیدا نشد.');
  } finally { f.releaseReceiptA(); }
  await f.doneReceiptA;
  await expect(page.locator('.booking-success')).toHaveCount(0);
  await expect(page.locator('.booking-details')).toHaveCount(0);
  await expect(page.locator('.client-topbar')).not.toContainText('آرایشگاه اول');
  expect(f.mutations).toEqual([]);
});

test('same-actor failed receipt revalidation retains the canonical ID for explicit retry', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/booking/?id=apt_A');
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  f.state.receiptAFailure = true; await customerChanged(page);
  await expect(page.getByRole('main').getByRole('alert')).toContainText('خواندن نوبت فعلی انجام نشد.');
  await expect(page.locator('.client-topbar')).not.toContainText('آرایشگاه اول');
  await expect(page.locator('.booking-details')).toHaveCount(0);
  f.state.receiptAFailure = false;
  await page.getByRole('button', { name: 'بررسی دوبارهٔ حساب', exact: true }).click();
  await expect(page.locator('.booking-success bdi')).toHaveText('apt_A');
  await expect(page.getByRole('main').getByRole('heading', { name: 'آرایشگاه اول', exact: true })).toBeVisible();
  expect(f.reads.filter(r => r.path === '/v1/customer/bookings/apt_A')).toHaveLength(3);
  expect(f.mutations).toEqual([]);
});

for (const [status, copy] of [
  ['confirmed', 'منتظرت هستیم؛ جزئیات نوبتت اینجاست.'],
  ['in_progress', 'خدمتت در حال انجام است؛ جزئیات نوبتت اینجاست.'],
  ['completed', 'خدمتت انجام شده است؛ جزئیات نوبتت اینجاست.'],
  ['cancelled', 'این نوبت لغو شده است.'],
]) {
  test(`${status} receipt has truthful state-specific copy`, async ({ page }) => {
    const f = await fixture(page); f.state.receiptStatus = status;
    await page.goto('/booking/?id=apt_A');
    await expect(page.locator('.booking-success p')).toHaveText(copy);
    if (status === 'in_progress' || status === 'completed') await expect(page.getByRole('heading', { name: 'نوبتت ثبت شد', exact: true })).toHaveCount(0);
    expect(f.mutations).toEqual([]);
  });
}

test('appointments hub prioritises offers, separates history and preserves deep links at 390px', async ({page}) => {
  await page.setViewportSize({width:390,height:844});
  const f = await fixture(page);
  await page.route('**/v1/customer/bookings', route => route.fulfill({json:{items:[
    {id:'past',status:'completed',starts_at:'2020-01-01T10:00:00Z',service_name:'پیشین'},
    {id:'cancel',status:'cancelled',starts_at:'2099-01-01T10:00:00Z',service_name:'لغوشده'},
    {id:'next',status:'confirmed',starts_at:'2098-01-01T10:00:00Z',service_name:'آینده'}
  ]}}));
  await page.route('**/v1/customer/booking-requests?*', route => route.fulfill({json:{items:[
    {id:'new',state:'requested',quote:{business_name:'سالن'}},
    {id:'offer',state:'offered',expires_at:'2099-01-01T10:00:00Z',quote:{business_name:'استودیو'}}
  ],next_cursor:''}}));
  await page.goto('/wallet/');
  const requests = page.getByRole('region',{name:'درخواست‌ها و پیشنهادهای نوبت'});
  await expect(requests.getByRole('link').first()).toHaveAttribute('href','/booking/?request=offer');
  await expect(requests.getByRole('link').first()).toContainText('پیشنهاد آمادهٔ بررسی');
  await expect(page.locator('#bookings a').first()).toHaveAttribute('href','/booking/?id=next');
  await expect(page.getByRole('heading',{name:'سوابق و لغوشده‌ها'}).locator('..').getByRole('link')).toHaveCount(2);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  expect(f.reads.some(r => r.path.includes('/wallet'))).toBe(false);
  expect(f.commands).toEqual([]);
});

test('request pagination can return one page and never promotes an outdated offer',async({page})=>{
 const f=await fixture(page);
 await page.route('**/v1/customer/booking-requests?*',route=>{
  const cursor=new URL(route.request().url()).searchParams.get('cursor')||'first';
  return route.fulfill({json:{
   items:[{id:cursor,state:'offered',expires_at:'2020-01-01T10:00:00Z',quote:{business_name:cursor}}],
   next_cursor:cursor==='first'?'second':'third'
  }});
 });
 await page.goto('/wallet/');
 const region=page.getByRole('region',{name:'درخواست‌ها و پیشنهادهای نوبت'});
 const older=region.getByRole('button',{name:'درخواست‌های قدیمی‌تر'});
 await expect(region.getByText('نیاز به بررسی مهلت پیشنهاد')).toBeVisible();
 await older.click();
 await expect(region.getByText('second')).toBeVisible();
 await older.click();
 await expect(region.getByText('third')).toBeVisible();
 await expect(older).toHaveCount(0);
 await region.getByRole('button',{name:'صفحهٔ قبلی'}).click();
 await expect(region.getByText('second')).toBeVisible();
 await region.getByRole('button',{name:'درخواست‌های تازه'}).click();
 await expect(region.getByText('first')).toBeVisible();
 expect(f.commands).toEqual([]);
});
