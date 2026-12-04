import { randomInt, randomUUID } from 'node:crypto';
import { expect, test, type APIResponse, type Page } from '@playwright/test';

const origin = 'http://127.0.0.1:18080';
const number = () => '091' + String(randomInt(100_000_000)).padStart(8, '0');
const mutation = (csrf: string, version?: number) => ({
  Origin: origin, 'X-CSRF-Token': csrf, 'Idempotency-Key': randomUUID(),
  ...(version === undefined ? {} : { 'If-Match': '"' + version + '"' }),
});

async function json(response: APIResponse) {
  expect(response.ok(), await response.text()).toBe(true);
  return response.json();
}

async function signIn(page: Page, realm: 'customer' | 'provider') {
  const challenge = await json(await page.request.post(`/v1/${realm}/auth/otp/request`, {
    headers: { Origin: origin }, data: { phone: number() },
  }));
  const profile = await json(await page.request.post(`/v1/${realm}/auth/otp/verify`, {
    headers: { Origin: origin }, data: { challenge_id: challenge.challenge_id, code: '123456' },
  }));
  if (realm === 'customer') await json(await page.request.patch('/v1/customer/profile', {
    headers: mutation(profile.csrf_token, profile.version), data: { name: 'مشتری آزمون' },
  }));
  return profile.csrf_token as string;
}

