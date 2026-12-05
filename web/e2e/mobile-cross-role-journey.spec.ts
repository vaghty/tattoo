import { randomInt, randomUUID } from 'node:crypto';
import { expect, test, type BrowserContext, type Page, type Response } from '@playwright/test';
import type { AuthProfile, BookingRequest, CustomerBooking, OTPChallenge, Workspace } from '../lib/api/contract';
import { dateLabel, today } from '../lib/format';
import { addDays } from '../components/calendar/model';
import { mobileCrossRoleContract, type MobileActor } from './helpers/mobile-cross-role-fixture';

// Contract mode is an offline browser fixture. Backend mode is opt-in only:
// VAGHTY_REAL_MOBILE_CROSS_ROLE=1 yarn playwright test mobile-cross-role-journey.spec.ts
// Use the repo's isolated TEST app and PostgreSQL on the standard loopback
// origin. Test SMS and mock payments are mandatory, never live credentials.
const real = process.env.VAGHTY_REAL_MOBILE_CROSS_ROLE === '1';
const origin = 'http://127.0.0.1:18080';
const mode = real ? 'real isolated backend' : 'exported browser + HTTP contract double';
const nextMonth = /ماه بعد|next month/i;
const sample = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAIAAAACCAIAAAD91JpzAAAAEElEQVR4nGP4z8AARAwQCgAf7gP9i18U1AAAAABJRU5ErkJggg==', 'base64');
const deposit = '65000', sameSlot = '10:00', replacementSlot = '14:00';
const finiteNumber = () => '091' + String(randomInt(100_000_000)).padStart(8, '0');

type BrowserReply<T> = { status: number; body: T };
type Mutation = { method: 'POST' | 'PATCH'; data: unknown; profile?: AuthProfile; version?: number };

async function api<T>(page: Page, path: string, mutation?: Mutation): Promise<BrowserReply<T>> {
  expect(new URL(page.url()).origin).toBe(origin);
  const headers: Record<string, string> = mutation ? { 'Content-Type': 'application/json' } : {};
  if (mutation?.profile) {
    headers['X-CSRF-Token'] = mutation.profile.csrf_token;
    headers['Idempotency-Key'] = randomUUID();
  }
  if (mutation?.version !== undefined) headers['If-Match'] = '"' + mutation.version + '"';
  return page.evaluate(async ({ path, method, headers, json }) => {
    const response = await fetch(path, { method, headers, body: json, credentials: 'same-origin', cache: 'no-store' });
    return { status: response.status, body: await response.json() };
  }, { path, method: mutation?.method ?? 'GET', headers, json: mutation ? JSON.stringify(mutation.data) : undefined });
}

function ok<T>(reply: BrowserReply<T>, status: 200 | 201 = 200): T {
  expect(reply.status, 'Fixture API command rejected: ' + JSON.stringify(reply.body)).toBe(status);
  return reply.body;
}

async function seedSession(page: Page, realm: 'customer' | 'provider', name: string) {
  await page.goto('/privacy/');
  const challenge = ok(await api<OTPChallenge>(page, `/v1/${realm}/auth/otp/request`, {
    method: 'POST', data: { phone: finiteNumber() },
  }), 201);
  expect(challenge.test_mode, 'Only the isolated mock-SMS environment is permitted for this test').toBe(true);
  const profile = ok(await api<AuthProfile>(page, `/v1/${realm}/auth/otp/verify`, {
    method: 'POST', data: { challenge_id: challenge.challenge_id, code: '123456' },
  }));
  expect(profile.test_mode).toBe(true);
  if (realm === 'customer') {
    ok(await api<AuthProfile>(page, '/v1/customer/profile', { method: 'PATCH', profile, version: profile.version, data: { name } }));
  }
  return profile;
}

function mobile(browserName: string, width: number) {
  return {
    baseURL: origin, viewport: { width, height: 844 }, deviceScaleFactor: 2,
    hasTouch: true, isMobile: browserName !== 'firefox', locale: 'fa-IR', timezoneId: 'Asia/Tehran', serviceWorkers: 'block' as const,
  };
}

