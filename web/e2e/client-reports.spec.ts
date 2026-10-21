import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import type { BusinessReport, ClientDetail, ClientHistoryItem } from '../lib/api/client-records';

const client = { id: 'cli_00000000000000000000000001', name: 'سامان آزمون', phone: '+989121234567', version: 1, archived: false };
const totals = { appointments: 3, completed: 2, cancelled: 1, online_bookings: 1, manual_bookings: 2, scheduled_minutes: 90, scheduled_value_rial: '6000000', recorded_receipts_rial: '1900000', online_receipts_rial: '100000', offline_receipts_rial: '1800000', completed_outstanding_rial: '1100000' };
const first: ClientHistoryItem = { id: 'apt_history1', client_id: client.id, client_name: client.name, service_id: 'service', service_name: 'کوتاهی', price_rial: '1000000', starts_at: '2026-09-01T09:00:00+03:30', ends_at: '2026-09-01T09:30:00+03:30', status: 'completed', version: 1, online_rial: '0', offline_rial: '700000', collected_rial: '700000', payment_mode: 'manual' };

async function fixture(page: Page, options: { archived?: boolean; failHistory?: boolean; failReport?: boolean } = {}) {
  if (process.env.PLAYWRIGHT_EXPORT === '1') {
    await page.route('**/*', async route => {
      const path = new URL(route.request().url()).pathname;
      if (path.startsWith('/v1/')) return route.fallback();
      const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out', '.' + path + (path.endsWith('/') ? 'index.html' : ''));
      if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out') + '/')) return route.abort();
      const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/plain', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
      try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
      catch { await route.fulfill({ status: 404, body: '' }); }
    });
  }
  const detail: ClientDetail = { client: { ...client, archived: options.archived ?? false }, private_note: 'یادداشت خصوصی قدیمی', note_version: 1, profile: { email: '', alternate_phone: '', company: '', address: '', birthday: '', description: '' }, created_at: null, updated_at: null, activity: [], activity_truncated: false, last_visit: first.starts_at, next_visit: null, completed_appointments: 1, recorded_receipts_rial: '700000' };
  const writes: { key: string; version: string; body: unknown }[] = [], reportQueries: URLSearchParams[] = [];
  let historyFailed = false, reportFailed = false;
  await page.route('**/v1/**', async route => {
    const request = route.request(), url = new URL(request.url()), path = url.pathname;
    const send = (json: unknown, status = 200) => route.fulfill({ json, status });
    // Fixture for the implemented client-offers contract.
    if(path.startsWith('/v1/provider/clients/')&&path.endsWith('/offers'))return route.fulfill({json:{items:[],history:[],notifications:[],preferences:{birthday:'',notifications:true,measurements:false},next_cursor:''}});
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path.endsWith('/profile')) return send({ id: 'provider-crm', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'csrf', memberships: [], test_mode: true });
    if (path.endsWith('/workspace')) return send({ id: 'biz-crm', username: 'crm_fixture', version: 1, published: false, document: { name: 'دفتر آزمون', services: [{ id: 'service', name: 'کوتاهی', price_rial: '1000000', duration_minutes: 30, deposit_percent: 0, archived: false }], week: [], exceptions: [] } });
    if (path.endsWith('/clients/'+client.id+'/offers')) return send({ items: [], history: [], notifications: [], preferences: {birthday:'',notifications:false,measurements:false}, next_cursor: '' });
    if (path.endsWith('/clients/' + client.id + '/note')) {
      writes.push({ key: request.headers()['idempotency-key'], version: request.headers()['if-match'], body: request.postDataJSON() });
      if (writes.length === 1) { detail.private_note = request.postDataJSON().private_note; detail.note_version = 2; return route.abort('failed'); }
      return send({ id: client.id, note_version: 2 });
    }
    if (path.endsWith('/clients/' + client.id + '/appointments')) {
      if (options.failHistory && !historyFailed) { historyFailed = true; return send({ code: 'test.history', message: 'سوابق موقتاً در دسترس نیست', request_id: 'history' }, 503); }
      return send(url.searchParams.get('cursor') ? { items: [first, { ...first, id: 'apt_history2', status: 'cancelled', collected_rial: '0' }], next_cursor: '' } : { items: [first], next_cursor: 'next-history' });
    }
    if (path.endsWith('/clients/' + client.id)) return send(detail);
    if (path.endsWith('/clients')) return send({ items: [detail.client], next_cursor: '' });
    if (path.endsWith('/reports')) {
      reportQueries.push(url.searchParams);
      if (options.failReport && !reportFailed) { reportFailed = true; return send({ code: 'test.report', message: 'گزارش موقتاً در دسترس نیست', request_id: 'report' }, 503); }
      const from = url.searchParams.get('from')!, to = url.searchParams.get('to')!;
      const report: BusinessReport = { from, to, timezone: 'Asia/Tehran', basis: 'appointment_start_date', generated_at: '2026-10-18T12:00:00Z', summary: totals, completed_clients: 2, new_clients: 1, returning_clients: 1, days: [{ date: from, ...totals }], services: [{ id: 'service', name: 'کوتاهی', completed_selections: 2 }], services_truncated: false };
      return send(report);
    }
    return send({ items: [], unread_count: 0, next_cursor: '' });
  });
  return { writes, reportQueries };
}