test('real browser and PostgreSQL: request leaves slot open, business proposes, customer alone confirms', async ({ browser }) => {
  const providerContext = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 }, locale: 'fa-IR', timezoneId: 'Asia/Tehran', serviceWorkers: 'block' });
  const customerContext = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 }, locale: 'fa-IR', timezoneId: 'Asia/Tehran', serviceWorkers: 'block' });
  try {
    const owner = await providerContext.newPage();
    const customer = await customerContext.newPage();
    const ownerCsrf = await signIn(owner, 'provider');
    const customerCsrf = await signIn(customer, 'customer');
    const before = await json(await owner.request.get('/v1/provider/workspace'));
    const workspace = await json(await owner.request.post('/v1/provider/workspace', {
      headers: mutation(ownerCsrf, before.version),
      data: { published: true, document: {
        name: 'آرایشگاه آزمون تأیید', owner_name: 'آراد آزمون', address: 'خیابان آزمون، پلاک ۱۲',
        neighborhood: 'تهران، محله آزمون',
        services: [{ id: '', name: 'کوتاهی تأییددار', price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false, approval_required: true }],
        week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '08:00', end: '20:00' }] })),
        exceptions: [],
      } },
    }));
    const service = workspace.document.services[0];
    expect(service.approval_required).toBe(true);
    await customer.goto(`/booking/?business=${encodeURIComponent(workspace.username)}&services=${encodeURIComponent(service.id)}`);
    await customer.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
    await customer.getByRole('button', { name: 'هفتهٔ بعد', exact: true }).click();
    await customer.getByRole('button', { name: 'مرور اولین ساعت', exact: true }).click();
    const requestButton = customer.getByRole('button', { name: 'ارسال درخواست نوبت', exact: true });
    const advance = customer.getByRole('button', { name: 'ادامه و تأیید شماره', exact: true });
    const resume = customer.getByRole('button', { name: 'ادامه با این حساب', exact: true });
    await expect(requestButton.or(advance).or(resume)).toBeVisible();
    if (await advance.isVisible()) await advance.click();
    await expect(requestButton.or(resume)).toBeVisible();
    if (await resume.isVisible()) await resume.click();
    const requestReply = customer.waitForResponse(r => r.url().endsWith('/v1/customer/booking-requests') && r.request().method() === 'POST');
    await requestButton.click();
    expect((await requestReply).status()).toBe(200);
    await expect(customer).toHaveURL(/\/booking\/\?request=breq_/);
    const created = { id: new URL(customer.url()).searchParams.get('request')! };
    const request = await json(await customer.request.get(`/v1/customer/booking-requests/${created.id}`));
    expect(request.booking_id ?? '').toBe('');
    const query = new URLSearchParams({ date: request.quote.date, services: service.id });
    const slotsPath = `/v1/public/businesses/${encodeURIComponent(workspace.username)}/availability?${query}`;
    const available = async () => (await json(await customer.request.get(slotsPath))).slots.some((slot: { start: string }) => slot.start === request.quote.start);
    expect(await available(), 'Request must not lock time').toBe(true);

    const proposed = { service_ids: [service.id], date: request.quote.date, start: request.quote.start };
    const signed = await json(await customer.request.post(`/v1/customer/businesses/${encodeURIComponent(workspace.username)}/quote`, {
      headers: mutation(customerCsrf), data: proposed,
    }));
    expect(signed.approval_required).toBe(true);
    const direct = await customer.request.post('/v1/customer/bookings', {
      headers: mutation(customerCsrf), data: { username: workspace.username, quote: proposed, quote_token: signed.token },
    });
    expect(direct.status()).toBe(409);
    expect((await direct.json()).code).toBe('booking.approval_required');

    // Independent sessions: customer cookie must not authorize the provider read.
    expect((await customer.request.get(`/v1/provider/booking-requests/${created.id}`)).status()).toBe(401);
    await owner.goto(`/provider/calendar/?request=${encodeURIComponent(created.id)}`);
    await expect(owner.getByText('درخواست‌های نوبت', { exact: true })).toBeVisible();
    const offerReply = owner.waitForResponse(r => r.url().endsWith('/respond') && r.request().method() === 'POST');
    await owner.getByRole('button', { name: 'ارسال پیشنهاد', exact: true }).click();
    expect((await offerReply).status()).toBe(200);
    expect(await available(), 'Offer must not lock time').toBe(true);

    await customer.goto(`/booking/?request=${encodeURIComponent(created.id)}`);
    await customer.reload();
    const offer = await json(await customer.request.get(`/v1/customer/booking-requests/${created.id}`));
    expect(offer.revision).toBeGreaterThan(0);
    expect((await customer.request.post(`/v1/customer/booking-requests/${created.id}/respond`, {
      headers: mutation(customerCsrf),
      data: { action: 'accept', version: request.version, revision: offer.revision },
    })).status()).toBe(409);
    const acceptReply = customer.waitForResponse(r => r.url().endsWith('/respond') && r.request().method() === 'POST');
    await customer.getByRole('button', { name: 'پذیرش پیشنهاد', exact: true }).click();
    expect((await acceptReply).status()).toBe(200);
    const done = await json(await customer.request.get(`/v1/customer/booking-requests/${created.id}`));
    expect(done.booking_id).toBeTruthy();
    const appointment = await json(await customer.request.get(`/v1/customer/bookings/${done.booking_id}`));
    expect(appointment.status).toBe('confirmed');
    expect(appointment.quote.due_now_rial).toBe('0');
    expect(await available(), 'Confirmed appointment must own the slot').toBe(false);
    expect(await customer.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

    const votePath = `/v1/customer/bookings/${done.booking_id}/rating`;
    const initialVote = await json(await customer.request.get(votePath));
    expect(initialVote).toMatchObject({ rating: null, version: 1, eligible: true });
    expect((await owner.request.get(votePath)).status()).toBe(401);
    await customer.getByRole('link', { name: 'مشاهدهٔ رسید نوبت', exact: true }).click();
    await customer.getByRole('button', { name: 'امتیاز همین نوبت', exact: true }).click();
    const rating = customer.getByRole('dialog', { name: 'امتیاز همین نوبت', exact: true });
    await rating.getByRole('radio', { name: '۳ ستاره', exact: true }).check();
    await rating.getByRole('button', { name: 'ثبت امتیاز نوبت', exact: true }).click();
    await expect(rating).toBeHidden();
    expect(await json(await customer.request.get(votePath))).toMatchObject({rating:{stars:3,version:2},eligible:true});
    expect(await json(await customer.request.get(`/v1/public/businesses/${encodeURIComponent(workspace.username)}/reviews`))).toMatchObject({count:0,average:0});
  } finally {
    await customerContext.close();
    await providerContext.close();
  }
});
