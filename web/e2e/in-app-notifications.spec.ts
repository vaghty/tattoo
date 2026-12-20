import { expect, test, type Page, type WebSocketRoute } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';
import type { Realm } from '../lib/api/client';
import type { Notice } from '../lib/notifications/in-app';

const seeded = (id: string, title: string, kind: string, href: string): Notice =>
  ({ id, title, kind, href, body: 'جزئیات اعلان در صفحهٔ مربوط', created_at: new Date().toISOString(), read_at: null });

async function fixture(page: Page) {
  await premiumFixture(page);
  const items: Record<Realm, Notice[]> = { provider: [], customer: [] };
  const writes: { realm: Realm; ids: string[] }[] = [];
  const reads: Realm[] = [];
  const sockets: { realm: Realm; socket: WebSocketRoute }[] = [];
  await page.routeWebSocket(/\/v1\/(customer|provider)\/notifications\/stream$/, socket => {
    const realm = new URL(socket.url()).pathname.split('/')[2] as Realm;
    sockets.push({ realm, socket });
  });
  await page.route(/\/v1\/(customer|provider)\/notifications(\/read|\?.*)?$/, route => {
    const url = new URL(route.request().url()), realm = url.pathname.split('/')[2] as Realm;
    if (url.pathname.endsWith('/read')) {
      const body = route.request().postDataJSON() as { ids: string[]; all?: boolean };
      writes.push({ realm, ids: body.ids });
      for (const row of items[realm]) if (body.all || body.ids.includes(row.id)) row.read_at = new Date().toISOString();
      return route.fulfill({ json: { unread_count: items[realm].filter(row => !row.read_at).length } });
    }
    reads.push(realm);
    return route.fulfill({ json: {
      items: items[realm].filter(row => url.searchParams.get('unread') !== '1' || !row.read_at),
      unread_count: items[realm].filter(row => !row.read_at).length, next_cursor: '',
    } });
  });
  function hint(realm: Realm) {
    sockets.findLast(entry => entry.realm === realm)?.socket.send(JSON.stringify({ event: 'invalidate' }));
  }
  return { items, writes, reads, sockets, hint };
}

test('provider toast on a small non-home screen follows the comment to its actual thread', async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 320, height: 720 });
  const f = await fixture(page);
  f.items.provider.push(seeded('1', 'اعلان قدیمی صندوق', 'appointment.confirmed', '/'));
  await page.route(/\/v1\/provider\/comments\/cmt_first\/replies\?/, route =>
    route.fulfill({ json: { items: [], count: 0, next_cursor: '' } }));
  await page.goto('/provider/services/');
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' })).toBeVisible();
  await expect.poll(() => f.sockets.map(entry => entry.realm)).toEqual(['provider']);
  const toast = page.getByRole('complementary', { name: 'اعلان‌های تازه' });
  await expect(toast).toHaveCount(0);

  f.items.provider.unshift(seeded('2', 'کامنت تازه برای کسب‌وکار', 'review.comment', '/provider/profile/?review=cmt_first'));
  f.hint('provider'); f.hint('provider'); f.hint('provider');
  const link = toast.getByRole('link', { name: /کامنت تازه برای کسب‌وکار/ });
  await expect(link).toBeVisible();
  await expect(link).toHaveCount(1);
  await expect(toast.getByText('اعلان قدیمی صندوق')).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  if (process.env.VAGHTY_CAPTURE_FIXTURE_TOAST === '1') await page.screenshot({ path: testInfo.outputPath('vaghty-fixture-mobile-toast-320.png') });
  await link.focus();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(/\/provider\/profile\/\?review=cmt_first$/);
  await expect(page.getByRole('dialog', { name: 'گفت‌وگوی نظر' })).toBeVisible();
  await expect(page.getByText('هنوز پاسخی ثبت نشده است.')).toBeVisible();
  await expect.poll(() => f.writes).toContainEqual({ realm: 'provider', ids: ['2'] });
  // The provider stays on one channel across Next route navigation.
  expect(f.sockets.filter(entry => entry.realm === 'provider')).toHaveLength(1);
});