function requestPath(realm: 'customer' | 'provider', id: string) {
  return `/v1/${realm}/booking-requests/${encodeURIComponent(id)}`;
}

function responseTo(page: Page, path: string): Promise<Response> {
  return page.waitForResponse(response => {
    const url = new URL(response.url());
    return url.origin === origin && url.pathname === path && response.request().method() === 'POST';
  });
}

async function narrow(page: Page) {
  const size = await page.evaluate(() => ({
    layout: document.documentElement.clientWidth, document: document.documentElement.scrollWidth,
    rtl: getComputedStyle(document.documentElement).direction,
  }));
  expect(size.rtl).toBe('rtl');
  expect(size.layout).toBeLessThanOrEqual(390);
  expect(size.document).toBeLessThanOrEqual(size.layout + 1);
}

async function discover(page: Page, workspace: Workspace) {
  await page.goto('/discover/');
  await page.getByRole('searchbox', { name: 'شهر و محله', exact: true }).fill(workspace.document.neighborhood);
  await page.getByRole('button', { name: 'جست‌وجو', exact: true }).click();
  await page.getByRole('link', { name: new RegExp(workspace.document.name) }).click();
  await expect(page.getByRole('heading', { name: workspace.document.name, exact: true })).toBeVisible();
  await narrow(page);
}

async function startCustom(page: Page, note: string) {
  await page.getByRole('link', { name: 'درخواست سرویس اختصاصی', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'درخواست سرویس اختصاصی', exact: true })).toBeVisible();
  await page.getByLabel('توضیحات درخواست').fill(note);
  await narrow(page);
}

async function signInFromDraft(page: Page, name: string) {
  await page.getByRole('button', { name: 'ادامه و تأیید شماره', exact: true }).click();
  await page.getByRole('textbox', { name: 'شمارهٔ موبایل', exact: true }).fill(finiteNumber());
  await page.getByRole('button', { name: 'دریافت کد تأیید', exact: true }).click();
  await expect(page.getByText('محیط آزمایشی؛ پیامک ارسال نمی‌شود.', { exact: false })).toBeVisible();
  await page.getByRole('textbox', { name: 'کد تأیید', exact: true }).fill('123456');
  await page.getByRole('textbox', { name: 'نام و نام خانوادگی', exact: true }).fill(name);
  await page.getByRole('button', { name: 'ادامه با این حساب', exact: true }).click();
  await expect(page.getByRole('button', { name: 'ارسال درخواست', exact: true })).toBeEnabled();
  expect(ok(await api<AuthProfile>(page, '/v1/customer/profile')).name).toBe(name);
}

async function submitCustom(page: Page) {
  const sent = responseTo(page, '/v1/customer/booking-requests/custom');
  await page.getByRole('button', { name: 'ارسال درخواست', exact: true }).click();
  expect((await sent).status()).toBe(200);
  await expect(page).toHaveURL(/\/booking\/\?request=breq_/);
  await expect(page.getByText('در انتظار پاسخ کسب‌وکار', { exact: true })).toBeVisible();
  const id = new URL(page.url()).searchParams.get('request')!;
  const record = ok(await api<BookingRequest>(page, requestPath('customer', id)));
  expect(record).toMatchObject({ kind: 'custom', state: 'requested', quote: { date: '', duration_minutes: 0, services: [] } });
  expect(record.booking_id ?? '').toBe('');
  await expect(page.getByRole('button', { name: /تأیید نهایی نوبت|تأیید زمان و ادامهٔ پرداخت/ })).toHaveCount(0);
  return id;
}

