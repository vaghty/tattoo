import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { resolve, extname } from 'node:path';

// Deliberately synthetic API data. No server, vendor, private data or live booking.
test.use({ serviceWorkers: 'block' });
const date = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Tehran' }).format(new Date());
const services = [
  { id: 'hair', name: 'کوتاهی مو و استایل', price_rial: '3000000', duration_minutes: 30, deposit_percent: 20, archived: false },
  { id: 'beard', name: 'اصلاح و فرم‌دهی ریش', price_rial: '1000000', duration_minutes: 15, deposit_percent: 0, archived: false },
];
const workspace = { id: 'premium-fixture', username: 'arad', version: 1, published: true, document: {
  name: 'آرایشگاه آراد', owner_name: 'آراد رحیمی', bio: 'کوتاهی و استایل مو، با توجه به سلیقهٔ تو.', address: 'تهران، خیابان ولیعصر، پلاک ۱۲', neighborhood: 'تهران، یوسف‌آباد',
  services, week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: day === 5 ? [] : [{ start: '09:00', end: '19:00' }] })), exceptions: [],
} };
const posts = Array.from({ length: 6 }, (_, index) => ({ id: 'post' + index, media_id: 'photo' + index, kind: 'post', caption: ['کوتاهی و استایل', 'جزئیات اصلاح', 'فضای آرایشگاه'][index % 3], archived: false, version: 1, created_at: date + 'T10:00:00Z' }));
const appointments = ['confirmed', 'in_progress', 'completed'].map((status, index) => ({ id: 'apt_' + index, client_id: 'client' + index, client_name: ['علی رضایی', 'رضا احمدی', 'امیر کریمی'][index], service_id: 'hair', service_name: services[0].name, starts_at: date + `T${10 + index}:00:00+03:30`, ends_at: date + `T${10 + index}:30:00+03:30`, price_rial: '3000000', status, version: 1 }));
async function fixture(page: Page) {
  await page.route('**/*', async route => {
    let path = decodeURIComponent(new URL(route.request().url()).pathname);
    if (path.startsWith('/v1/')) return route.fallback();
    if (/^\/business\/@/.test(path)) path = '/business/';
    const file = resolve('out', '.' + path + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve('out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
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
    if (path.endsWith('/home')) return send({ date, generated_at: new Date().toISOString(), calendar: { date, appointments, free: [{ start: '14:00', end: '19:00' }] }, stats: { clients: 3, completed: 1, in_progress: 1, income_rial: '3000000' }, summary: { total: 3, remaining: 2, completed: 1, cancelled: 0, scheduled_rial: '9000000', outstanding_rial: '0', working_minutes: 600, booked_minutes: 90, free_minutes: 300, online_bookings: 1 }, week: [], revision: '1' });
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
async function settled(page: Page) {
  await expect(page.locator('main')).toBeVisible();
  await expect(page.locator('.loading-skeleton')).toHaveCount(0);
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
}
for (const width of [320, 360, 390, 430, 768, 1280]) for (const colorScheme of ['light', 'dark'] as const) {
  test(`premium surfaces ${width}px ${colorScheme}`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 844 });
    await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
    await fixture(page);
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    for (const [name, path] of [['profile', '/business/@arad'], ['discover', '/discover/'], ['services', '/booking/?business=arad'], ['today', '/'], ['calendar', '/provider/calendar/'], ['clients', '/provider/clients/']] as const) {
      await page.goto(path);
      await settled(page);
      await expect(page.locator('html')).toHaveAttribute('data-theme', colorScheme);
      await page.screenshot({ path: info.outputPath(`${name}-${width}-${colorScheme}.png`), fullPage: true, animations: 'disabled' });
      if (name === 'services') {
        await page.getByRole('checkbox').first().check();
        await expect(page.locator('.booking-service.selected')).toHaveCount(1);
        await page.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
        await expect(page.getByRole('button', { name: /10:00/ })).toBeVisible();
        await settled(page);
        await page.screenshot({ path: info.outputPath(`slots-${width}-${colorScheme}.png`), fullPage: true, animations: 'disabled' });
      }
    }
    expect(errors).toEqual([]);
  });
}
for (const colorScheme of ['light', 'dark'] as const) test(`secondary surfaces ${colorScheme}`, async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
  await fixture(page);
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  for (const path of ['/provider/services/', '/provider/hours/', '/provider/profile/', '/provider/setup/', '/provider/account/', '/provider/reports/', '/provider/money/', '/provider/campaigns/', '/provider/offers/', '/account/', '/offers/', '/wallet/', '/payment/', '/unsubscribe/', '/landing/', '/pricing/', '/help/', '/terms/', '/privacy/']) {
    await page.goto(path); await settled(page);
    await page.screenshot({ path: info.outputPath(path.replaceAll('/', '-') + colorScheme + '.png'), fullPage: true, animations: 'disabled' });
  }
  expect(errors).toEqual([]);
});
test('theme persists, search survives history and the media viewer restores focus', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 }); await fixture(page);
  await page.goto('/discover/'); await settled(page);
  await page.getByRole('button', { name: 'استفاده از ظاهر تیره' }).click();
  await page.getByLabel('شهر و محله').fill('یوسف‌آباد');
  await page.getByRole('button', { name: 'جست‌وجو', exact: true }).click();
  await expect(page).toHaveURL(/neighborhood=/);
  await page.locator('.discovery-list a').first().click();
  await expect(page.getByRole('heading', { name: 'آرایشگاه آراد', exact: true })).toBeVisible();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
  const post = page.locator('.business-gallery>button').first();
  await post.click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await page.keyboard.press('ArrowLeft');
  await expect(page.locator('.business-viewer-caption')).toContainText('جزئیات اصلاح');
  await page.keyboard.press('Escape');
  await expect(post).toBeFocused();
  await post.click();
  await page.goBack();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await expect(page).toHaveURL(/\/business\/@arad$/);
  await page.goBack();
  await expect(page.getByLabel('شهر و محله')).toHaveValue('یوسف‌آباد');
});