test('customer has its own live inbox, can mute only the toast, and receives a new quote after reenabling', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const f = await fixture(page);
  f.items.provider.push(seeded('1', 'فقط برای کسب‌وکار', 'appointment.confirmed', '/'));
  await page.goto('/account/');
  await expect(page.getByRole('button', { name: 'اعلان‌ها', exact: true })).toBeVisible();
  await expect.poll(() => f.sockets.map(entry => entry.realm)).toEqual(['customer']);
  await expect.poll(() => f.reads).toContain('customer');
  expect(f.reads).not.toContain('provider');
  await page.getByRole('button', { name: 'اعلان‌ها', exact: true }).click();
  const mute = page.getByRole('switch', { name: /نمایش اعلان فوری در برنامه/ });
  await expect(mute).toHaveAttribute('aria-checked', 'true');
  await mute.click();
  await expect(mute).toHaveAttribute('aria-checked', 'false');
  await page.keyboard.press('Escape');
  f.items.customer.unshift(seeded('1', 'زمان نوبت تغییر کرد', 'appointment.rescheduled', '/booking/?realm=customer&id=apt_sample'));
  f.hint('customer');
  const toast = page.getByRole('complementary', { name: 'اعلان‌های تازه' });
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' })).toBeVisible();
  await expect(toast).toHaveCount(0);
  await page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' }).click();
  await expect(page.getByRole('dialog').getByText('زمان نوبت تغییر کرد')).toBeVisible();
  await expect(page.getByText('فقط برای کسب‌وکار')).toHaveCount(0);
  await mute.click();
  await page.keyboard.press('Escape');
  f.items.customer.unshift(seeded('2', 'پیشنهاد سرویس اختصاصی آماده است', 'custom_booking_request.offered', '/booking/?request=breq_sample'));
  f.hint('customer');
  const notice = toast.getByRole('link', { name: /پیشنهاد سرویس اختصاصی آماده است/ });
  await expect(notice).toBeVisible();
  await expect(notice).toHaveAttribute('href', '/booking/?request=breq_sample');
  await expect(toast.getByText('زمان نوبت تغییر کرد')).toHaveCount(0);
  await toast.getByRole('button', { name: /بستن اعلان/ }).click();
  f.hint('customer');
  await expect(toast).toHaveCount(0);
  expect(f.writes).toHaveLength(0); // Dismissing a toast is not reading it.
});

test('after socket loss ordinary HTTPS reconciliation catches up without reopening the app', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.clock.install();
  const f = await fixture(page);
  await page.goto('/account/');
  await expect(page.getByRole('button', { name: 'اعلان‌ها', exact: true })).toBeVisible();
  await expect.poll(() => f.reads).toEqual(['customer']);
  await expect.poll(() => f.sockets.map(entry => entry.realm)).toEqual(['customer']);
  await f.sockets[0].socket.close();
  f.items.customer.push(seeded('1', 'نوبت لغو شد', 'appointment.cancelled', '/booking/?realm=customer&id=apt_test'));
  // SSE is blocked by the export fixture. The 30 s authenticated GET is the
  // fallback; there is no user click or custom event to refresh the inbox.
  await page.clock.fastForward(30100);
  await page.clock.runFor(250);
  const card = page.getByRole('complementary', { name: 'اعلان‌های تازه' });
  await expect(card.getByRole('link', { name: /نوبت لغو شد/ })).toHaveAttribute('href', '/booking/?realm=customer&id=apt_test');
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' })).toBeVisible();
});

async function tabVisibility(page: Page, hidden: boolean) {
  await page.evaluate(value => {
    Object.defineProperty(document, 'hidden', { value, configurable: true });
    document.dispatchEvent(new Event('visibilitychange'));
  }, hidden);
}

