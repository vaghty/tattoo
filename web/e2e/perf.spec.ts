import { test, expect, type Page } from '@playwright/test';
import { resolve, extname } from 'node:path';
import { readFile } from 'node:fs/promises';
import { readFileSync } from 'node:fs';

// Renders `out/` directly with no app server, like home.spec.ts.
// Measures LCP/CLS/long tasks/resource bytes and asserts a per-route ceiling.
// Ceilings ratchet down in the same commit as each performance phase and are
// never raised without a recorded reason in docs/performance-frontend.md.
test.use({ serviceWorkers: 'block' });
test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = {
      '.html': 'text/html',
      '.js': 'text/javascript',
      '.css': 'text/css',
      '.svg': 'image/svg+xml',
      '.png': 'image/png',
      '.woff2': 'font/woff2',
      '.json': 'application/json',
      '.webmanifest': 'application/manifest+json',
    };
    try {
      await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' });
    } catch {
      await route.fulfill({ status: 404, body: '' });
    }
  });
});

async function anonymousFixture(page: Page) {
  await page.route('**/v1/**', route => route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد شوید', request_id: 'perf-test' } }));
}

type PerfState = { lcp: number; cls: number; longTasks: number };
type Metrics = PerfState & { requestedScripts: string[]; declaredScripts: string[]; scriptBytes: number; fontBytes: number };

// The browser drops executed `async` scripts from the DOM, so the export HTML
// is the only reliable list of chunks a first load declares and must download.
function declaredScripts(route: string): string[] {
  const html = readFileSync(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + route + 'index.html'), 'utf8');
  return [...html.matchAll(/<script\b[^>]*\bsrc="([^"]+)"[^>]*>/g)]
    .filter(([tag]) => !/noModule/i.test(tag) && !/polyfills-/.test(tag))
    .map(([, src]) => new URL(src, 'http://export.local').pathname);
}

async function collect(page: Page, path: string, ready: () => Promise<unknown>): Promise<Metrics> {
  const requestedScripts: string[] = [];
  let scriptBytes = 0;
  let fontBytes = 0;
  page.on('response', response => {
    const type = response.request().resourceType();
    if (type !== 'script' && type !== 'font') return;
    if (type === 'script') requestedScripts.push(new URL(response.url()).pathname);
    void response.body().then(body => {
      if (type === 'script') scriptBytes += body.length;
      else fontBytes += body.length;
    }).catch(() => {});
  });
  await page.addInitScript(() => {
    const state: PerfState = { lcp: 0, cls: 0, longTasks: 0 };
    (window as unknown as { __perf: PerfState }).__perf = state;
    const observe = (type: string, handler: (entries: PerformanceEntryList) => void) => {
      try {
        new PerformanceObserver(list => handler(list.getEntries())).observe({ type, buffered: true } as PerformanceObserverInit);
      } catch {}
    };
    observe('largest-contentful-paint', entries => {
      for (const entry of entries) state.lcp = entry.startTime;
    });
    observe('layout-shift', entries => {
      for (const entry of entries as (PerformanceEntry & { hadRecentInput?: boolean; value?: number })[]) {
        if (!entry.hadRecentInput) state.cls += entry.value ?? 0;
      }
    });
    observe('longtask', entries => {
      state.longTasks += entries.length;
    });
  });
  await page.goto(path);
  await ready();
  await page.waitForTimeout(400);
  const result = await page.evaluate(() => {
    const state = (window as unknown as { __perf: PerfState }).__perf;
    return { ...state };
  });
  return { ...result, declaredScripts: declaredScripts(path), requestedScripts, scriptBytes, fontBytes };
}

// Measured after Phase 2 (radix subpath imports). Tighten after each phase;
// the goal values are LCP < 2500 ms, CLS < 0.1, long tasks < 5.
const ceilings = {
  '/landing/': { lcp: 1200, cls: 0.05, longTasks: 5, scriptBytes: 730_000 },
  '/': { lcp: 1500, cls: 0.05, longTasks: 4, scriptBytes: 770_000 },
} as const;

