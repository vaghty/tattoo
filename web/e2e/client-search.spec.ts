import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import { addDays } from '../components/calendar/model';

const far = { id: 'cli_99999999999999999999999999', name: 'فرهاد آزمون', phone: '+989159999999', version: 1, archived: false };
const archived = { ...far, id: 'cli_88888888888888888888888888', name: 'فرهاد بایگانی', phone: '+989159999998', archived: true };
const alternate = { ...far, id: 'cli_77777777777777777777777777', name: 'رضا آزمون', phone: '+989159999997' };

async function fixture(page: Page, hydration: 'normal' | 'fail-once' | 'missing' | 'archived' = 'normal') {
  if (process.env.PLAYWRIGHT_EXPORT === '1') {
    await page.route('**/*', async route => {
      const path = new URL(route.request().url()).pathname;
      if (path.startsWith('/v1/')) return route.fallback();
      const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + path + (path.endsWith('/') ? 'index.html' : ''));
      if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
      const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/plain', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
      try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
      catch { await route.fulfill({ status: 404, body: '' }); }
    });
  }
  const first = Array.from({ length: 50 }, (_, i) => ({ ...far, id: 'cli_' + String(i).padStart(26, '0'), name: 'مشتری ' + i, phone: '+98912000' + String(i).padStart(5, '0') }));
  const reads: URLSearchParams[] = [], writes: { key?: string; body: Record<string, unknown> }[] = [];
  let releaseSlow = () => {}, slowRequested = false, failure = true, hydrationFailed = false, added: typeof far | null = null;
  const slow = new Promise<void>(resolve => { releaseSlow = resolve; });
  await page.route('**/v1/**', async route => {
    const request = route.request(), url = new URL(request.url()), path = url.pathname;
    const send = (json: unknown, status = 200) => route.fulfill({ json, status });
    // Fixture for the implemented client-offers contract.
    if(path.startsWith('/v1/provider/clients/')&&path.endsWith('/offers'))return route.fulfill({json:{items:[],history:[],notifications:[],preferences:{birthday:'',notifications:true,measurements:false},next_cursor:''}});
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path.endsWith('/profile')) return send({ id: 'provider-search', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'csrf', memberships: [], test_mode: true });
    if (path.endsWith('/workspace')) return send({ id: 'biz-search', username: 'search_fixture', version: 1, published: true, document: { name: 'آرایشگاه آزمون', services: [{ id: 'service', name: 'کوتاهی', price_rial: '1000000', duration_minutes: 30, deposit_percent: 0, archived: false }], week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '09:00', end: '18:00' }] })), exceptions: [] } });
    if (path.endsWith('/calendar/range')) {
      const from = url.searchParams.get('from')!, to = url.searchParams.get('to')!, days = [];
      for (let d = from; d <= to; d = addDays(d, 1)) days.push({ date: d, spans: [{ start: '00:00', end: '09:00', state: 'closed' }, { start: '09:00', end: '18:00', state: 'free' }, { start: '18:00', end: '24:00', state: 'closed' }], appointments: [] });
      return send({ days });
    }
    if (path.endsWith('/clients') && request.method() === 'POST') {
      writes.push({ key: request.headers()['idempotency-key'], body: request.postDataJSON() });
      added ??= { ...far, id: 'cli_66666666666666666666666666', name: String(writes[0].body.name) };
      if (writes.length === 1) return route.abort('failed');
      return send({ id: added.id });
    }
    if (path.endsWith('/clients')) {
      reads.push(url.searchParams);
      const q = url.searchParams.get('q') ?? '', filter = url.searchParams.get('archived'), id = url.searchParams.get('client_id');
      if (id) {
        if (hydration === 'fail-once' && !hydrationFailed) { hydrationFailed = true; return send({ code: 'test.hydration', message: 'خواندن مشتری انتخاب‌شده موقتاً انجام نشد', request_id: 'selection-fixture' }, 503); }
        const candidates = hydration === 'missing' ? [] : hydration === 'archived' ? [archived] : [far, alternate, archived];
        return send({ items: candidates.filter(c => c.id === id && (filter !== 'active' || !c.archived)), next_cursor: '' });
      }
      if (q === 'کند') {
        slowRequested = true; await slow;
        try { return await send({ items: [{ ...alternate, name: 'نتیجهٔ قدیمی' }], next_cursor: '' }); } catch { return; }
      }
      if (q === 'خطا' && failure) { failure = false; return send({ code: 'test.search', message: 'جست‌وجو موقتاً در دسترس نیست', request_id: 'search-fixture' }, 503); }
      let items = q === 'فرهاد' || q === '09159999999' ? [far, archived] : q === 'رضا' ? [alternate] : q ? [] : added ? [added, ...first.slice(1)] : first;
      if (filter === 'active') items = items.filter(c => !c.archived);
      if (!q && url.searchParams.get('cursor')) return send({ items: [first[49], far], next_cursor: '' });
      return send({ items, next_cursor: q ? '' : 'fixture-next-page' });
    }
    return send({ items: [], unread_count: 0, next_cursor: '' });
  });
  return { reads, writes, releaseSlow, slowRequested: () => slowRequested };
}