test('returning to the same provider recovers the missed event once without replaying older inbox items', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 720 });
  const f = await fixture(page);
  f.items.provider.push(seeded('1', 'اعلان پیش از قطع ارتباط', 'appointment.confirmed', '/'));
  await page.goto('/provider/services/');
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' })).toBeVisible();
  await expect.poll(() => f.sockets.map(entry => entry.realm)).toEqual(['provider']);
  const toast = page.getByRole('complementary', { name: 'اعلان‌های تازه' });
  await expect(toast).toHaveCount(0);

  let disconnected = false;
  f.sockets[0].socket.onClose(() => { disconnected = true; });
  await tabVisibility(page, true);
  await expect.poll(() => disconnected).toBe(true);
  f.items.provider.unshift(seeded('2', 'درخواست در زمان قطع ارتباط', 'custom_booking_request.created', '/provider/calendar/?request=list'));
  await tabVisibility(page, false);

  await expect.poll(() => f.sockets.map(entry => entry.realm)).toEqual(['provider', 'provider']);
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۲ خوانده‌نشده' })).toBeVisible();
  await expect(toast.getByRole('link')).toHaveAttribute('href', '/provider/calendar/?request=list', { timeout: 3500 });
  await expect(toast.getByText('اعلان پیش از قطع ارتباط')).toHaveCount(0);
  await toast.getByRole('button', { name: /بستن اعلان/ }).click();
  const before = f.reads.length;
  f.hint('provider'); f.hint('provider');
  await expect.poll(() => f.reads.length).toBeGreaterThan(before);
  await expect(toast).toHaveCount(0);
  expect(f.writes).toHaveLength(0);
});

test('returning as a different provider establishes a new baseline', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const f = await fixture(page);
  f.items.provider.push(seeded('1', 'صندوق حساب پیشین', 'appointment.confirmed', '/'));
  await page.goto('/provider/services/');
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' })).toBeVisible();
  await expect.poll(() => f.sockets.length).toBe(1);

  let disconnected = false;
  f.sockets[0].socket.onClose(() => { disconnected = true; });
  await tabVisibility(page, true);
  await expect.poll(() => disconnected).toBe(true);
  await page.route('**/v1/provider/profile', route => route.fulfill({ json: {
    id: 'fixture-provider-changed', realm: 'provider', name: 'کسب‌وکار آزمایشی دوم',
    phone: '+989100000000', memberships: [], version: 1, csrf_token: 'fixture', test_mode: true,
  } }));
  f.items.provider.splice(0, 1,
    seeded('6', 'مورد قدیمی حساب دوم', 'appointment.confirmed', '/'),
    seeded('5', 'مورد دیگر حساب دوم', 'appointment.cancelled', '/'));
  await tabVisibility(page, false);
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۲ خوانده‌نشده' })).toBeVisible();
  await expect.poll(() => f.sockets.length).toBe(2);
  const toast = page.getByRole('complementary', { name: 'اعلان‌های تازه' });
  await expect(toast).toHaveCount(0);

  f.items.provider.unshift(seeded('7', 'رویداد تازه حساب دوم', 'custom_booking_request.created', '/provider/calendar/?request=list'));
  f.hint('provider');
  await expect(toast.getByRole('link', { name: /رویداد تازه حساب دوم/ })).toBeVisible();
  await expect(toast.getByRole('link')).toHaveCount(1);
  await expect(page.getByText('صندوق حساب پیشین')).toHaveCount(0);
});

