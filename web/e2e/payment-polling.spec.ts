import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

async function fixture(page: Page) {
  test.skip(process.env.PLAYWRIGHT_EXPORT !== '1', 'Export-only intercepted APIs.');
  await page.clock.install();
  const sockets: string[] = [];
  page.on('websocket', socket => { const url = new URL(socket.url()); if (url.pathname.startsWith('/v1/')) sockets.push(url.pathname); });
  const state = { payment: 'ready', errors: 0, delay: false, reads: 0, delayProfile: false, profileReads: 0, profileCompletions: 0 };
  page.on('requestfinished', request => {
    if (request.method() === 'GET' && new URL(request.url()).pathname === '/v1/customer/profile') state.profileCompletions++;
  });
  let release = () => {};
  const held = new Promise<void>(done => { release = done; });
  let releaseProfile = () => {};
  const heldProfile = new Promise<void>(done => { releaseProfile = done; });
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path === '/v1/customer/profile') { state.profileReads++; if(state.delayProfile) await heldProfile; return route.fulfill({ json: { id: 'poll_customer', realm: 'customer', name: 'مشتری نمونه', phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: true } }); }
    if (path === '/v1/customer/payments/poll_payment') {
      const number = ++state.reads;
      const delayed = state.delay;
      if (delayed) await held;
      try {
        if (number <= state.errors) return await route.fulfill({ status: 503, json: { code: 'payment.unavailable', message: 'خطای موقت ' + number, request_id: 'fixture' } });
        return await route.fulfill({ json: { id: 'poll_payment', purpose: 'wallet', amount_rial: '500000', state: state.payment, booking_id: '', redirect_url: 'https://bank.example/poll', created_at: '2026-10-17T06:00:00Z' } });
      } catch (error) { if (!delayed) throw error; }
      return;
    }
    throw new Error('Unexpected fixture API: ' + path);
  });
  return { state, release, releaseProfile, sockets };
}

async function blockOriginProbe(page: Page) {
  // A false navigator flag is only a hint; a real simulated outage also fails
  // the same-origin HEAD probe. Keep the payment stub counting attempted reads.
  await page.route('**/logo.svg', route =>
    route.request().method() === 'HEAD' ? route.abort('internetdisconnected') : route.fallback(),
  );
}

async function open(page: Page, ready = true) {
  await page.goto('/payment/?id=poll_payment');
  if (ready) await expect(page.locator('.money-payment .money-amount')).toBeVisible();
  await page.clock.pauseAt(await page.evaluate(() => Date.now() + 500));
}

for (const status of ['paid', 'failed']) {
  test(`payment ${status} stops recurring reads`, async ({ page }) => {
    const f = await fixture(page); f.state.payment = status;
    await open(page);
    expect(f.state.reads).toBe(1);
    await page.clock.runFor(120000);
    expect(f.state.reads).toBe(1);
    expect(f.sockets).toEqual([]);
  });
}

test('a delayed payment read never overlaps another poll', async ({ page }) => {
  const f = await fixture(page); f.state.delay = true;
  await open(page, false);
  await expect.poll(() => f.state.reads).toBe(1);
  await page.clock.runFor(10000);
  expect(f.state.reads).toBe(1);
  f.release();
  await expect(page.locator('.money-payment .money-amount')).toBeVisible();
  await page.clock.runFor(4000);
  await expect.poll(() => f.state.reads).toBe(2);
});

test('payment read errors back off to a bounded delay then stop at a terminal result', async ({ page }) => {
  const f = await fixture(page); f.state.errors = 3; f.state.payment = 'paid';
  await page.goto('/payment/?id=poll_payment');
  const alert = page.locator('.money-payment').getByRole('alert');
  await expect(alert).toContainText('خطای موقت 1');
  await page.clock.pauseAt(await page.evaluate(() => Date.now() + 500));
  await page.clock.runFor(7000);
  expect(f.state.reads).toBe(1);
  await page.clock.runFor(1000);
  await expect(alert).toContainText('خطای موقت 2');
  await page.clock.runFor(15999);
  expect(f.state.reads).toBe(2);
  await page.clock.runFor(1);
  await expect(alert).toContainText('خطای موقت 3');
  await page.clock.runFor(29999);
  expect(f.state.reads).toBe(3);
  await page.clock.runFor(1);
  const panel = page.locator('.money-payment');
  const paid = panel.getByText('پرداخت تأیید شد', { exact: true });
  await expect(paid).toBeVisible();
  await expect(panel.locator('.money-amount')).toBeVisible();
  expect(f.state.reads).toBe(4);
  const startedProfiles = f.state.profileReads;
  const pendingProfiles = () => f.state.profileReads - f.state.profileCompletions;
  await expect.poll(pendingProfiles).toBe(0);
  // Let intercepted network responses settle between clock advances. A
  // single leap can expire an unrelated session refresh before real I/O runs.
  for (let elapsed = 0; elapsed < 120000; elapsed += 5000) {
    await page.clock.runFor(5000);
    await expect.poll(pendingProfiles).toBe(0);
    await expect(paid).toBeVisible();
    expect(f.state.reads).toBe(4);
  }
  await expect.poll(() => f.state.profileCompletions).toBe(startedProfiles + 2);
  expect(f.state.profileReads).toBe(startedProfiles + 2);
  expect(f.state.reads).toBe(4);
});

