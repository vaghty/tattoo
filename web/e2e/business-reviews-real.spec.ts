import { createHmac, randomInt, randomUUID } from 'node:crypto';
import { expect, test, type APIResponse, type Browser, type Page } from '@playwright/test';

const origin = 'http://127.0.0.1:18080';
const adminOrigin = 'http://127.0.0.1:18081';
const contact = () => '091' + String(randomInt(100_000_000)).padStart(8, '0');
const mutation = (csrf: string, version?: number) => ({
  Origin: origin, 'X-CSRF-Token': csrf, 'Idempotency-Key': randomUUID(),
  ...(version === undefined ? {} : { 'If-Match': '"' + version + '"' }),
});
async function data(response: APIResponse) {
  expect(response.ok(), await response.text()).toBe(true);
  return response.json();
}
async function signIn(page: Page, realm: 'customer' | 'provider') {
  const challenge = await data(await page.request.post(`/v1/${realm}/auth/otp/request`, {
    headers: { Origin: origin }, data: { phone: contact() },
  }));
  const profile = await data(await page.request.post(`/v1/${realm}/auth/otp/verify`, {
    headers: { Origin: origin }, data: { challenge_id: challenge.challenge_id, code: '123456' },
  }));
  return profile.csrf_token as string;
}
function syntheticTOTP() {
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30_000)));
  const digest = createHmac('sha1', Buffer.from('12345678901234567890')).update(counter).digest();
  return String((digest.readUInt32BE(digest[digest.length - 1] & 15) & 0x7fffffff) % 1_000_000).padStart(6, '0');
}
async function addFixtureBlockedPhrase(browser: Browser, phrase: string) {
  const ctx = await browser.newContext({ baseURL: adminOrigin, locale: 'fa-IR', serviceWorkers: 'block' });
  try {
    const page = await ctx.newPage();
    const challenge = await data(await page.request.post('/v1/admin/auth/password/verify', {
      headers: { Origin: adminOrigin },
      data: { username: 'initial_admin', password: 'Isolated-fixture-password-9382' },
    }));
    const proof = await data(await page.request.post('/v1/admin/auth/totp/verify', {
      headers: { Origin: adminOrigin },
      data: { challenge_id: challenge.challenge_id, code: syntheticTOTP(), purpose: 'مدیریت نظرها در آزمون محلی' },
    }));
    const current = await data(await page.request.get('/v1/admin/reviews/blocklist'));
    const session = await data(await page.request.get('/v1/admin/session'));
    expect(proof.csrf_token ?? session.csrf_token ?? session.session?.csrf_token).toBeTruthy();
    await page.goto('/reviews/');
    if (!current.items.some((rule: { phrase: string; enabled: boolean }) => rule.phrase === phrase && rule.enabled)) {
      const reason = 'آزمون ثبت واژه در محیط کاملاً آزمایشی';
      const rejected = await page.request.post('/v1/admin/reviews/blocklist', {
        headers: { Origin: adminOrigin, 'Idempotency-Key': randomUUID(), 'If-Match': '"1"' },
        data: { phrase, enabled: true, reason },
      });
      expect(rejected.status()).toBe(403);
      await page.getByRole('textbox', { name: 'واژه یا عبارت', exact: true }).fill(phrase);
      await page.getByRole('textbox', { name: 'دلیل تغییر', exact: true }).fill(reason);
      const saved = page.waitForResponse(r => r.url().endsWith('/v1/admin/reviews/blocklist') && r.request().method() === 'POST');
      await page.getByRole('button', { name: 'ثبت واژهٔ مسدود', exact: true }).click();
      expect((await saved).ok()).toBe(true);
      await expect(page.getByText('قانون فعال شد.', { exact: true })).toBeVisible();
    }
    await expect(page.getByRole('button', { name: 'غیرفعال‌کردن ' + phrase, exact: true })).toBeVisible();
  } finally {
    await ctx.close();
  }
}

