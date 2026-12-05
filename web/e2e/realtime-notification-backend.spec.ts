import { expect, test, type APIRequestContext, type Page } from '@playwright/test';
import { randomInt, randomUUID } from 'node:crypto';

// Never targets production, an arbitrary staging host or a developer account.
// Start the repository's isolated test PostgreSQL/Redis and standard Playwright
// fixture (APP_ENV=test, SMS_PROVIDER=test) before opting in.
const origin = 'http://127.0.0.1:18080';
test.skip(process.env.VAGHTY_REAL_NOTIFICATION_CHAIN !== '1' || process.env.PLAYWRIGHT_EXPORT === '1',
  'opt in with the repository loopback OTP-test fixture');

const headers = (csrf?: string, version?: number) => ({
  Origin: origin,
  ...(csrf ? { 'X-CSRF-Token': csrf, 'Idempotency-Key': randomUUID() } : {}),
  ...(version ? { 'If-Match': `"${version}"` } : {}),
});
async function login(request: APIRequestContext, realm: 'provider' | 'customer') {
  const challengeResult = await request.post(`/v1/${realm}/auth/otp/request`, { headers: headers(), data: { phone: '091' + String(randomInt(100_000_000)).padStart(8, '0') } });
  expect(challengeResult.status(), 'OTP challenge creation returns HTTP 201').toBe(201);
  const challenge = await challengeResult.json() as { challenge_id: string; test_mode?: boolean };
  expect(challenge.test_mode, 'never continue outside the disposable OTP-test fixture').toBe(true);
  const verified = await request.post(`/v1/${realm}/auth/otp/verify`, { headers: headers(), data: { challenge_id: challenge.challenge_id, code: '123456' } });
  expect(verified.status(), 'OTP verification returns an authenticated profile').toBe(200);
  const profile = await verified.json() as { csrf_token: string; test_mode: boolean };
  expect(profile.test_mode).toBe(true);
  return profile.csrf_token;
}

async function settledEmptyInbox(page: Page) {
  // Ensure the initial inbox snapshot has settled before creating the event;
  // rows already present at sign-in intentionally do not become toasts.
  await page.getByRole('button', { name: 'اعلان‌ها', exact: true }).click();
  await expect(page.getByRole('dialog').getByRole('heading', { name: 'هنوز اعلانی نداری' })).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).toHaveCount(0);
}

function receivedSocketHints(page: Page, realm: 'provider' | 'customer') {
  const revisions: string[] = [];
  page.on('websocket', ws => {
    if (new URL(ws.url()).pathname !== `/v1/${realm}/notifications/stream`) return;
    ws.on('framereceived', ({ payload }) => {
      if (typeof payload !== 'string') return;
      const frame = JSON.parse(payload) as { event: string; revision?: string };
      if (frame.event === 'invalidate' && frame.revision) revisions.push(frame.revision);
    });
  });
  return revisions;
}

test('committed comment and reply reach the real WebSocket and clickable mobile notifications', async ({ browser }, testInfo) => {
  expect(testInfo.project.use.baseURL).toBe(origin);
  const owner = await browser.newContext({ baseURL: origin, viewport: { width: 320, height: 720 } });
  const visitor = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 } });
  try {
    const ownerCSRF = await login(owner.request, 'provider');
    const customerCSRF = await login(visitor.request, 'customer');
    const setup = await owner.request.post('/v1/provider/workspace', { headers: headers(ownerCSRF, 1), data: {
      published: true,
      document: {
        name: 'آرایشگاه آزمایشی اعلان', owner_name: 'آراد آزمون', address: 'خیابان آزمون، پلاک ۱۲', neighborhood: 'تهران، محلهٔ آزمون',
        services: [{ id: '', name: 'کوتاهی مو', price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false }],
        week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '09:00', end: '18:00' }] })), exceptions: [],
      },
    } });
    expect(setup.ok()).toBe(true);
    const { username } = await setup.json() as { username: string };
    // New workspaces use the public-site DNS label contract, including hyphens.
    expect(username).toMatch(/^[a-z][a-z0-9-]{1,28}[a-z0-9]$/);

    const provider = await owner.newPage();
    const providerHints = receivedSocketHints(provider, 'provider');
    await provider.goto('/provider/services/');
    await expect(provider.getByRole('heading', { name: 'خدمات و قیمت‌ها' })).toBeVisible();
    await settledEmptyInbox(provider);
    await expect.poll(() => providerHints.length, { timeout: 8000 }).toBeGreaterThan(0);
    const providerBaseline = providerHints.at(-1);
    const toasts = provider.getByRole('complementary', { name: 'اعلان‌های تازه' });
    await expect(toasts).toHaveCount(0);

    const posted = await visitor.request.post(`/v1/customer/businesses/${username}/comments`, {
      headers: headers(customerCSRF), data: { comment: 'کامنت آزمایشی برای بررسی اعلان لحظه‌ای.' },
    });
    expect(posted.ok()).toBe(true);
    const { id } = await posted.json() as { id: string };
    expect(id).toMatch(/^cmt_/);
    await expect.poll(() => providerHints.at(-1), { timeout: 8000 }).not.toBe(providerBaseline);
    const providerNotice = toasts.getByRole('link', { name: /کامنت تازه برای کسب‌وکار/ });
    await expect(providerNotice).toHaveAttribute('href', '/provider/profile/?review=' + id);
    await providerNotice.click();
    await expect(provider.getByRole('dialog', { name: 'گفت‌وگوی نظر' })).toBeVisible();

    const customer = await visitor.newPage();
    const customerHints = receivedSocketHints(customer, 'customer');
    await customer.goto('/account/');
    await settledEmptyInbox(customer);
    await expect.poll(() => customerHints.length, { timeout: 8000 }).toBeGreaterThan(0);
    const customerBaseline = customerHints.at(-1);
    const replied = await owner.request.post(`/v1/provider/comments/${id}/replies`, {
      headers: headers(ownerCSRF), data: { comment: 'پاسخ آزمایشی ثبت شد.' },
    });
    expect(replied.ok()).toBe(true);
    await expect.poll(() => customerHints.at(-1), { timeout: 8000 }).not.toBe(customerBaseline);
    const customerNotice = customer.getByRole('complementary', { name: 'اعلان‌های تازه' }).getByRole('link', { name: /پاسخ تازه به گفت‌وگوی تو/ });
    await expect(customerNotice).toHaveAttribute('href', `/business/@${username}?review=${id}`);
    await customerNotice.click();
    await expect(customer.getByRole('dialog', { name: 'گفت‌وگوی نظر' })).toBeVisible();
    await expect(customer.getByText('پاسخ آزمایشی ثبت شد.')).toBeVisible();
  } finally { await Promise.all([owner.close(), visitor.close()]); }
});