async function quoteFromToday(owner: Page, requestID: string, name: string, note: string, expectedPhoto: boolean, depositToman = '') {
  await openFromToday(owner, requestID, name, note);
  if (expectedPhoto) {
    const image = owner.getByRole('img', { name: 'عکس ۱', exact: true });
    await expect(image).toBeVisible();
    await expect.poll(() => image.evaluate(node => (node as HTMLImageElement).naturalWidth)).toBe(2);
  } else {
    await expect(owner.getByRole('list', { name: 'پیوست‌های خصوصی', exact: true })).toHaveCount(0);
  }
  await owner.getByRole('textbox', { name: /^قیمت کل/ }).fill('430000');
  await owner.getByLabel('مدت انجام (دقیقه)', { exact: true }).fill('75');
  if (depositToman) await owner.getByRole('textbox', { name: /^بیعانه/ }).fill(depositToman);
  await expect(owner.getByLabel('روز و ساعت مشخص پیشنهاد بده', { exact: true })).not.toBeChecked();
  const sent = responseTo(owner, requestPath('provider', requestID) + '/respond');
  await owner.getByRole('button', { name: 'ارسال پیشنهاد', exact: true }).click();
  expect((await sent).status()).toBe(200);
  const record = ok(await api<BookingRequest>(owner, requestPath('provider', requestID)));
  expect(record).toMatchObject({
    state: 'offered', revision: 1,
    proposal: { date: '', duration_minutes: 75, total_rial: '4300000', deposit_rial: depositToman ? depositToman + '0' : '0' },
  });
  expect(record.booking_id ?? '').toBe('');
}

async function openFromToday(owner: Page, requestID: string, name: string, note: string) {
  await owner.goto('/');
  const inbox = owner.getByRole('region', { name: 'درخواست‌های اختصاصی', exact: true });
  const result = inbox.getByRole('link', { name: new RegExp(name) });
  await expect(result).toHaveAttribute('href', '/provider/calendar/?request=' + requestID);
  await result.click();
  await expect(owner.getByText(note, { exact: false })).toBeVisible();
}

function jalaliDate(date: string) {
  const parts = new Intl.DateTimeFormat('fa-IR-u-ca-persian-nu-latn', {
    year: 'numeric', month: '2-digit', day: '2-digit', timeZone: 'Asia/Tehran',
  }).formatToParts(new Date(date + 'T12:00:00+03:30'));
  return ['year', 'month', 'day'].map(type => parts.find(part => part.type === type)?.value).join('-');
}

async function dateChoice(page: Page, date: string) {
  const label = 'تاریخ نوبت';
  const trigger = page.getByRole('button', { name: label, exact: true });
  await trigger.click();
  const dialog = page.getByRole('dialog', { name: label, exact: true });
  await expect(dialog.getByRole('grid')).toBeVisible();
  const latin = [date, jalaliDate(date)];
  const availableKeys = [...latin, ...latin.map(key => key.replace(/[0-9]/g, digit => '۰۱۲۳۴۵۶۷۸۹'[Number(digit)]))];
  const day = dialog.locator(availableKeys.map(key => `button[data-date="${key}"],[data-day="${key}"] button`).join(',')).filter({ visible: true });
  if (!await day.count()) await dialog.getByRole('button', { name: nextMonth }).click();
  await day.click();
  // Baseline closes on date selection, the staged mobile picker confirms via Apply.
  const apply = dialog.getByRole('button', { name: 'اعمال تاریخ', exact: true });
  if (await apply.isVisible()) await apply.click();
  await expect(dialog).toBeHidden();
  await expect(trigger).toContainText(dateLabel(date));
}

function confirmButton(page: Page, withDeposit: boolean) {
  return page.getByRole('button', { name: withDeposit ? 'تأیید زمان و ادامهٔ پرداخت' : 'تأیید نهایی نوبت', exact: true });
}

