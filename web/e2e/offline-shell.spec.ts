import { test, expect, type Page } from '@playwright/test';
import { createServer } from 'node:http';
import { extname, resolve } from 'node:path';
import { readFile } from 'node:fs/promises';
import { once } from 'node:events';

test.use({ serviceWorkers: 'allow', viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

const types: Record<string, string> = {
  '.html':'text/html; charset=utf-8', '.txt':'text/plain; charset=utf-8',
  '.js':'text/javascript', '.css':'text/css', '.svg':'image/svg+xml', '.png':'image/png',
  '.woff2':'font/woff2', '.avif':'image/avif', '.webp':'image/webp', '.webmanifest':'application/manifest+json',
};
const exportRoot = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out');
// Public static export only, independent of the app server and private data.
// No live service or credentials enter this fixture.
async function exportFixture() {
  const script = await readFile(resolve(exportRoot, 'sw.js'), 'utf8');
  const found = script.match(/^const BUILD = (\{[^\n]*\});$/m);
  if (!found) throw new Error('Run the export build before the offline shell tests.');
  const build: { revision: string; entries: Record<string, [string, number]> } = JSON.parse(found[1]);
  const revision = 'e2e-next-release';
  let modified = false, reachable = true, origin = '';
  const requests: { method: string; path: string; cookie: string; destination: string }[] = [];
  const server = createServer((request, response) => {
    void (async () => {
      const url = new URL(request.url || '/', origin);
      const path = url.pathname;
      requests.push({ path, method: request.method || 'GET', cookie: request.headers.cookie || '',
        destination: String(request.headers['sec-fetch-dest'] || '') });
      if (!reachable) { request.socket.destroy(); return; }
      if (path === '/v1/ready') {
        response.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' }).end('{"status":"ready"}');
        return;
      }
      if (path.startsWith('/v1/')) {
        response.writeHead(401, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' }).end('{"code":"auth.session_expired"}');
        return;
      }
      const filename = resolve(exportRoot, '.' + path + (path.endsWith('/') ? 'index.html' : ''));
      if (!filename.startsWith(exportRoot + '/')) { response.writeHead(404).end(); return; }
      let bytes: Buffer;
      try {
        bytes = path === '/sw.js' ? Buffer.from(modified ? script.replace(build.revision, revision) : script) : await readFile(filename);
      } catch {
        response.writeHead(404).end(); return;
      }
      if (extname(filename) === '.html') {
        // Match the Go apex origin's inert shell context, then verify the SW
        // recognizes it without treating injected account data as portable.
        const site = JSON.stringify({ apex_origin: origin, request_origin: origin, tenant_base_domain: '127.0.0.1', tenant: false });
        bytes = Buffer.from(bytes.toString().replace('</head>', '<script id="vaghty-site" type="application/json">' + site + '</script></head>'));
      }
      response.writeHead(200, { 'Content-Type': types[extname(filename)] || 'application/octet-stream',
        'Cache-Control': path.startsWith('/_next/static/') ? 'public, max-age=31536000, immutable' : 'no-store' });
      response.end(request.method === 'HEAD' ? undefined : bytes);
    })().catch(() => response.destroy());
  });
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const address = server.address();
  if (!address || typeof address === 'string') throw new Error('Test fixture did not bind.');
  origin = 'http://127.0.0.1:' + address.port;
  return { origin, requests, max: Object.keys(build.entries).length, revision: build.revision, next: revision,
    bump: () => { modified = true; }, disconnect: () => { reachable = false; server.closeAllConnections(); },
    reconnect: () => { reachable = true; }, close: () => { server.closeAllConnections(); server.close(); } };
}
const cacheContents = async (page: Page): Promise<Record<string, string[]>> => page.evaluate(async () => {
  const names = await caches.keys();
  return Object.fromEntries(await Promise.all(names.map(async name => [name,
    (await (await caches.open(name)).keys()).map(request => new URL(request.url).pathname)])));
});
const active = (page: Page) => expect.poll(() =>
  page.evaluate(() => Boolean(navigator.serviceWorker.controller))).toBe(true);

test('loads the Persian app shell and client navigation offline, never stores API or payment', async ({ page, context, browserName }) => {
  const fixture = await exportFixture();
  const apiStatus = () => page.evaluate(() =>
    fetch('/v1/ready', { cache: 'no-store' }).then(response => response.status, () => 'network-error'));
  try {
    await context.addCookies([{ name: 'fixture-private', value: 'probe-only', url: fixture.origin }]);
    await page.goto(fixture.origin + '/landing/');
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await active(page);
    const name = 'vaghty-shell-' + fixture.revision;
    await expect.poll(async () => (await cacheContents(page))[name]?.length, { timeout: 55_000 }).toBe(fixture.max);
    const stored = (await cacheContents(page))[name];
    expect(stored).toEqual(expect.arrayContaining(['/provider/calendar/', '/provider/calendar/index.txt', '/discover/', '/booking/']));
    expect(stored.some(path => path.startsWith('/v1/') || path.startsWith('/payment/') || path.startsWith('/unsubscribe/'))).toBe(false);
    expect(fixture.requests.filter(r => r.path === '/provider/calendar/' && r.destination !== 'document')
      .map(r => r.cookie)).toEqual(['']);
    expect(await apiStatus()).toBe(200);
    fixture.disconnect();
    // Playwright's pinned WebKit rejects even literal worker responses under
    // context offline emulation (microsoft/playwright#42775). Real socket
    // failure remains enabled for all engines, and the uncached API must fail.
    const emulateOffline = browserName !== 'webkit';
    if (emulateOffline) await context.setOffline(true);
    expect(await apiStatus()).toBe('network-error');
    await page.getByRole('link', { name: 'پیدا کردن آرایشگاه', exact: true }).click();
    await expect(page).toHaveURL(fixture.origin + '/discover/');
    await expect(page.getByRole('heading', { level: 1, name: 'کشف' })).toBeVisible();
    await page.evaluate(() => { document.documentElement.dataset.fixtureNavigation = 'same-document'; });
    await page.getByRole('link', { name: 'حساب من', exact: true }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'حساب من' })).toBeVisible();
    await expect(page.locator('html')).toHaveAttribute('data-fixture-navigation', 'same-document');
    // Keep the poster on screen until an explicit tap. With the normal
    // observer, scrolling to the button can replace it before the click.
    // Apply this only to new documents after the cache is fully warmed.
    await page.addInitScript(() => {
      Object.defineProperty(navigator, 'connection', {
        configurable: true, value: { saveData: true },
      });
    });
    const cachedLanding = await page.goto(fixture.origin + '/landing/');
    expect(await cachedLanding?.headerValue('x-vaghty-shell')).toBe(fixture.revision);
    await expect(page.locator('html')).toHaveAttribute('data-offline-runtime', '');
    await page.getByRole('button', { name: 'امتحان رزرو نمونه' }).tap();
    await expect(page.getByRole('button', { name: 'رزرو نوبت نمونه' })).toBeVisible();
    const response = await page.goto(fixture.origin + '/help/');
    expect(await response?.headerValue('x-vaghty-shell')).toBe(fixture.revision);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    expect(await apiStatus()).toBe('network-error');
    await page.goto(fixture.origin + '/payment/?id=unavailable');
    await expect(page.getByRole('heading', { name: /تا اتصال دوباره/ })).toBeVisible();
    const afterOutage = (await cacheContents(page))[name];
    expect(afterOutage.some(path => path.startsWith('/v1/') || path.startsWith('/payment/') || path.startsWith('/unsubscribe/'))).toBe(false);
    // The fallback retries the original GET on reconnect. Let it finish before navigating
    // elsewhere, and prove that the private destination came back from the network.
    const paymentPath = fixture.origin + '/payment/?id=unavailable';
    const resumed = page.waitForResponse(response => response.url() === paymentPath &&
      response.request().isNavigationRequest() && response.request().method() === 'GET');
    fixture.reconnect();
    if (emulateOffline) await context.setOffline(false);
    const payment = await resumed;
    expect(payment.ok()).toBe(true);
    expect(await payment.headerValue('x-vaghty-shell')).toBeNull();
    await expect(page.getByRole('heading', { level: 1, name: 'وضعیت پرداخت' })).toBeVisible();
    expect(fixture.requests.some(request => request.method !== 'GET' && request.method !== 'HEAD')).toBe(false);
    const restored = await page.goto(fixture.origin + '/help/');
    expect(restored?.ok()).toBe(true);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    expect(await apiStatus()).toBe(200);
  } finally { fixture.close(); }
});

test('allows an open draft to survive a new deploy; new shell activates after closing the old tab', async ({ page, context }) => {
  const fixture = await exportFixture();
  try {
    await page.goto(fixture.origin + '/help/');
    await active(page);
    await page.evaluate(() => {
      const input = document.createElement('input');
      localStorage.setItem('vaghty-public-directory-1',JSON.stringify({
        schema:2,at:Date.now()-86401000,cards:['salon','tattoo'].map(kind=>({
          kind,username:kind,name:'expired-'+kind,services:0,preview:null
        }))
      }));
      input.id = 'fixture-draft';
      input.value = 'ویرایش ذخیره‌نشده';
      document.body.append(input);
    });
    fixture.bump();
    await page.evaluate(async () => {
      const registration = await navigator.serviceWorker.getRegistration();
      await registration?.update();
    });
    await expect(page.locator('#app-update-status')).toContainText('نسخهٔ تازه آماده است');
    await expect(page.locator('#fixture-draft')).toHaveValue('ویرایش ذخیره‌نشده');
    expect(await page.evaluate(async () => Boolean((await navigator.serviceWorker.getRegistration())?.waiting))).toBe(true);
    const nextPage = await context.newPage();
    await page.close();
    // Give the browser a task to retire the final controlled document before
    // it dispatches the first navigation in the reopened window.
    await nextPage.waitForTimeout(1000);
    await nextPage.goto(fixture.origin + '/help/');
    await active(nextPage);
    await expect.poll(async () => Object.keys(await cacheContents(nextPage)), { timeout: 14_000 })
      .toEqual(['vaghty-shell-' + fixture.next]);
    await expect(nextPage.getByRole('heading', { level: 1 })).toBeVisible();
    // The new worker must serve Discovery offline without resurrecting old directory entries.
    await expect.poll(async()=>(await cacheContents(nextPage))['vaghty-shell-'+fixture.next]?.length,{timeout:55_000}).toBe(fixture.max);
    expect(await nextPage.evaluate(()=>localStorage.getItem('vaghty-public-directory-1'))).toContain('expired-tattoo');
    fixture.disconnect();
    await context.setOffline(true);
    await nextPage.goto(fixture.origin+'/discover/');
    await expect(nextPage.getByRole('searchbox')).toBeVisible();
    await expect.poll(()=>nextPage.evaluate(()=>localStorage.getItem('vaghty-public-directory-1'))).toBeNull();
    await expect(nextPage.getByText(/expired-(tattoo|salon)/)).toHaveCount(0);
    await expect(nextPage.locator('.discover-card')).toHaveCount(0);
  } finally { fixture.close(); }
});

test('does not warm unvisited paths for a data-saver browser', async ({ page }) => {
  const fixture = await exportFixture();
  try {
    await page.addInitScript(() => Object.defineProperty(navigator, 'connection', {
      value: { saveData: true, effectiveType: '4g' }, configurable: true,
    }));
    await page.goto(fixture.origin + '/landing/');
    await active(page);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    // Allow the same idle warm interval as the normal mobile branch above.
    await page.waitForTimeout(3600);
    const contents = (await cacheContents(page))['vaghty-shell-' + fixture.revision];
    expect(contents).toContain('/offline.html');
    expect(contents).not.toContain('/provider/calendar/');
    expect(fixture.requests.filter(r => r.path === '/provider/calendar/')).toEqual([]);
  } finally { fixture.close(); }
});

type WarmHandoffFixture = {
  pendingDelays: () => number[];
  fire: (delay: number) => void;
  counts: () => { current: number; waiting: number };
  offer: () => void;
  finishCurrent: () => void;
};
declare global { interface Window { fixtureWarm: WarmHandoffFixture } }

test('warms the waiting release after a finishing old-worker batch without overlap', async ({ page }) => {
  const fixture = await exportFixture();
  try {
    await page.addInitScript(() => {
      // Only this isolated runtime document uses controlled timers/worker
      // objects. Messages still travel over the browser's real MessageChannel.
      const timers = new Map<number, { delay: number; run: () => void }>();
      let timerId = 0;
      Object.defineProperty(window, 'setTimeout', {
        configurable: true, value: (handler: TimerHandler, delay = 0) => {
          if (typeof handler !== 'function') throw new Error('Expected a callback');
          timers.set(++timerId, { delay, run: () => { handler(); } });
          return timerId;
        },
      });
      Object.defineProperty(window, 'clearTimeout', {
        configurable: true, value: (id?: number) => { if (id !== undefined) timers.delete(id); },
      });
      Object.defineProperty(navigator, 'connection', {
        configurable: true, value: new EventTarget(),
      });
      const calls = { current: 0, waiting: 0 };
      let oldReply: MessagePort | undefined;
      const batch = { remaining: 0, failed: false };
      const current = {
        postMessage(message: { type: string }, [reply]: MessagePort[]) {
          if (message.type !== 'vaghty-shell-warm') throw new Error('Unexpected message');
          calls.current++;
          oldReply = reply;
        },
      };
      const waiting = Object.assign(new EventTarget(), {
        postMessage(message: { type: string }, [reply]: MessagePort[]) {
          if (message.type !== 'vaghty-shell-warm') throw new Error('Unexpected message');
          calls.waiting++;
          reply.postMessage(batch);
          reply.close();
        },
      });
      const registration = Object.assign(new EventTarget(), {
        waiting: null as typeof waiting | null, installing: null, update: async () => {},
      });
      Object.defineProperty(navigator, 'serviceWorker', {
        configurable: true,
        value: Object.assign(new EventTarget(), { controller: current, register: async () => registration }),
      });
      window.fixtureWarm = {
        pendingDelays: () => [...timers.values()].map(timer => timer.delay),
        fire: delay => {
          const timer = [...timers].find(([, value]) => value.delay === delay);
          if (!timer) throw new Error('No fixture timer for ' + delay);
          timers.delete(timer[0]);
          timer[1].run();
        },
        counts: () => calls,
        offer: () => {
          registration.waiting = waiting;
          registration.dispatchEvent(new Event('updatefound'));
        },
        finishCurrent: () => {
          if (!oldReply) throw new Error('No old worker batch');
          oldReply.postMessage(batch);
          oldReply.close();
        },
      };
    });
    const isolated = fixture.origin + '/warm-handoff/';
    await page.route(isolated, route => route.fulfill({
      contentType: 'text/html; charset=utf-8',
      body: '<!doctype html><html lang="fa" dir="rtl"><head><meta charset="utf-8"></head><body><script src="/offline-runtime.js"></script></body></html>',
    }));
    const delays = () => page.evaluate(() => window.fixtureWarm.pendingDelays());
    const counts = () => page.evaluate(() => window.fixtureWarm.counts());
    const fire = (delay: number) => page.evaluate(value => window.fixtureWarm.fire(value), delay);
    await page.goto(isolated);
    await expect.poll(delays).toEqual([2200]);
    await fire(2200);
    await expect.poll(counts).toEqual({ current: 1, waiting: 0 });
    await page.evaluate(() => window.fixtureWarm.offer());
    await expect(page.locator('#app-update-status')).toContainText('نسخهٔ تازه آماده است');
    await fire(1800);
    expect(await counts()).toEqual({ current: 1, waiting: 0 });
    expect(await delays()).toEqual([32000]);
    await page.evaluate(() => window.fixtureWarm.finishCurrent());
    await expect.poll(async () => (await delays()).includes(32000)).toBe(false);
    expect(await delays(), 'Waiting release warm after old batch settled').toEqual([1800]);
    await fire(1800);
    await expect.poll(counts).toEqual({ current: 1, waiting: 1 });
    await expect.poll(delays).toEqual([]);
    await page.evaluate(() => window.dispatchEvent(new Event('online')));
    await fire(1800);
    expect(await counts()).toEqual({ current: 1, waiting: 1 });
  } finally { fixture.close(); }
});