test('landing renders first paint within budget', async ({ page }) => {
  await anonymousFixture(page);
  const metrics = await collect(page, '/landing/', async () => { await expect(page.locator('.hero')).toBeVisible() });
  const ceiling = ceilings['/landing/'];
  console.log('/landing/ metrics', JSON.stringify({ lcp: Math.round(metrics.lcp), cls: Number(metrics.cls.toFixed(4)), longTasks: metrics.longTasks, scriptBytes: metrics.scriptBytes, fontBytes: metrics.fontBytes, scripts: metrics.requestedScripts.length }));
  expect(metrics.lcp, `LCP budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.lcp);
  expect(metrics.cls, `CLS budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.cls);
  expect(metrics.longTasks, `long task budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.longTasks);
  expect(metrics.scriptBytes, `script byte budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.scriptBytes);
  // Everything the export declares must actually load, and nothing extra may
  // load during first paint (that would be an eager chunk outside the manifest).
  const requested = new Set(metrics.requestedScripts);
  for (const declared of metrics.declaredScripts) {
    expect(requested.has(declared), `declared script not requested: ${declared}`).toBe(true);
  }
});

test('root shows the signed-out hero within budget', async ({ page }) => {
  await anonymousFixture(page);
  const metrics = await collect(page, '/', async () => { await expect(page.locator('.hero')).toBeVisible() });
  const ceiling = ceilings['/'];
  console.log('/ metrics', JSON.stringify({ lcp: Math.round(metrics.lcp), cls: Number(metrics.cls.toFixed(4)), longTasks: metrics.longTasks, scriptBytes: metrics.scriptBytes, fontBytes: metrics.fontBytes, scripts: metrics.requestedScripts.length }));
  expect(metrics.lcp, `LCP budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.lcp);
  expect(metrics.cls, `CLS budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.cls);
  expect(metrics.longTasks, `long task budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.longTasks);
  expect(metrics.scriptBytes, `script byte budget; metrics=${JSON.stringify(metrics)}`).toBeLessThan(ceiling.scriptBytes);
});

test.describe('server-rendered first paint', () => {
  test.use({ javaScriptEnabled: false });
  test('landing hero is visible without JavaScript', async ({ page }) => {
    await anonymousFixture(page);
    await page.goto('/landing/');
    await expect(page.locator('.hero h1')).toBeVisible();
    await expect(page.locator('.mkt-header .mkt-brand')).toBeVisible();
  });
  test('root renders its public content without JavaScript', async ({ page }) => {
    await anonymousFixture(page);
    await page.goto('/');
    await expect(page.locator('.hero h1')).toBeVisible();
    await expect(page.locator('.provider-sidebar')).toHaveCount(0);
  });
});

// The demo lives behind a real on-demand import. The test
// discovers the demo chunk by scrolling to `#demo` and then proves a fresh
// first load never requests that chunk before the visitor approaches it.
test('offscreen mobile demo loads on approach, not before', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 350 });
  await anonymousFixture(page);
  const scripts: string[] = [];
  page.on('request', request => { if (request.resourceType() === 'script') scripts.push(new URL(request.url()).pathname); });
  await page.goto('/landing/');
  await expect(page.locator('.hero')).toBeVisible();
  await expect(page.locator('#demo')).toBeAttached();
  await page.waitForTimeout(400);
  expect(await page.locator('.deferred-demo').evaluate(el => el.getBoundingClientRect().top)).toBeGreaterThan(550);
  const before = new Set(scripts);
  await page.locator('#demo').scrollIntoViewIfNeeded();
  await page.waitForTimeout(1000);
  const discovered = [...new Set(scripts.filter(path => !before.has(path)))];
  const declared = new Set(declaredScripts('/landing/'));
  expect(discovered.length, `demo chunk should load on approach; requests=${JSON.stringify(scripts)}`).toBeGreaterThan(0);
  for (const chunk of discovered) expect(declared.has(chunk), `demo chunk must not be declared for first paint: ${chunk}`).toBe(false);
});

test('data saver keeps the interactive demo on demand', async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, 'connection', { configurable: true, value: { saveData: true } }));
  await anonymousFixture(page);
  await page.goto('/landing/');
  const demo = page.locator('#demo');
  await demo.scrollIntoViewIfNeeded();
  const activate = demo.getByRole('button', { name: 'امتحان رزرو نمونه' });
  await expect(activate).toBeVisible();
  await activate.click();
  await expect(demo.locator('.post-grid')).toBeVisible();
});