async function confirmReceipt(page: Page, requestID: string, withDeposit: boolean, date: string, start: string) {
  const request = ok(await api<BookingRequest>(page, requestPath('customer', requestID)));
  expect(request.state).toBe(withDeposit ? 'payment_pending' : 'confirmed');
  expect(request.booking_id).toMatch(/^apt_/);
  const bookingPath = '/v1/customer/bookings/' + request.booking_id;
  const before = ok(await api<CustomerBooking>(page, bookingPath));
  expect(before.quote).toMatchObject({ date, start, duration_minutes: 75, due_now_rial: withDeposit ? '650000' : '0' });
  if (withDeposit) {
    expect(before).toMatchObject({ status: 'held', payment_mode: 'mock', payment_status: 'pending' });
    await page.getByRole('link', { name: 'رفتن به پرداخت نوبت', exact: true }).click();
    // Never invoke a gateway or open a merchant from this test.
    await expect(page.getByText('پرداخت آزمایشی', { exact: true })).toBeVisible();
    const recorded = responseTo(page, bookingPath + '/confirm');
    await page.getByRole('button', { name: 'پرداخت آزمایشی و ثبت نوبت', exact: true }).click();
    expect((await recorded).status()).toBe(200);
  } else {
    expect(before).toMatchObject({ status: 'confirmed', payment_mode: 'none', payment_status: 'none' });
    await page.getByRole('link', { name: 'مشاهدهٔ رسید نوبت', exact: true }).click();
  }
  await expect(page.getByRole('heading', { name: 'نوبتت ثبت شد', exact: true })).toBeVisible();
  await expect(page.getByText(request.booking_id!, { exact: true })).toBeVisible();
  expect(ok(await api<CustomerBooking>(page, bookingPath))).toMatchObject({
    id: request.booking_id, status: 'confirmed', payment_status: withDeposit ? 'simulated_succeeded' : 'none',
  });
  expect(ok(await api<BookingRequest>(page, requestPath('customer', requestID)))).toMatchObject({
    booking_id: request.booking_id, state: 'confirmed',
  });
  await narrow(page);
  return request.booking_id!;
}