test('server search finds a client beyond loaded pages, scopes archive and recovers empty/errors', async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const f = await fixture(page); await page.goto('/provider/clients/');
  await expect(page.locator('.client-list article')).toHaveCount(50);
  const search = page.getByRole('searchbox');
  await search.fill('فرهاد'); await expect(page.getByRole('heading', { name: far.name, exact: true })).toBeVisible();
  expect(f.reads.at(-1)?.get('q')).toBe('فرهاد'); expect(f.reads.at(-1)?.get('archived')).toBe('active');
  await expect(page.getByRole('heading', { name: /فرهاد بایگانی/ })).toHaveCount(0);
  await page.getByLabel('نمایش بایگانی').check(); await expect(page.getByRole('heading', { name: /فرهاد بایگانی/ })).toBeVisible();
  expect(f.reads.at(-1)?.get('archived')).toBe('all');
  await page.getByLabel('نمایش بایگانی').uncheck();
  await search.fill('۰۹۱۵۹۹۹۹۹۹۹'); await expect(page.getByRole('heading', { name: far.name, exact: true })).toBeVisible();
  await expect(search).toHaveValue('۰۹۱۵۹۹۹۹۹۹۹');
  expect(f.reads.at(-1)?.get('q')).toBe('09159999999');
  await page.screenshot({ path: info.outputPath('client-full-phone-390.png'), fullPage: true });
  await search.fill('0915'); await expect(page.getByRole('status').filter({ hasText: 'مشتری‌ای با این جست‌وجو' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'اولین مشتری را ثبت کن' })).toHaveCount(0);
  await search.fill('خطا'); await expect(page.getByRole('main').getByRole('alert')).toContainText('جست‌وجو موقتاً');
  await expect(page.getByRole('status').filter({ hasText: 'مشتری‌ای با این جست‌وجو' })).toHaveCount(0);
  await page.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.getByRole('status').filter({ hasText: 'مشتری‌ای با این جست‌وجو' })).toBeVisible();
  await search.clear(); await expect(page.locator('.client-list article')).toHaveCount(50);
  await page.getByRole('button', { name: 'مشتری‌های بیشتر', exact: true }).click();
  await expect(page.locator('.client-list article')).toHaveCount(51);
});

test('rapid query changes ignore a late response and client shortcut hydrates the remote picker', async ({ page }) => {
  const f = await fixture(page); await page.goto('/provider/clients/');
  const search = page.getByRole('searchbox');
  await search.fill('کند'); await expect.poll(f.slowRequested).toBe(true);
  await expect(page.locator('.client-list article')).toHaveCount(0);
  await search.fill('فرهاد'); await expect(page.getByRole('heading', { name: far.name, exact: true })).toBeVisible();
  f.releaseSlow(); await expect(page.getByRole('heading', { name: 'نتیجهٔ قدیمی', exact: true })).toHaveCount(0);
  await page.getByRole('link', { name: 'نوبت', exact: true }).click();
  const dialog = page.getByRole('dialog'), picker = dialog.getByRole('combobox', { name: 'مشتری', exact: true });
  await expect(picker).toHaveValue(far.id);
  expect(f.reads.some(q => q.get('client_id') === far.id && q.get('archived') === 'active')).toBe(true);
  await dialog.getByLabel('جست‌وجوی مشتری').fill('رضا');
  await expect(picker.getByRole('option', { name: new RegExp(alternate.name) })).toHaveCount(1);
  await expect(picker).toHaveValue(far.id); // selected client survives unrelated search
  await picker.selectOption(alternate.id); await expect(picker).toHaveValue(alternate.id);
});