test('real browser and PostgreSQL: two independent comments without stars, owner text moderation leaves rating intact', async ({ browser }) => {
  const options = { baseURL: origin, viewport: { width: 390, height: 844 }, locale: 'fa-IR', serviceWorkers: 'block' as const };
  const ownerContext = await browser.newContext(options);
  const customerContext = await browser.newContext(options);
  const guestContext = await browser.newContext(options);
  const runAdmin = process.env.VAGHTY_REAL_ADMIN_REVIEW_FIXTURE === '1';
  const phrase = 'کیف آزمایشی';
  const comment = 'نمونهٔ نظر محترمانه';
  try {
    if (runAdmin) await addFixtureBlockedPhrase(browser, phrase);
    const owner = await ownerContext.newPage();
    const customer = await customerContext.newPage();
    const guest = await guestContext.newPage();
    const ownerCsrf = await signIn(owner, 'provider');
    const customerCsrf = await signIn(customer, 'customer');
    const before = await data(await owner.request.get('/v1/provider/workspace'));
    const workspace = await data(await owner.request.post('/v1/provider/workspace', {
      headers: mutation(ownerCsrf, before.version),
      data: { published: true, document: {
        name: 'کسب‌وکار آزمایشی برای نظر', owner_name: 'آراد آزمون', address: 'خیابان آزمون، پلاک ۱۲',
        neighborhood: 'تهران، محله آزمون',
        services: [{ id: '', name: 'خدمت آزمون', price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false }],
        week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '08:00', end: '20:00' }] })),
        exceptions: [],
      } },
    }));
    const username = encodeURIComponent(workspace.username);
    const reviewPath = `/v1/customer/businesses/${username}/review`;
    const listPath = `/v1/public/businesses/${username}/reviews`;
    const commentPath = `/v1/customer/businesses/${username}/comments`;
    const publicComments = `/v1/public/businesses/${username}/comments`;
    const summary = async () => data(await guest.request.get(listPath));
    const comments = async () => data(await guest.request.get(publicComments));
    const ownReview = async () => data(await customer.request.get(reviewPath));
    const initial = await ownReview();
    expect(initial.review).toBeNull();
    expect((await summary()).count).toBe(0);
    expect((await guest.request.put(reviewPath, { headers: mutation('no-session', 1), data: { rating: 5 } })).status()).toBe(401);

    if (runAdmin) {
      expect((await guest.request.get('/v1/admin/reviews/blocklist')).status()).toBe(403);
      const blocked = await customer.request.post(commentPath, {
        headers: mutation(customerCsrf), data: { comment: 'كيف آزمايشي' },
      });
      expect(blocked.status()).toBe(400);
      expect((await blocked.json()).code).toBe('reviews.comment_blocked');
    }

    await customer.goto('/business/@' + username);
    await customer.getByRole('tab', { name: 'نظرها', exact: true }).click();
    await customer.getByRole('button', { name: 'ثبت کامنت', exact: true }).click();
    await customer.getByRole('textbox', { name: 'متن کامنت', exact: true }).fill(comment);
    const submitted = customer.waitForResponse(r => r.url().endsWith('/comments') && r.request().method() === 'POST');
    await customer.getByRole('button', { name: 'ارسال کامنت', exact: true }).click();
    expect((await submitted).ok()).toBe(true);
    const second = 'این کامنت دوم همین حساب است';
    await data(await customer.request.post(commentPath, { headers: mutation(customerCsrf), data: { comment: second } }));
    const saved = await comments();
    expect(saved.count).toBe(2);
    expect(saved.items.some((x: {comment:string}) => x.comment === comment)).toBe(true);
    expect(saved.items.some((x: {comment:string}) => x.comment === second)).toBe(true);
    expect((await summary()).count).toBe(0);

    const editable = (await data(await customer.request.get(commentPath))).items.find((x: {comment:string}) => x.comment === comment);
    if (runAdmin) {
      const blockedEdit = await customer.request.patch(commentPath + '/' + editable.id, {
        headers: mutation(customerCsrf, editable.version), data: { comment: 'كيف آزمايشي' },
      });
      expect(blockedEdit.status()).toBe(400);
      expect((await blockedEdit.json()).code).toBe('reviews.comment_blocked');
    }

    await customer.getByRole('button', { name: 'امتیاز کلی بده', exact: true }).click();
    const fourStars = customer.getByRole('radio', { name: '۴ ستاره', exact: true });
    await fourStars.focus();
    await fourStars.press('Space');
    await expect(fourStars).toBeChecked();
    const rated = customer.waitForResponse(r => r.url().endsWith('/review') && r.request().method() === 'PUT');
    await customer.getByRole('button', { name: 'ثبت امتیاز', exact: true }).click();
    expect((await rated).ok()).toBe(true);
    const stars = await ownReview();
    expect(stars.review).toMatchObject({ rating: 4, verified_booking: false });
    expect(await summary()).toMatchObject({ count: 1, average: 4 });
    expect((await comments()).count).toBe(2);

    await guest.goto('/business/@' + username);
    await guest.getByRole('tab', { name: 'نظرها', exact: true }).click();
    await expect(guest.getByText(comment, { exact: true })).toBeVisible();
    expect(await guest.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

    const moderation = `/v1/provider/comments/${editable.id}/hide`;
    const items = (await data(await owner.request.get('/v1/provider/comments'))).items;
    const ownerVersion = items.find((x:{id:string}) => x.id === editable.id).version;
    await data(await owner.request.post(moderation, {
      headers: mutation(ownerCsrf, ownerVersion), data: { reason: 'حذف متن در آزمون مدیریت' },
    }));
    expect(await summary()).toMatchObject({ count: 1, average: 4 });
    expect(JSON.stringify(await comments())).not.toContain(comment);
    expect(JSON.stringify(await comments())).toContain(second);

    const latest = await ownReview();
    expect((await customer.request.delete(reviewPath, { headers: mutation(customerCsrf, latest.version) })).ok()).toBe(true);
    expect(await summary()).toMatchObject({ count: 0, average: 0, items: [] });
    expect(JSON.stringify(await comments())).toContain(second);
  } finally {
    await guestContext.close();
    await customerContext.close();
    await ownerContext.close();
  }
});
