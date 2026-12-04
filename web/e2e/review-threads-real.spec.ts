import { randomInt, randomUUID } from 'node:crypto';
import { expect, test, type APIResponse, type Page } from '@playwright/test';

const origin = 'http://127.0.0.1:18080';
const headers = (csrf: string, version?: number) => ({
  Origin: origin, 'X-CSRF-Token': csrf, 'Idempotency-Key': randomUUID(),
  ...(version === undefined ? {} : { 'If-Match': '"' + version + '"' }),
});
async function data(response: APIResponse) {
  expect(response.ok(), await response.text()).toBe(true);
  return response.json();
}
async function signIn(page: Page, realm: 'customer' | 'provider') {
  const challenge = await data(await page.request.post(`/v1/${realm}/auth/otp/request`, {
    headers: { Origin: origin }, data: { phone: '091' + String(randomInt(100_000_000)).padStart(8, '0') },
  }));
  expect(challenge.test_mode, 'requires the isolated test SMS provider').toBe(true);
  const profile = await data(await page.request.post(`/v1/${realm}/auth/otp/verify`, {
    headers: { Origin: origin }, data: { challenge_id: challenge.challenge_id, code: '123456' },
  }));
  expect(profile.test_mode).toBe(true);
  return profile.csrf_token as string;
}

test('real browser and PostgreSQL: another customer and the owner discuss a review without changing the rating', async ({ browser }) => {
  const options = { baseURL: origin, viewport: { width: 390, height: 844 }, locale: 'fa-IR', serviceWorkers: 'block' as const };
  const ownerContext = await browser.newContext(options);
  const writerContext = await browser.newContext(options);
  const readerContext = await browser.newContext(options);
  const guestContext = await browser.newContext(options);
  try {
    const owner = await ownerContext.newPage();
    const writer = await writerContext.newPage();
    const reader = await readerContext.newPage();
    const guest = await guestContext.newPage();
    const ownerCsrf = await signIn(owner, 'provider');
    const writerCsrf = await signIn(writer, 'customer');
    const readerCsrf = await signIn(reader, 'customer');
    const before = await data(await owner.request.get('/v1/provider/workspace'));
    const workspace = await data(await owner.request.post('/v1/provider/workspace', {
      headers: headers(ownerCsrf, before.version),
      data: { published: true, document: {
        name: 'کسب‌وکار آزمایشی گفت‌وگو', owner_name: 'آراد آزمون', address: 'خیابان آزمون، پلاک ۱۲',
        neighborhood: 'تهران، محله آزمون',
        services: [{ id: '', name: 'خدمت آزمون', price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false }],
        week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '08:00', end: '20:00' }] })),
        exceptions: [],
      } },
    }));
    const username = encodeURIComponent(workspace.username);
    const review = `/v1/customer/businesses/${username}/review`;
    const list = `/v1/public/businesses/${username}/reviews`;
    const current = await data(await writer.request.get(review));
    await data(await writer.request.put(review, {
      headers: headers(writerCsrf, current.version), data: { rating: 5 },
    }));
    const top = `/v1/customer/businesses/${username}/comments`;
    const text = 'کامنت اصلی برای گفت‌وگو';
    await data(await writer.request.post(top, { headers: headers(writerCsrf), data: { comment: text } }));
    const root = (await data(await writer.request.get(top))).items.find((comment: {comment:string}) => comment.comment === text);
    expect(root.id).toBeTruthy();
    const customer = `/v1/customer/businesses/${username}/comments/${root.id}/replies`;
    const mainThread = `/v1/public/businesses/${username}/comments/${root.id}/replies`;
    const provider = `/v1/provider/comments/${root.id}/replies`;
    const thread = async () => data(await guest.request.get(mainThread));

    expect((await guest.request.post(customer, { headers: headers('guest'), data: { comment: 'ورود لازم است' } })).status()).toBe(401);
    await reader.goto('/business/@' + username);
    await reader.getByRole('tab', { name: 'نظرها', exact: true }).click();
    await reader.getByRole('button', { name: /^گفت‌وگو/ }).click();
    const readerPanel = reader.getByRole('dialog', { name: 'گفت‌وگوی نظر' });
    await expect(readerPanel).toBeVisible();
    const question = 'ساعت خلوت چه موقع است؟';
    await readerPanel.getByRole('textbox', { name: 'متن پاسخ', exact: true }).fill(question);
    const posted = reader.waitForResponse(r => r.url().endsWith('/replies') && r.request().method() === 'POST');
    await readerPanel.getByRole('button', { name: 'ارسال پاسخ', exact: true }).click();
    expect((await posted).ok()).toBe(true);
    const first = (await thread()).items[0];
    expect(first).toMatchObject({ comment: question, role: 'customer' });
    expect(first).not.toHaveProperty('version');

    await owner.goto('/provider/profile/');
    await owner.getByRole('button', { name: 'مدیریت نظرها', exact: true }).click();
    await owner.getByRole('button', { name: /^گفت‌وگو/ }).click();
    const ownerPanel = owner.getByRole('dialog', { name: 'گفت‌وگوی نظر' });
    await expect(ownerPanel).toBeVisible();
    await ownerPanel.getByRole('button', { name: 'پاسخ', exact: true }).click();
    const answer = 'صبح‌ها بیشتر وقت داریم.';
    await ownerPanel.getByRole('textbox', { name: 'متن پاسخ', exact: true }).fill(answer);
    const answered = owner.waitForResponse(r => r.url().endsWith('/replies') && r.request().method() === 'POST');
    await ownerPanel.getByRole('button', { name: 'ارسال پاسخ', exact: true }).click();
    expect((await answered).ok()).toBe(true);
    const replies = await thread();
    expect(replies.count).toBe(2);
    expect(replies.items.find((reply: { role: string }) => reply.role === 'provider')).toMatchObject({ comment: answer, reply_to_id: first.id });
    await reader.reload();
    await reader.getByRole('tab', { name: 'نظرها', exact: true }).click();
    await reader.getByRole('button', { name: /^گفت‌وگو/ }).click();
    await expect(readerPanel.getByText(answer, { exact: true })).toBeVisible();
    expect(await reader.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

    const readerPage = await data(await reader.request.get(customer));
    const own = readerPage.items.find((reply: { id: string }) => reply.id === first.id);
    expect(own.mine).toBe(true);
    const providerPage = await data(await owner.request.get(provider));
    const official = providerPage.items.find((reply: { role: string }) => reply.role === 'provider');
    expect((await reader.request.patch(customer + '/' + official.id, {
      headers: headers(readerCsrf, official.version), data: { comment: 'نباید مجاز باشد' },
    })).status()).toBe(404);
    expect((await reader.request.delete(customer + '/' + first.id, { headers: headers(readerCsrf, own.version) })).ok()).toBe(true);
    const after = await thread();
    expect(after.items.find((reply: { id: string }) => reply.id === first.id)).toMatchObject({ state: 'deleted', comment: '' });
    expect(after.items.find((reply: { id: string }) => reply.id === official.id)).toMatchObject({ reply_to_id: first.id, comment: answer });
    expect(await data(await guest.request.get(list))).toMatchObject({ count: 1, average: 5 });
  } finally {
    await guestContext.close();
    await readerContext.close();
    await writerContext.close();
    await ownerContext.close();
  }
});