test('selected-ID hydration failure survives search and retries the same off-page client', async ({ page }) => {
  const f = await fixture(page, 'fail-once');
  await page.goto('/provider/calendar/?book=1&client=' + far.id);
  const dialog = page.getByRole('dialog'), picker = dialog.getByRole('combobox', { name: 'مشتری', exact: true });
  const failure = dialog.getByRole('alert').filter({ hasText: 'خواندن مشتری انتخاب‌شده موقتاً انجام نشد' });
  await expect(failure).toBeVisible();
  await expect(picker.getByRole('option', { name: /^مشتری 0 —/ })).toHaveCount(1);
  await expect(failure).toBeVisible();
  await expect(dialog.getByText('در حال خواندن مشتری انتخاب‌شده…', { exact: true })).toHaveCount(0);
  await dialog.getByLabel('جست‌وجوی مشتری').fill('رضا');
  await expect(picker.getByRole('option', { name: new RegExp(alternate.name) })).toHaveCount(1);
  await expect(failure).toBeVisible();
  await failure.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(failure).toHaveCount(0);
  await expect(picker.getByRole('option', { name: new RegExp(far.name) })).toHaveCount(1);
  await expect(picker).toHaveValue(far.id);
  const selectedReads = f.reads.filter(q => q.has('client_id'));
  expect(selectedReads).toHaveLength(2);
  expect(selectedReads.map(q => q.get('client_id'))).toEqual([far.id, far.id]);
  expect(selectedReads.every(q => !q.has('q') && !q.has('cursor') && q.get('archived') === 'active')).toBe(true);
});

for (const hydration of ['missing', 'archived'] as const) {
  test(`${hydration} selected client remains unavailable after unrelated search succeeds`, async ({ page }) => {
    await fixture(page, hydration);
    const id = hydration === 'archived' ? archived.id : far.id;
    await page.goto('/provider/calendar/?book=1&client=' + id);
    const dialog = page.getByRole('dialog'), picker = dialog.getByRole('combobox', { name: 'مشتری', exact: true });
    const unavailable = dialog.getByRole('alert').filter({ hasText: 'این مشتری برای نوبت تازه در دسترس نیست' });
    await expect(unavailable).toBeVisible();
    await dialog.getByLabel('جست‌وجوی مشتری').fill('رضا');
    await expect(picker.getByRole('option', { name: new RegExp(alternate.name) })).toHaveCount(1);
    await expect(unavailable).toBeVisible();
    await expect(picker.getByRole('option', { name: new RegExp(hydration === 'archived' ? archived.name : far.name) })).toHaveCount(0);
    await picker.selectOption(alternate.id);
    await expect(unavailable).toHaveCount(0);
    await expect(picker).toHaveValue(alternate.id);
  });
}

test('lazy client editor keeps dirty form and the exact unknown command', async ({ page }) => {
  const f = await fixture(page); await page.goto('/provider/clients/');
  await page.getByRole('button', { name: 'افزودن مشتری', exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('نام مشتری', { exact: true }).fill('مشتری تازهٔ آزمون');
  page.once('dialog', d => d.dismiss()); await page.keyboard.press('Escape');
  await expect(dialog.getByLabel('نام مشتری', { exact: true })).toHaveValue('مشتری تازهٔ آزمون');
  await dialog.getByLabel('شمارهٔ مشتری').fill('09159999999');
  await dialog.getByRole('button', { name: 'ذخیرهٔ مشتری', exact: true }).click();
  await expect(dialog.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست', exact: true })).toBeVisible();
  await page.keyboard.press('Escape'); await expect(dialog).toBeVisible();
  await expect(dialog.getByLabel('شمارهٔ مشتری')).toBeDisabled();
  await dialog.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست', exact: true }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('heading', { name: 'مشتری تازهٔ آزمون', exact: true })).toBeVisible();
  expect(f.writes).toHaveLength(2); expect(f.writes[0].key).toBeTruthy();
  expect(f.writes[0]).toEqual(f.writes[1]);
});