test('private note survives unknown save using exact command and history stays paged', async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 844 }); const f = await fixture(page);
  await page.goto('/provider/clients/'); await page.getByRole('button', { name: 'پرونده ' + client.name }).click();
  const dialog = page.getByRole('dialog'); await expect(dialog.getByLabel('یادداشت خصوصی', { exact: true })).toHaveValue('یادداشت خصوصی قدیمی');
  await page.screenshot({ path: info.outputPath('client-detail-top-390.png') });
  await expect(dialog.getByRole('link', { name: 'نوبت بعدی', exact: true })).toHaveAttribute('href', '/provider/calendar/?book=1&client=' + client.id);
  await dialog.getByLabel('یادداشت خصوصی', { exact: true }).fill('یادداشت تازه فقط برای آرایشگر'); await dialog.getByRole('button', { name: 'ذخیرهٔ یادداشت' }).click();
  await expect(dialog.getByRole('button', { name: 'بررسی همان درخواست ذخیره' })).toBeVisible(); await expect(dialog.getByLabel('یادداشت خصوصی', { exact: true })).toBeDisabled();
  await dialog.getByRole('button', { name: 'بررسی همان درخواست ذخیره' }).click(); await expect(dialog.getByText('یادداشت ذخیره شد.', { exact: true })).toBeVisible();
  expect(f.writes).toHaveLength(2); expect(f.writes[0]).toEqual(f.writes[1]); expect(f.writes[0].version).toBe('"1"');
  await dialog.getByRole('button', { name: 'نوبت‌های بیشتر' }).click(); await expect(dialog.locator('.client-history-list article')).toHaveCount(2); await expect(dialog.getByText('لغوشده', { exact: true })).toBeVisible();
  const storage = await page.evaluate(() => JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } })); expect(storage).not.toContain('یادداشت');
  expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBeTruthy(); await page.screenshot({ path: info.outputPath('client-detail-390.png') });
  await page.keyboard.press('Escape'); await expect(dialog).toHaveCount(0); await expect(page.getByRole('button', { name: 'پرونده ' + client.name })).toBeFocused();
});

test('archived client keeps private history and history error is retryable', async ({ page }) => {
  await fixture(page, { archived: true, failHistory: true }); await page.goto('/provider/clients/'); await page.getByLabel('نمایش بایگانی').check(); await page.getByRole('button', { name: 'پرونده ' + client.name }).click();
  const dialog = page.getByRole('dialog'); await expect(dialog.getByText('سوابق موقتاً در دسترس نیست')).toBeVisible(); await expect(dialog.getByRole('link', { name: 'نوبت بعدی', exact: true })).toHaveCount(0);
  await expect(dialog.getByText('هنوز نوبت تأییدشده‌ای برای این مشتری ثبت نشده است.')).toHaveCount(0); await dialog.getByRole('button', { name: /تلاش دوباره|دوباره تلاش|تلاش مجدد/ }).click(); await expect(dialog.locator('.client-history-list article')).toHaveCount(1);
});

test('reports explain truthful money, use30/90day ranges and recover errors at320px', async ({ page }, info) => {
  await page.setViewportSize({ width: 320, height: 800 }); const f = await fixture(page, { failReport: true });
  await page.goto('/provider/reports/'); await expect(page.getByText('گزارش موقتاً در دسترس نیست')).toBeVisible(); await expect(page.locator('.report-metrics')).toHaveCount(0);
  await page.getByRole('button', { name: /تلاش دوباره|دوباره تلاش|تلاش مجدد/ }).click(); await expect(page.locator('.report-metrics')).toBeVisible();
  await expect(page.getByText(/این گزارش جریان نقدی یا سود کسب‌وکار نیست/)).toBeVisible(); await expect(page.locator('.report-metrics').getByText('۱۹۰٬۰۰۰ تومان', { exact: true })).toBeVisible();
  const span = (q: URLSearchParams) => (Date.parse(q.get('to')!) - Date.parse(q.get('from')!)) / 86400000 + 1;
  expect(span(f.reportQueries[0])).toBe(30); await page.getByRole('button', { name: '۹۰ روز اخیر' }).click(); await expect.poll(() => span(f.reportQueries.at(-1)!)).toBe(90);
  await expect(page.locator('.report-metrics')).toBeVisible(); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBeTruthy(); await page.screenshot({ path: info.outputPath('reports-320.png') });
  const downloadPending = page.waitForEvent('download'); await page.getByRole('button', { name: 'دریافت CSV روزانه' }).click(); const download = await downloadPending;
  const csv = await readFile((await download.path())!, 'utf8'); expect(csv).toContain('"recorded_receipts_rial"'); expect(csv).toContain('"1900000"'); expect(csv).toContain('"Asia/Tehran"'); expect(csv).not.toContain(client.name); expect(csv).not.toContain(client.phone); expect(csv).not.toContain('private_note');
});