test('provider payment uses its own status read and opens the inbox only on request', async ({ page }) => {
  const f = await fixture(page);
  f.items.provider.push(seeded('1', 'اعلان صندوق پرداخت آزمایشی', 'appointment.confirmed', '/'));
  await page.route('**/v1/provider/payments/pay_fixture', route => route.fulfill({ json: {
    id: 'pay_fixture', purpose: 'wallet', amount_rial: '500000', state: 'paid',
    booking_id: '', redirect_url: '', created_at: '2026-12-04T06:00:00Z',
  } }));
  await page.goto('/payment/?realm=provider&id=pay_fixture');
  await expect(page.locator('.money-payment .money-amount')).toBeVisible();
  expect(f.reads).toEqual([]);
  expect(f.sockets).toEqual([]);
  await page.getByRole('button', { name: 'اعلان‌ها', exact: true }).click();
  await expect(page.getByRole('dialog').getByText('اعلان صندوق پرداخت آزمایشی')).toBeVisible();
  expect(f.reads).toEqual(['provider']);
  expect(f.sockets).toEqual([]);
});

test('failed toast read preserves navigation and reconciles without repeating the write',async({page})=>{
  const f=await fixture(page);
  let attempts=0;
  await page.route('**/v1/provider/notifications/read',route=>{
    attempts++;
    return route.fulfill({status:503,json:{code:'temporary',message:'فعلاً در دسترس نیست'}});
  });
  await page.goto('/provider/services/');
  await expect.poll(()=>f.reads.length).toBe(1);
  await expect.poll(()=>f.sockets.length).toBe(1);
  const item=seeded('52','برنامهٔ فردا','appointment.rescheduled','/provider/calendar/');
  f.items.provider.unshift(item);
  f.hint('provider');
  const toast=page.getByRole('complementary',{name:'اعلان‌های تازه'});
  await toast.getByRole('link',{name:/برنامهٔ فردا/}).click();
  await expect(page).toHaveURL(/provider\/calendar\/$/);
  await expect(toast).toContainText('خوانده‌شدن اعلان تأیید نشد');
  await expect(page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'})).toBeVisible();
  item.read_at=new Date().toISOString();
  f.hint('provider');
  await expect(toast).toHaveCount(0);
  expect(attempts).toBe(1);
});

test('one burst reconciles once and a read from another tab retires the visible toast',async({page})=>{
  const f=await fixture(page);
  await page.goto('/account/');
  await expect.poll(()=>f.reads.length).toBe(1);
  await expect.poll(()=>f.sockets.length).toBe(1);
  const item=seeded('22','زمان تازه','appointment.rescheduled','/account/');
  f.items.customer.push(item);
  for(let n=0;n<10;n++)f.hint('customer');
  const toast=page.getByRole('complementary',{name:'اعلان‌های تازه'});
  await expect(toast.getByRole('link')).toBeVisible();
  expect(f.reads).toEqual(['customer','customer']);
  await page.getByRole('button',{name:/اعلان‌ها،/}).click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await expect(toast).not.toBeVisible();
  await page.keyboard.press('Escape');
  await expect(toast).toBeVisible();
  item.read_at=new Date().toISOString();
  f.hint('customer');
  await expect(toast).toHaveCount(0);
  expect(f.writes).toEqual([]);
  expect(f.sockets).toHaveLength(1);
});

test('marking notices read keeps the current workspace across foreground navigation',async({page})=>{
  const f=await fixture(page);
  let workspaces=0;
  await page.route('**/v1/provider/workspace',route=>{workspaces++;return route.fallback()});
  f.items.provider.push(seeded('33','تغییر ساعت کاری','appointment.confirmed','/provider/hours/'));
  await page.goto('/provider/services/');
  await page.getByRole('button',{name:/اعلان‌ها،/}).click();
  await page.getByRole('dialog').getByRole('button',{name:/تغییر ساعت کاری/}).click();
  await expect(page.locator('.weekly-editor')).toBeVisible();
  await page.evaluate(()=>window.dispatchEvent(new Event('focus')));
  await page.goBack();
  await expect(page.getByRole('heading',{name:'خدمات و قیمت‌ها',exact:true})).toBeVisible();
  await page.goForward();
  await expect(page.locator('.weekly-editor')).toBeVisible();
  expect(f.writes).toEqual([{realm:'provider',ids:['33']}]);
  expect(workspaces).toBe(1);
});
