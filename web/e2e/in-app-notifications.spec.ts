import { expect, test, type Page, type WebSocketRoute } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';
import type { Realm } from '../lib/api/client';
import type { Notice } from '../lib/notifications/in-app';

const seeded = (id: string, title: string, kind: string, href: string): Notice =>
  ({ id, title, kind, href, body: 'جزئیات اعلان در صفحهٔ مربوط', created_at: new Date().toISOString(), read_at: null });

async function fixture(page: Page, firstReadGate?: Promise<void>) {
  await premiumFixture(page);
  const items: Record<Realm, Notice[]> = { provider: [], customer: [] };
  const writes: { realm: Realm; ids: string[] }[] = [];
  const reads: Realm[] = [];
  const sockets: { realm: Realm; socket: WebSocketRoute }[] = [];
  await page.routeWebSocket(/\/v1\/(customer|provider)\/notifications\/stream$/, socket => {
    const realm = new URL(socket.url()).pathname.split('/')[2] as Realm;
    sockets.push({ realm, socket });
  });
  await page.route(/\/v1\/(customer|provider)\/notifications(\/read|\?.*)?$/, async route => {
    const url = new URL(route.request().url()), realm = url.pathname.split('/')[2] as Realm;
    if (url.pathname.endsWith('/read')) {
      const body = route.request().postDataJSON() as { ids: string[]; all?: boolean };
      writes.push({ realm, ids: body.ids });
      for (const row of items[realm]) if (body.all || body.ids.includes(row.id)) row.read_at = new Date().toISOString();
      return route.fulfill({ json: { unread_count: items[realm].filter(row => !row.read_at).length } });
    }
    reads.push(realm);
    if (reads.length === 1 && firstReadGate) await firstReadGate;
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

// Fake current-generation device records. No Firebase SDK, OS permission,
// vendor endpoint or production account is contacted in these fixtures.
const receiptInstallation = '12345678-1234-1234-1234-123456789012';
const registeredBinding = { installation_id: receiptInstallation, transport: 'fcm', permission: 'granted', binding_generation: 73 };
async function receiptFixture(page: Page, existing = true, firstReadGate?: Promise<void>) {
  const origin = String(test.info().project.use.baseURL ?? 'http://127.0.0.1:18080');
  await page.context().addCookies([
    { name: 'customer_csrf', value: 'fixture', url: origin },
    { name: 'provider_csrf', value: 'fixture', url: origin },
  ]);
  if (existing) await page.addInitScript(value => localStorage.setItem('barbers-notification-installation',value), receiptInstallation);
  const f = await fixture(page, firstReadGate);
  const lookups: Realm[] = [];
  const acknowledgments: { realm: Realm; installation_id: string; binding_generation: number; ids: string[] }[] = [];
  let devices: unknown[] = [registeredBinding];
  await page.route(/\/v1\/(customer|provider)\/notification-devices$/, route => {
    lookups.push(new URL(route.request().url()).pathname.split('/')[2] as Realm);
    expect(route.request().method()).toBe('GET');
    return route.fulfill({ json: { devices, remote_enabled: true, mock_enabled: false } });
  });
  await page.route(/\/v1\/(customer|provider)\/notifications\/ack$/, route => {
    expect(route.request().method()).toBe('POST');
    const body = route.request().postDataJSON();
    acknowledgments.push({ realm: new URL(route.request().url()).pathname.split('/')[2] as Realm,
      ids: body.ids, installation_id: body.installation_id, binding_generation: body.binding_generation });
    return route.fulfill({ json: { acknowledged: body.ids.length } });
  });
  return { ...f, lookups, acknowledgments, setDevices: (value: unknown[]) => { devices = value; } };
}

test('foreground delivery receipt is scoped, batched and not a read; baseline and replay are not acknowledged', async ({page}) => {
  await page.setViewportSize({width:1280,height:900});
  const f=await receiptFixture(page);
  f.items.customer.push(seeded('1','صندوق قبل از ورود','appointment.confirmed','/account/'));
  await page.goto('/account/');
  await expect(page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'})).toBeVisible();
  await expect.poll(()=>f.sockets.length).toBe(1);
  // A baseline has no visible toast and cannot trigger even a device GET.
  await page.waitForTimeout(500);
  expect(f.lookups).toEqual([]);expect(f.acknowledgments).toEqual([]);
  f.items.customer.unshift(seeded('3','اعلان تازه سوم','appointment.rescheduled','/account/'),seeded('2','اعلان تازه دوم','appointment.confirmed','/account/'));
  f.hint('customer');
  const toast=page.getByRole('complementary',{name:'اعلان‌های تازه'});
  await expect(toast.getByRole('link')).toHaveCount(2);
  await expect.poll(()=>f.acknowledgments).toHaveLength(1);
  expect(f.lookups).toEqual(['customer']);
  expect(f.acknowledgments[0]).toMatchObject({realm:'customer',installation_id:receiptInstallation,binding_generation:73});
  expect(f.acknowledgments[0].ids.slice().sort()).toEqual(['2','3']);
  expect(f.writes).toEqual([]);
  await expect(page.getByRole('button',{name:'اعلان‌ها، ۳ خوانده‌نشده'})).toBeVisible();
  const before=f.reads.length;
  f.hint('customer');f.hint('customer');
  await expect.poll(()=>f.reads.length).toBeGreaterThan(before);
  await page.waitForTimeout(500);
  expect(f.acknowledgments).toHaveLength(1); expect(f.lookups).toHaveLength(1);
});

test('toast hidden by inbox modal then keyboard cannot acknowledge until actually visible; provider scope is retained', async({page})=>{
  const f=await receiptFixture(page);
  await page.goto('/provider/services/');
  await expect.poll(()=>f.reads.length).toBe(1);
  await expect.poll(()=>f.sockets.length).toBe(1);
  await page.getByRole('button',{name:'اعلان‌ها',exact:true}).click();
  await expect(page.getByRole('dialog')).toBeVisible();
  f.items.provider.unshift(seeded('5','درخواست تازه در انتظار مشاهده','booking_request.requested','/provider/calendar/'));
  f.hint('provider');
  const stack=page.locator('.in-app-notifications');
  await expect(stack.locator('.in-app-notification-link')).toHaveCount(1); await expect(stack).not.toBeVisible();
  await page.waitForTimeout(700);
  expect(f.lookups).toEqual([]);expect(f.acknowledgments).toEqual([]);
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).not.toBeVisible();
  await expect(stack).toBeVisible();
  const expectedReceipt={realm:'provider',installation_id:receiptInstallation,binding_generation:73,ids:['5']};
  await expect.poll(()=>f.acknowledgments).toEqual([expectedReceipt]);
  await page.getByRole('button',{name:'بستن اعلان: درخواست تازه در انتظار مشاهده'}).click();
  await expect(stack.locator('.in-app-notification-link')).toHaveCount(0);

  // Drive the real viewport observer instead of injecting its ephemeral class.
  await page.setViewportSize({width:390,height:820});
  await page.evaluate(()=>{
    const input=document.createElement('input');input.type='text';input.id='receipt-keyboard-fixture';
    document.body.append(input);input.focus();
    const view=window.visualViewport!;
    Object.defineProperties(view,{height:{configurable:true,value:520},offsetTop:{configurable:true,value:20}});
    view.dispatchEvent(new Event('resize'));
  });
  await expect(page.locator('body')).toHaveAttribute('data-keyboard-open','');
  await expect.poll(()=>page.evaluate(()=>document.documentElement.style.getPropertyValue('--keyboard-inset'))).toBe('280px');
  f.items.provider.unshift(seeded('10','اعلان هنگام باز بودن صفحه کلید','booking_request.requested','/provider/calendar/'));
  f.hint('provider');
  await expect(stack.locator('.in-app-notification-link')).toHaveCount(1); await expect(stack).not.toBeVisible();
  await page.waitForTimeout(700);
  expect(f.lookups).toEqual(['provider']);expect(f.acknowledgments).toEqual([expectedReceipt]);
  await page.evaluate(()=>{
    const view=window.visualViewport!;
    Object.defineProperties(view,{height:{configurable:true,value:820},offsetTop:{configurable:true,value:0}});
    view.dispatchEvent(new Event('resize'));
    document.getElementById('receipt-keyboard-fixture')?.remove();
  });
  await expect(page.locator('body')).not.toHaveAttribute('data-keyboard-open');
  await expect(stack).toBeVisible();
  await expect.poll(()=>f.acknowledgments).toEqual([expectedReceipt,{...expectedReceipt,ids:['10']}]);
  expect(f.writes).toEqual([]);
});

test('background socket hint is not a receipt, returning foreground surfaces and acknowledges the missed event once',async({page})=>{
  const f=await receiptFixture(page);
  // Wait for a known committed first inbox baseline, rather than a route
  // handler's entry count (which can precede server response/application).
  f.items.customer.push(seeded('1','صندوق قبل از ورود','appointment.confirmed','/account/'));
  await page.goto('/account/');
  await expect(page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'})).toBeVisible();
  await expect.poll(()=>f.reads.length).toBe(1); await expect.poll(()=>f.sockets.length).toBe(1);
  let disconnected=false;f.sockets[0].socket.onClose(()=>{disconnected=true});
  await tabVisibility(page,true);
  await expect.poll(()=>disconnected).toBe(true);
  f.items.customer.unshift(seeded('6','اعلان زمان قطع اتصال','appointment.confirmed','/account/'));
  f.hint('customer');
  await page.waitForTimeout(550);
  expect(f.acknowledgments).toEqual([]);expect(f.lookups).toEqual([]);
  await tabVisibility(page,false);
  await expect(page.getByRole('complementary',{name:'اعلان‌های تازه'}).getByRole('link')).toBeVisible();
  await expect.poll(()=>f.acknowledgments).toEqual([{realm:'customer',installation_id:receiptInstallation,binding_generation:73,ids:['6']}]);
  expect(f.writes).toEqual([]);
  await expect(page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'})).toBeVisible();
});

test('backgrounded before first authoritative inbox baseline remains conservative on return', async ({page}) => {
  let release!: () => void;
  const firstReadGate = new Promise<void>(resolve => { release = resolve; });
  const f = await receiptFixture(page, true, firstReadGate);
  try {
    await page.goto('/account/');
    await expect.poll(() => f.reads.length).toBe(1);
    await expect.poll(() => f.sockets.length).toBe(1);
    let disconnected = false;
    f.sockets[0].socket.onClose(() => { disconnected = true; });
    await tabVisibility(page, true);
    await expect.poll(() => disconnected).toBe(true);
    f.items.customer.unshift(seeded('6','اعلان زمان قطع اتصال','appointment.confirmed','/account/'));
    release();
    expect(f.acknowledgments).toEqual([]);
    expect(f.lookups).toEqual([]);
    await tabVisibility(page, false);
    // The returned inbox independently establishes its first baseline. Never
    // infer that the previously unfetched event was actually surfaced/read.
    await expect(page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'})).toBeVisible();
    await expect(page.getByRole('complementary',{name:'اعلان‌های تازه'})).toHaveCount(0);
    expect(f.acknowledgments).toEqual([]);
    expect(f.lookups).toEqual([]);
    expect(f.writes).toEqual([]);
  } finally { release(); }
});

test('fully occluded toast does not ACK through a visible element DOM; removing overlay enables observed receipt',async({page})=>{
  const f=await receiptFixture(page);
  await page.goto('/account/');
  await expect.poll(()=>f.reads.length).toBe(1); await expect.poll(()=>f.sockets.length).toBe(1);
  // Actual hit testing, not Playwright's DOM visibility predicate, proves the
  // text is behind the synthetic foreground overlay.
  await page.evaluate(()=>{
    const overlay=document.createElement('div');
    overlay.id='receipt-fixture-cover';
    Object.assign(overlay.style,{position:'fixed',inset:'0',background:'white',zIndex:'99999',pointerEvents:'auto'});
    document.body.append(overlay);
  });
  f.items.customer.unshift(seeded('7','اعلان پشت پوشش','appointment.cancelled','/account/'));f.hint('customer');
  await expect(page.locator('.in-app-notification-copy')).toBeVisible();
  await page.waitForTimeout(700);
  expect(f.lookups).toEqual([]);expect(f.acknowledgments).toEqual([]);
  await page.evaluate(()=>document.querySelector('#receipt-fixture-cover')?.remove());
  await expect.poll(()=>f.acknowledgments).toEqual([{realm:'customer',installation_id:receiptInstallation,binding_generation:73,ids:['7']}]);
});

test('opaque noninteractive cover prevents receipt notwithstanding hit testing; uncovering enables receipt', async ({page}) => {
  const f=await receiptFixture(page);
  await page.goto('/account/');
  await expect.poll(()=>f.reads.length).toBe(1); await expect.poll(()=>f.sockets.length).toBe(1);
  await page.evaluate(()=>{
    const overlay=document.createElement('div'); overlay.id='receipt-opaque-cover';
    Object.assign(overlay.style,{position:'fixed',inset:'0',background:'black',zIndex:'99999',pointerEvents:'none'});
    document.body.append(overlay);
  });
  f.items.customer.unshift(seeded('11','اعلان زیر پوشش ثابت','appointment.confirmed','/account/')); f.hint('customer');
  const copy=page.locator('.in-app-notification-copy');
  await expect(copy).toBeVisible();
  expect(await copy.evaluate(element=>{
    const rect=element.getBoundingClientRect();
    return element.contains(document.elementFromPoint(rect.x+rect.width/2,rect.y+rect.height/2));
  })).toBe(true);
  await page.waitForTimeout(800);
  expect(f.lookups).toEqual([]); expect(f.acknowledgments).toEqual([]);
  await page.evaluate(()=>document.querySelector('#receipt-opaque-cover')?.remove());
  await expect.poll(()=>f.acknowledgments).toEqual([{realm:'customer',installation_id:receiptInstallation,binding_generation:73,ids:['11']}]);
  expect(f.writes).toEqual([]);
});

test('absence of occlusion-aware visibility cannot suppress push; foreground toast and inbox remain available',async({page})=>{
  await page.addInitScript(()=>{
    Reflect.deleteProperty(IntersectionObserverEntry.prototype,'isVisible');
  });
  const f=await receiptFixture(page);
  await page.goto('/account/');
  expect(await page.evaluate(()=> 'isVisible' in IntersectionObserverEntry.prototype)).toBe(false);
  await expect.poll(()=>f.reads.length).toBe(1); await expect.poll(()=>f.sockets.length).toBe(1);
  f.items.customer.unshift(seeded('12','اعلان بدون سنجش پوشش','appointment.confirmed','/account/')); f.hint('customer');
  await expect(page.locator('.in-app-notification-copy')).toBeVisible();
  await expect(page.getByRole('button',{name:'اعلان‌ها، ۱ خوانده‌نشده'})).toBeVisible();
  await page.waitForTimeout(800);
  expect(f.lookups).toEqual([]); expect(f.acknowledgments).toEqual([]); expect(f.writes).toEqual([]);
});

test('changing the same-profile session while device lookup is awaiting cannot acknowledge old toast in replacement',async({page})=>{
  const f=await receiptFixture(page);
  let seen=false;
  let release!:()=>void;
  const delayed=new Promise<void>(resolve=>{release=resolve});
  await page.route('**/v1/customer/notification-devices',async route=>{
    seen=true;
    await delayed;
    // The controller may abort the retired read. The fixture never submits a
    // real request or forces its completion past browser abort.
    await route.fulfill({json:{devices:[registeredBinding],remote_enabled:true,mock_enabled:false}}).catch(()=>{});
  });
  await page.goto('/account/');
  await expect.poll(()=>f.reads.length).toBe(1); await expect.poll(()=>f.sockets.length).toBe(1);
  f.items.customer.unshift(seeded('8','اعلان نشست قبلی','appointment.confirmed','/account/'));f.hint('customer');
  await expect.poll(()=>seen).toBe(true);
  // Only synthetic fixture cookie/actor data; preserve same public profile ID.
  await page.route('**/v1/customer/profile',route=>route.fulfill({json:{id:'identity-fixture',realm:'customer',name:'آراد رحیمی',phone:'+989120000000',version:1,csrf_token:'fixture-replaced',memberships:[],test_mode:true}}));
  await page.evaluate(()=>{
    document.cookie='customer_csrf=fixture-replaced; path=/';
    window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'customer',revalidate:true}}));
  });
  release();
  await page.waitForTimeout(700);
  expect(f.acknowledgments).toEqual([]);
  expect(f.writes).toEqual([]);
});

test('visible in-app notification without an existing registered installation neither enrolls nor queries device',async({page})=>{
  const f=await receiptFixture(page,false);
  await page.goto('/account/');
  await expect.poll(()=>f.reads.length).toBe(1); await expect.poll(()=>f.sockets.length).toBe(1);
  f.items.customer.unshift(seeded('9','اعلان بدون ثبت دستگاه','appointment.confirmed','/account/'));f.hint('customer');
  await expect(page.locator('.in-app-notification-copy')).toBeVisible();
  await page.waitForTimeout(700);
  expect(f.acknowledgments).toEqual([]);expect(f.lookups).toEqual([]);
  expect(await page.evaluate(()=>localStorage.getItem('barbers-notification-installation'))).toBeNull();
});