test('provider tabs restore their own scroll and offline chrome fits the viewport', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 640 }); await fixture(page);
  await page.goto('/provider/services/'); await settled(page);
  const area = page.locator('.provider-content');
  await area.evaluate(el => { const space=document.createElement('div');space.style.height='1600px';el.append(space);el.scrollTop=500; });
  await expect.poll(() => area.evaluate(el => el.scrollTop)).toBe(500);
  await page.getByRole('link', { name: 'مشتری‌ها', exact: true }).click(); await settled(page);
  await page.goBack(); await settled(page);
  // More rows arriving later must not erase the saved position.
  await page.locator('.provider-content').evaluate(el => { const space=document.createElement('div');space.style.height='1600px';el.append(space); });
  await expect.poll(() => page.locator('.provider-content').evaluate(el => el.scrollTop)).toBe(500);
  await page.evaluate(() => { Object.defineProperty(navigator,'onLine',{ configurable:true,value:false });dispatchEvent(new Event('offline')); });
  await expect(page.locator('.connection-banner')).toBeVisible();
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollHeight <= innerHeight+1)).toBe(true);
});

test('search failure labels previous results and retries the requested neighborhood', async ({ page }) => {
  await fixture(page); await page.goto('/discover/'); await settled(page);
  const queries: string[] = [];
  await page.route('**/v1/public/businesses?*', route => {
    queries.push(new URL(route.request().url()).searchParams.get('neighborhood') || '');
    return queries.length === 1 ? route.fulfill({ status:503,json:{code:'fixture.offline',message:'جست‌وجو دریافت نشد'} }) : route.fulfill({ json:[workspace] });
  });
  await page.getByLabel('شهر و محله').fill('محلهٔ تازه');
  await page.getByRole('button', { name: 'جست‌وجو', exact:true }).click();
  await expect(page.locator('.discover-refresh-note')).toBeVisible();
  await page.locator('.request-state').getByRole('button', { name:'تلاش دوباره' }).click();
  await expect(page.locator('.discover-refresh-note')).toHaveCount(0);
  expect(queries).toEqual(['محلهٔ تازه','محلهٔ تازه']);
});
test('small-height sheets retain a keyboard focus trap and guarded drag dismissal', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 540 }); await fixture(page);
  await page.goto('/provider/clients/'); await settled(page);
  await page.getByRole('button', { name: /مشتری تازه|مشتری جدید|افزودن مشتری/ }).first().click();
  const dialog = page.getByRole('dialog'); await expect(dialog).toBeVisible();
  await dialog.getByRole('button', { name: 'بستن پنجره', exact: true }).focus();
  await page.keyboard.press('Shift+Tab');
  expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
  const handle = dialog.locator('.sheet-handle'), box = await handle.boundingBox();
  await page.mouse.move(box!.x + box!.width / 2, box!.y + box!.height / 2);
  await page.mouse.down(); await page.mouse.move(box!.x + box!.width / 2, box!.y + 140, { steps: 8 }); await page.mouse.up();
  await expect(dialog).toHaveCount(0);
  await page.getByRole('button', { name: 'افزودن مشتری', exact: true }).click();
  await page.getByLabel('نام مشتری', { exact: true }).fill('پیش‌نویس محفوظ');
  page.once('dialog', prompt => prompt.dismiss());
  const dirtyHandle = await dialog.locator('.sheet-handle').boundingBox();
  await page.mouse.move(dirtyHandle!.x + dirtyHandle!.width / 2, dirtyHandle!.y + 15);
  await page.mouse.down(); await page.mouse.move(dirtyHandle!.x + dirtyHandle!.width / 2, dirtyHandle!.y + 140, { steps: 8 }); await page.mouse.up();
  await expect(dialog).toBeVisible();
  await expect(page.getByLabel('نام مشتری', { exact: true })).toHaveValue('پیش‌نویس محفوظ');
  page.once('dialog', prompt => prompt.accept());
  await dialog.getByRole('button', { name: 'بستن', exact: true }).click();
  await expect(dialog).toHaveCount(0);
});
test('offline banner is explicit and appearance has accessible contrast', async ({ page }) => {
  await fixture(page); await page.goto('/discover/'); await settled(page);
  await page.evaluate(() => { Object.defineProperty(navigator, 'onLine', { configurable: true, value: false }); window.dispatchEvent(new Event('offline')); });
  await expect(page.locator('.connection-banner')).toContainText('برای ذخیره به اینترنت نیاز داری');
  for (const theme of ['light', 'dark']) {
    await page.evaluate(theme => { document.documentElement.dataset.theme = theme; }, theme);
    const palette = await page.evaluate(() => {
      const style = getComputedStyle(document.documentElement);
      return ['--background', '--foreground', '--card', '--muted-foreground', '--primary', '--primary-foreground'].map(key => style.getPropertyValue(key).trim());
    });
    const luminance = (hex: string) => {
      const normalized = hex.length === 4 ? '#' + [...hex.slice(1)].map(char => char + char).join('') : hex;
      const rgb = normalized.slice(1).match(/.{1,2}/g)!.map(part => parseInt(part, 16) / 255).map(value => value <= .04045 ? value / 12.92 : ((value + .055) / 1.055) ** 2.4);
      return rgb[0] * .2126 + rgb[1] * .7152 + rgb[2] * .0722;
    };
    const ratio = (a: string, b: string) => (Math.max(luminance(a), luminance(b)) + .05) / (Math.min(luminance(a), luminance(b)) + .05);
    expect(ratio(palette[0], palette[1])).toBeGreaterThanOrEqual(4.5);
    expect(ratio(palette[2], palette[3])).toBeGreaterThanOrEqual(4.5);
    expect(ratio(palette[4], palette[5])).toBeGreaterThanOrEqual(4.5);
  }
});