test('known offline payments pause and revalidate on reconnect', async ({ page }) => {
  const f = await fixture(page);
  await open(page);
  await blockOriginProbe(page);
  await page.evaluate(() => { Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => false }); window.dispatchEvent(new Event('offline')); });
  await page.clock.runFor(60000);
  expect(f.state.reads).toBe(1);
  await page.evaluate(() => { Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }); window.dispatchEvent(new Event('online')); });
  await expect.poll(() => f.state.reads).toBe(2);
  await expect(page.locator('.money-payment .money-amount')).toBeVisible();
});

test('hidden payments pause and resume only after account revalidation', async ({ page }) => {
  const f = await fixture(page);
  await open(page);
  await page.evaluate(() => { Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' }); Object.defineProperty(document, 'hidden', { configurable: true, get: () => true }); document.dispatchEvent(new Event('visibilitychange')); });
  await page.clock.runFor(60000);
  expect(f.state.reads).toBe(1);
  await page.evaluate(() => { Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'visible' }); Object.defineProperty(document, 'hidden', { configurable: true, get: () => false }); document.dispatchEvent(new Event('visibilitychange')); });
  await expect.poll(() => f.state.reads).toBe(2);
  await expect(page.locator('.money-payment .money-amount')).toBeVisible();
});


test('initial offline payment offers recovery without starting a read', async ({ page }, info) => {
  await page.setViewportSize({width:390,height:844});
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => false }));
  const f = await fixture(page);
  await blockOriginProbe(page);
  await open(page, false);
  await expect(page.locator('.money-payment').getByRole('alert')).toContainText('آفلاین هستی');
  await expect(page.locator('.money-payment .money-amount')).not.toBeVisible();
  await expect(page.getByRole('link', { name: /درگاه امن پرداخت/ })).toHaveCount(0);
  await page.screenshot({path:info.outputPath('payment-initial-offline-390.png'),fullPage:true,animations:'disabled'});
  await page.clock.runFor(60000);
  expect(f.state.reads).toBe(0);
  await page.evaluate(() => { Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }); window.dispatchEvent(new Event('online')); });
  await expect(page.locator('.money-payment .money-amount')).toBeVisible();
  expect(f.state.reads).toBe(1);
});

test('explicit payment retry bypasses backoff and cancels the previous timer', async ({ page }) => {
  const f = await fixture(page); f.state.errors = 1; f.state.payment = 'paid';
  await page.goto('/payment/?id=poll_payment');
  const panel = page.locator('.money-payment');
  await expect(panel.getByRole('alert')).toContainText('خطای موقت 1');
  await page.clock.pauseAt(await page.evaluate(() => Date.now() + 500));
  await panel.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(panel.locator('.money-amount')).toBeVisible();
  expect(f.state.reads).toBe(2);
  await page.clock.runFor(120000);
  expect(f.state.reads).toBe(2);
});


for (const mode of ['offline', 'hidden']) {
  test(`an in-flight payment pauses while ${mode} and waits for delayed account validation`, async ({ page }) => {
    const f = await fixture(page); f.state.delay = true;
    await open(page, false);
    await expect.poll(() => f.state.reads).toBe(1);
    if (mode === 'offline') await blockOriginProbe(page);
    await page.evaluate(value => {
      if(value==='offline') { Object.defineProperty(navigator,'onLine',{configurable:true,get:()=>false}); window.dispatchEvent(new Event('offline')); }
      else { Object.defineProperty(document,'visibilityState',{configurable:true,get:()=> 'hidden'}); Object.defineProperty(document,'hidden',{configurable:true,get:()=>true}); document.dispatchEvent(new Event('visibilitychange')); }
    }, mode);
    if (mode === 'offline') {
      await expect(page.locator('.connection-banner')).toBeVisible();
      await expect(page.locator('.money-payment').getByRole('alert')).toContainText('آفلاین هستی');
    }
    await page.clock.runFor(30000);
    expect(f.state.reads).toBe(1);
    f.state.delayProfile = true;
    const profiles = f.state.profileReads;
    await page.evaluate(value => {
      if(value==='offline') { Object.defineProperty(navigator,'onLine',{configurable:true,get:()=>true}); window.dispatchEvent(new Event('online')); }
      else { Object.defineProperty(document,'visibilityState',{configurable:true,get:()=> 'visible'}); Object.defineProperty(document,'hidden',{configurable:true,get:()=>false}); document.dispatchEvent(new Event('visibilitychange')); }
    }, mode);
    await expect.poll(() => f.state.profileReads).toBe(profiles+1);
    f.state.delay = false; f.release();
    try {
      await page.clock.runFor(8000);
      expect(f.state.reads).toBe(1);
      await expect(page.locator('.money-payment .money-amount')).not.toBeVisible();
    } finally { f.releaseProfile(); }
    await expect(page.locator('.money-payment .money-amount')).toBeVisible();
    expect(f.state.reads).toBe(2);
  });
}

test('manual review stops automatic polling and explains safe next step',async({page})=>{
 const f=await fixture(page);f.state.payment='review';await open(page);
 await expect(page.getByText(/نیاز به بررسی پشتیبانی/)).toBeVisible();
 const reads=f.state.reads;await page.clock.fastForward(120000);expect(f.state.reads).toBe(reads);
 await expect(page.getByRole('link',{name:'رفتن به درگاه امن پرداخت'})).toHaveCount(0);
});
