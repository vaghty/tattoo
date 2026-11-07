import { test, expect } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import { addDays } from '../components/calendar/model';
import { today } from '../lib/format';

for (const entry of ['/', '/provider/calendar/']) {
test(`refunded cancellation notice opens history without occupying the calendar from ${entry}`, async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const date = addDays(today(), 1);
  const href = `/provider/calendar/?date=${date}&appointment=cancelled-paid`;
  const appointment = {
    id: 'cancelled-paid', client_id: 'client', client_name: 'علی رضایی',
    service_id: 'service', service_name: 'کوتاهی مو', price_rial: '3000000',
    starts_at: `${date}T10:00:00+03:30`, ends_at: `${date}T10:30:00+03:30`,
    status: 'cancelled', version: 3, services: [], customer_booking: true,
    payment_mode: 'wallet', online_rial: '0', offline_rial: '0',
  };
  const workspace = {
    id: 'business', username: 'barber_test', version: 1, published: true,
    document: {
      name: 'آرایشگاه آزمون', services: [{ id: 'service', name: 'کوتاهی مو', price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false }],
      week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '09:00', end: '18:00' }] })), exceptions: [],
    },
  };
  if (process.env.PLAYWRIGHT_EXPORT === '1') {
    await page.route('**/*', async route => {
      const path = new URL(route.request().url()).pathname;
      if (path.startsWith('/v1/')) return route.fallback();
      const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + path + (path.endsWith('/') ? 'index.html' : ''));
      if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
      const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.txt': 'text/plain' };
      try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
      catch { await route.fulfill({ status: 404, body: '' }); }
    });
  }
  const writes: string[] = [];
  await page.route('**/v1/**', async route => {
    const request = route.request(), url = new URL(request.url()), path = url.pathname;
    const send = (json: unknown) => route.fulfill({ json });
    if (request.method() !== 'GET') writes.push(path);
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path.endsWith('/profile')) return send({ id: 'provider', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'csrf', memberships: [], test_mode: true });
    if (path.endsWith('/workspace')) return send(workspace);
    if (path.endsWith('/home')) return send({
      workspace, date: today(), generated_at: new Date().toISOString(),
      calendar: { date: today(), appointments: [], free: [] },
      stats: { clients: 0, completed: 0, in_progress: 0, income_rial: '0', profile_views: 0 },
      summary: { total: 0, remaining: 0, completed: 0, cancelled: 0, scheduled_rial: '0', outstanding_rial: '0', working_minutes: 540, booked_minutes: 0, free_minutes: 540, online_bookings: 0 },
      week: [], revision: 'cancelled',
    });
    if (path.endsWith('/notifications/read')) return send({ unread_count: 0 });
    if (path.endsWith('/notifications')) return send({ items: [{ id: '1', kind: 'appointment.cancelled', title: 'نوبت لغو شد', body: 'برای دیدن جزئیات، نوبت را باز کنید.', href, created_at: new Date().toISOString(), read_at: null }], unread_count: 1, next_cursor: '' });
    if (path.endsWith('/calendar/range')) {
      const from = url.searchParams.get('from')!, to = url.searchParams.get('to')!, days = [];
      for (let d = from; d <= to; d = addDays(d, 1)) days.push({ date: d, spans: [{ start: '00:00', end: '09:00', state: 'closed' }, { start: '09:00', end: '18:00', state: 'free' }, { start: '18:00', end: '24:00', state: 'closed' }], appointments: d === date ? [appointment] : [] });
      return send({ days });
    }
    return send({ items: [], next_cursor: '' });
  });
  await page.goto(entry);
  await page.getByRole('button', { name: /اعلان‌ها/ }).click();
  await page.getByRole('button', { name: /نوبت لغو شد/ }).click();
  await expect(page).toHaveURL(new RegExp(`appointment=cancelled-paid`));
  const detail = page.getByRole('dialog');
  await expect(detail).toContainText('علی رضایی');
  await expect(detail).toContainText('لغو شده');
  await expect(detail).not.toContainText('پیش رو');
  for (const name of ['جابجایی', 'لغو نوبت', 'شروع خدمت', 'درخواست پرداخت مانده', 'ثبت دریافت حضوری']) {
    await expect(detail.getByRole('button', { name, exact: true })).toHaveCount(0);
  }
  await page.screenshot({ path: info.outputPath('cancelled-paid-detail-390.png'), fullPage: true });
  await page.keyboard.press('Escape');
  await expect(detail).toHaveCount(0);
  await expect(page.locator('.schedule-appointment')).toHaveCount(0);
  await expect(page.locator('button.schedule-span.free').first()).toBeVisible();
  expect(writes).toEqual(['/v1/provider/notifications/read']);
});
}