for (const colorScheme of ['light', 'dark'] as const) test(`offline document ${colorScheme} is branded and honest`, async ({ page }, info) => {
  await fixture(page); await page.emulateMedia({ colorScheme }); await page.setViewportSize({ width: 320, height: 640 });
  await page.goto('/offline.html');
  await expect(page.locator('html')).toHaveAttribute('data-theme', colorScheme);
  await expect(page.locator('main')).toContainText('وضعیت همان پرداخت را بررسی کن');
  await expect(page.locator('main .brand svg')).toBeVisible();
  await page.evaluate(() => dispatchEvent(new Event('online')));
  await expect(page.getByRole('status')).toContainText('برای دریافت وضعیت تازه');
  await settled(page);
  await page.screenshot({ path: info.outputPath('offline-' + colorScheme + '.png'), fullPage: true });
});

for (const colorScheme of ['light', 'dark'] as const) test(`entry and recovery surfaces ${colorScheme}`, async ({ page }, info) => {
  await fixture(page); await page.emulateMedia({ colorScheme, reducedMotion:'reduce' }); await page.setViewportSize({ width:320,height:640 });
  await page.route('**/v1/provider/profile', route => route.fulfill({ status:401,json:{code:'auth.session_expired',message:'وارد شوید'} }));
  await page.route('**/v1/provider/auth/otp/request', route => route.fulfill({ json:{challenge_id:'fixture-challenge',test_mode:true,resend_at:new Date(Date.now()+60000).toISOString(),expires_at:new Date(Date.now()+120000).toISOString()} }));
  await page.goto('/login/'); await expect(page.getByLabel('شمارهٔ موبایل')).toBeVisible(); await settled(page);
  await page.screenshot({ path:info.outputPath('login-'+colorScheme+'.png'),fullPage:true });
  await page.getByLabel('شمارهٔ موبایل').fill('09120000000');
  await page.getByRole('button',{name:'دریافت کد ورود'}).click();
  await expect(page.getByLabel('کد شش‌رقمی')).toBeFocused();
  await page.screenshot({ path:info.outputPath('otp-'+colorScheme+'.png'),fullPage:true });
  await page.route('**/missing-page/', async route => route.fulfill({status:404,body:await readFile(resolve('out/404.html')),contentType:'text/html'}));
  await page.goto('/missing-page/'); await settled(page);
  await page.screenshot({path:info.outputPath('404-'+colorScheme+'.png'),fullPage:true});
  await page.route('**/v1/public/businesses/arad', route => route.fulfill({status:503,json:{code:'fixture.unavailable',message:'صفحه موقتاً در دسترس نیست'}}));
  await page.goto('/business/@arad'); await expect(page.locator('.request-state')).toBeVisible(); await settled(page);
  await expect(page.getByRole('link',{name:'دیدن آرایشگاه‌ها',exact:true})).toBeVisible();
  await page.screenshot({path:info.outputPath('profile-error-'+colorScheme+'.png'),fullPage:true});
});
