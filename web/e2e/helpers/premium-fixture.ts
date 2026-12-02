import { expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { resolve, extname } from 'node:path';

// All records below are synthetic test data, never production defaults.
const date = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Tehran' }).format(new Date());
const services = [
  { id: 'hair', name: 'کوتاهی مو و استایل', price_rial: '3000000', duration_minutes: 30, deposit_percent: 20, archived: false },
  { id: 'beard', name: 'اصلاح و فرم‌دهی ریش', price_rial: '1000000', duration_minutes: 15, deposit_percent: 0, archived: false },
];
export const workspace = { id: 'premium-fixture', username: 'arad', version: 1, published: true, document: {
  name: 'آرایشگاه آراد', owner_name: 'آراد رحیمی', bio: 'کوتاهی و استایل مو، با توجه به سلیقهٔ تو.', address: 'تهران، خیابان ولیعصر، پلاک ۱۲', neighborhood: 'تهران، یوسف‌آباد',
  services, week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: day === 5 ? [] : [{ start: '09:00', end: '19:00' }] })), exceptions: [],
} };
const posts = Array.from({ length: 6 }, (_, index) => ({ id: 'post' + index, media_id: 'photo' + index, kind: 'post', caption: ['کوتاهی و استایل', 'جزئیات اصلاح', 'فضای آرایشگاه'][index % 3], archived: false, version: 1, created_at: date + 'T10:00:00Z' }));
const appointments = ['confirmed', 'in_progress', 'completed'].map((status, index) => ({ id: 'apt_' + index, client_id: 'client' + index, client_name: ['علی رضایی', 'رضا احمدی', 'امیر کریمی'][index], service_id: 'hair', service_name: services[0].name, starts_at: date + `T${10 + index}:00:00+03:30`, ends_at: date + `T${10 + index}:30:00+03:30`, price_rial: '3000000', status, version: 1 }));
const performance = [6, 8, 5, 9, 2, 7, 3].map((count, index) => {
  const completed = index === 6 ? 1 : count;
  const day = new Date(Date.parse(date + 'T12:00:00Z') - (6 - index) * 86400000);
  return { date: day.toISOString().slice(0, 10), appointments: count, completed, income_rial: String(completed * 3000000) };
});
export async function premiumFixture(page: Page) {
  await page.route('**/*', async route => {
    let path = decodeURIComponent(new URL(route.request().url()).pathname);
    if (path.startsWith('/v1/')) return route.fallback();
    if (/^\/business\/@/.test(path)) path = '/business/';
    const suffix = path.endsWith('/') ? (route.request().headers().rsc ? 'index.txt' : 'index.html') : '';
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + path + suffix);
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/x-component', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
  await page.route('**/v1/**', async route => {
    const url = new URL(route.request().url()), path = url.pathname;
    const send = (json: unknown) => route.fulfill({ json });
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path.includes('/public/media/') || path.includes('/provider/media/')) return route.fulfill({ body: await readFile('public/images/' + ['cut-fade', 'cut-classic', 'shop'][(Number(path.at(-1)) || 0) % 3] + '.svg'), contentType: 'image/svg+xml' });
    if (path.endsWith('/profile')) return send({ id: 'identity-fixture', realm: path.includes('/provider/') ? 'provider' : 'customer', name: 'آراد رحیمی', phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: true });
    if (path.endsWith('/workspace') || path === '/v1/public/businesses/arad') return send(workspace);
    if (path === '/v1/public/businesses') return send([workspace]);
    if (path.endsWith('/content')) return send({ avatar_media_id: 'photo0', version: 1, items: [...posts, { ...posts[0], id: 'story', kind: 'story', caption: 'از نزدیک' }] });
    if (path.endsWith('/notifications')) return send({ items: [], unread_count: 0, next_cursor: '' });
    if (path.endsWith('/availability')) return send({ date: url.searchParams.get('date'), duration_minutes: 30, slots: [{ start: '10:00', end: '10:30' }, { start: '11:00', end: '11:30' }, { start: '14:30', end: '15:00' }] });
    if (path.endsWith('/calendar/range') || path === '/v1/public/businesses/arad/calendar') {
      const start = url.searchParams.get('from') || date, end = url.searchParams.get('to') || date;
      const days = [];
      for (let day = start; day <= end && days.length < 42; day = new Date(Date.parse(day + 'T12:00:00Z') + 86400000).toISOString().slice(0, 10)) days.push({ date: day, spans: [{ start: '00:00', end: '09:00', state: 'closed' }, { start: '09:00', end: '19:00', state: 'free' }, { start: '19:00', end: '24:00', state: 'closed' }], appointments: path.includes('/provider/') && day === date ? appointments : [] });
      return send({ days });
    }
    if (path.endsWith('/home')) return send({ date, generated_at: new Date().toISOString(), calendar: { date, appointments, free: [{ start: '14:00', end: '19:00' }] }, stats: { clients: 3, completed: 1, in_progress: 1, income_rial: '3000000', profile_views: 16 }, summary: { total: 3, remaining: 2, completed: 1, cancelled: 0, scheduled_rial: '9000000', outstanding_rial: '0', working_minutes: 600, booked_minutes: 90, free_minutes: 300, online_bookings: 1 }, week: performance, revision: '1' });
    if (path.endsWith('/clients')) return send({ items: [{ id: 'client1', name: 'علی رضایی', phone: '+989121234567', version: 1, archived: false }], next_cursor: '' });
    if (path.endsWith('/wallet')) return send({ available_rial: '5000000', held_rial: '0', transactions: [], payments: [], outgoing: [], kyc: { state: 'unverified' }, payments_enabled: false, refunds_enabled: false, payouts_enabled: false, kyc_enabled: false });
    if (path.endsWith('/campaigns')) return send({ available: 100, reserved: 0, price_rial: '10000', enabled: false, items: [] });
    if (path.endsWith('/templates')) return send([]);
    if (path.endsWith('/bookings')) return send({items:[]});
    if (path.endsWith('/offers')) return send({items:[],history:[],notifications:[],preferences:{birthday:'',notifications:true,measurements:false},next_cursor:''});
    if (path.endsWith('/reports')) return send({ from: date, to: date, generated_at: new Date().toISOString(), summary: { appointments: 3, completed: 1, cancelled: 0, recorded_receipts_rial: '3000000', online_receipts_rial: '0', offline_receipts_rial: '3000000', completed_outstanding_rial: '0', scheduled_value_rial: '9000000', online_bookings: 1, manual_bookings: 2, scheduled_minutes: 90 }, completed_clients: 1, new_clients: 1, returning_clients: 0, services: [], days: [] });
    return send({ items: [], next_cursor: '' });
  });
}
export async function settled(page: Page) {
  await expect(page.locator('main')).toBeVisible();
  await expect(page.getByRole('heading',{name:'این صفحه باز نشد',exact:true})).toHaveCount(0);
  await expect(page.locator('.loading-skeleton')).toHaveCount(0);
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
}