test(`cross-role mobile custom journey (${mode})`, async ({ browser, browserName, baseURL }) => {
  test.setTimeout(150_000);
  if (real) {
    expect(baseURL, 'Run only with the repo test-server fixture on its fixed loopback origin').toBe(origin);
  }
  const fixture = real ? null : mobileCrossRoleContract(origin, process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out');
  const actors: [MobileActor, number][] = [['provider', 390], ['first', 320], ['second', 390]];
  const contexts: BrowserContext[] = [];
  try {
    for (const [actor, width] of actors) {
      const ctx = await browser.newContext(mobile(browserName, width));
      contexts.push(ctx);
      if (fixture) await fixture.install(ctx, actor);
      else {
        // Keep even unexpected navigations within the isolated test app.
        await ctx.route('**/*', route => new URL(route.request().url()).origin === origin ? route.continue() : route.abort('blockedbyclient'));
        await ctx.routeWebSocket('**/*', socket => {
          if (new URL(socket.url()).origin === origin.replace(/^http:/, 'ws:')) socket.connectToServer();
          else void socket.close();
        });
      }
    }
    const [owner, first, second] = await Promise.all(contexts.map(ctx => ctx.newPage()));
    const token = randomUUID().slice(0, 8);
    const firstName = 'مشتری اول ' + token, secondName = 'مشتری دوم ' + token;
    const painted = 'طرح اختصاصی با اندازه و رنگ ثابت ' + token;
    const textOnly = 'طرح سفارشی بدون عکس ' + token;
    const declineNote = 'سفارش تازه برای مقایسهٔ قیمت ' + token;
    const rejectedNote = 'درخواست دیگری که قابل انجام نیست ' + token;
    const closedDate = addDays(today(), 2), bookingDay = addDays(today(), 3);

    const workspace = await test.step('prepare isolated provider and second-customer accounts', async () => {
      const ownerProfile = await seedSession(owner, 'provider', 'ارائه‌دهندهٔ آزمون');
      await seedSession(second, 'customer', secondName);
      const before = ok(await api<Workspace>(owner, '/v1/provider/workspace'));
      return ok(await api<Workspace>(owner, '/v1/provider/workspace', {
        method: 'POST', profile: ownerProfile, version: before.version, data: { published: true, document: {
          name: 'آتلیه آزمون ' + token, owner_name: 'ارائه‌دهندهٔ آزمون', address: 'خیابان آزمون، پلاک ۱۲',
          neighborhood: 'محله آزمون ' + token,
          services: [{ id: '', name: 'خدمت عادی آزمون', duration_minutes: 30, price_rial: '3000000', deposit_percent: 0, archived: false }],
          week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '09:00', end: '18:00' }] })),
          exceptions: [{ date: closedDate, intervals: [] }],
        } },
      }));
    });

    const ids = await test.step('discover profile, preserve photo and description through OTP, and submit a text-only request', async () => {
      await discover(first, workspace);
      await startCustom(first, painted);
      await first.getByText('عکس، ویدیو یا ویس (اختیاری)', { exact: true }).click();
      await first.getByLabel('پیوست فایل', { exact: true }).setInputFiles({ name: 'test-reference.png', mimeType: 'image/png', buffer: sample });
      await signInFromDraft(first, firstName);
      await expect(first.getByLabel('توضیحات درخواست')).toHaveValue(painted);
      // The compose form remounts closed after auth, but the selected File survives.
      const attachments = first.getByText(/^عکس، ویدیو یا ویس \(اختیاری\)/);
      if (!await first.getByText('test-reference.png', { exact: true }).isVisible()) await attachments.click();
      await expect(first.getByText('test-reference.png', { exact: true })).toBeVisible();
      const firstID = await submitCustom(first);
      const own = ok(await api<BookingRequest>(first, requestPath('customer', firstID)));
      expect(own.attachments?.map(file => file.mime)).toEqual(['image/png']);
      await second.goto('/business/@' + encodeURIComponent(workspace.username));
      await startCustom(second, textOnly);
      const secondID = await submitCustom(second);
      const withoutMedia = ok(await api<BookingRequest>(second, requestPath('customer', secondID)));
      expect(withoutMedia.attachments ?? []).toHaveLength(0);
      return [firstID, secondID] as const;
    });

    await test.step('provider quotes from Today with and without deposit without consuming time', async () => {
      await quoteFromToday(owner, ids[0], firstName, painted, true, deposit);
      await quoteFromToday(owner, ids[1], secondName, textOnly, false);
    });

    const receipts = await test.step('customer sees an unavailable date; concurrent acceptance recovers without double booking', async () => {
      await first.goto('/booking/?request=' + ids[0]);
      await second.goto('/booking/?request=' + ids[1]);
      await expect(confirmButton(first, true)).toBeDisabled();
      await dateChoice(first, closedDate);
      await expect(first.getByText('وقتی به اندازهٔ مدت این خدمت آزاد نیست. روز دیگری انتخاب کن.', { exact: true })).toBeVisible();
      await expect(confirmButton(first, true)).toBeDisabled();
      await dateChoice(first, bookingDay);
      await dateChoice(second, bookingDay);
      await narrow(first);
      await narrow(second);
      for (const p of [first, second]) await p.getByRole('combobox', { name: /^ساعت آزاد/ }).selectOption(sameSlot);

      const firstAccept = responseTo(first, requestPath('customer', ids[0]) + '/respond');
      const secondAccept = responseTo(second, requestPath('customer', ids[1]) + '/respond');
      await Promise.all([confirmButton(first, true).click(), confirmButton(second, false).click()]);
      const replies = await Promise.all([firstAccept, secondAccept]);
      const statuses = replies.map(reply => reply.status());
      expect([...statuses].sort()).toEqual([200, 409]);
      const firstLost = statuses[0] === 409;
      expect(await replies[firstLost ? 0 : 1].json()).toMatchObject({ code: 'shop.schedule_conflict' });
      const loser = firstLost ? first : second;
      const losingID = ids[firstLost ? 0 : 1];
      const conflict = loser.getByRole('alert').filter({ hasText: /ساعات کار|نوبت موجود|این زمان دیگر آزاد نیست/ });
      await expect(conflict).toBeVisible();
      expect(ok(await api<BookingRequest>(loser, requestPath('customer', losingID))).booking_id ?? '').toBe('');
      // New offers are not synthesized: refresh the same offered revision and pick a genuinely free time.
      await conflict.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
      await expect(conflict).toBeHidden();
      const slots = loser.getByRole('combobox', { name: /^ساعت آزاد/ });
      await expect(slots).toBeEnabled();
      await expect(slots.locator(`option[value="${sameSlot}"]`)).toHaveCount(0);
      await slots.selectOption(replacementSlot);
      const recovered = responseTo(loser, requestPath('customer', losingID) + '/respond');
      await confirmButton(loser, firstLost).click();
      expect((await recovered).status()).toBe(200);
      const one = await confirmReceipt(first, ids[0], true, bookingDay, firstLost ? replacementSlot : sameSlot);
      const two = await confirmReceipt(second, ids[1], false, bookingDay, firstLost ? sameSlot : replacementSlot);
      expect(one).not.toBe(two);
      return [one, two];
    });

    await test.step('reject with and without a quote; the mobile calendar lists only the two confirmed appointments', async () => {
      await second.goto('/business/@' + encodeURIComponent(workspace.username));
      await startCustom(second, declineNote);
      const third = await submitCustom(second);
      await quoteFromToday(owner, third, secondName, declineNote, false, deposit);
      await second.goto('/booking/?request=' + third);
      const declined = responseTo(second, requestPath('customer', third) + '/respond');
      await second.getByRole('button', { name: 'رد پیشنهاد', exact: true }).click();
      expect((await declined).status()).toBe(200);
      await expect(second.getByText('درخواست رد شد', { exact: true })).toBeVisible();
      const record = ok(await api<BookingRequest>(second, requestPath('customer', third)));
      expect(record.state).toBe('declined');
      expect(record.booking_id ?? '').toBe('');
      await expect(second.getByRole('link', { name: 'رفتن به پرداخت نوبت', exact: true })).toHaveCount(0);

      await first.goto('/business/@' + encodeURIComponent(workspace.username));
      await startCustom(first, rejectedNote);
      const fourth = await submitCustom(first);
      await openFromToday(owner, fourth, firstName, rejectedNote);
      const rejected = responseTo(owner, requestPath('provider', fourth) + '/respond');
      await owner.getByRole('button', { name: 'رد درخواست', exact: true }).click();
      expect((await rejected).status()).toBe(200);
      await first.reload();
      await expect(first.getByText('درخواست رد شد', { exact: true })).toBeVisible();
      const withoutQuote = ok(await api<BookingRequest>(first, requestPath('customer', fourth)));
      expect(withoutQuote).toMatchObject({ state: 'declined', revision: 0 });
      expect(withoutQuote.proposal ?? null).toBeNull();
      expect(withoutQuote.booking_id ?? '').toBe('');

      await owner.goto('/provider/calendar/?date=' + bookingDay);
      await owner.getByRole('button', { name: 'هفته', exact: true }).click();
      const days = owner.getByRole('group', { name: 'روزهای هفته', exact: true }).getByRole('button');
      await expect(days).toHaveCount(7);
      await expect(owner.locator('.schedule-column')).toHaveAttribute('data-date', bookingDay);
      await expect(owner.locator('.schedule-column .schedule-appointment')).toHaveCount(2);
      for (const id of receipts) {
        const appointment = owner.locator('#appointment-' + id);
        await appointment.scrollIntoViewIfNeeded();
        await expect(appointment).toBeInViewport();
      }
      await narrow(owner);
    });
  } finally {
    await Promise.all(contexts.map(ctx => ctx.close()));
  }
});
