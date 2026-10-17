import { test, expect, type Page } from '@playwright/test';
import { resolve, extname } from 'node:path';
import { readFile } from 'node:fs/promises';

test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve('out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve('out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try {
      await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' });
    } catch {
      await route.fulfill({ status: 404, body: '' });
    }
  });
});

async function fixture(page: Page, enabled = true, recovery = true) {
  const state = { enabled, recovery, delivered: 0 };
  const mutations: string[] = [];
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname;
    const method = route.request().method();
    if (method !== 'GET') mutations.push(path);
    const send = (json: unknown) => route.fulfill({ json });
    if (path.endsWith('/profile')) return send({ id: 'p1', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: false });
    if (path.endsWith('/workspace')) return send({ id: 's1', username: 'arad', version: 1, published: true, document: { name: 'آرایشگاه آراد', services: [], week: [], exceptions: [] } });
    if (path === '/v1/provider/campaigns' && method === 'GET') return send({
      available: 94, reserved: 3, price_rial: '10000', enabled: state.enabled, recovery_enabled: state.recovery,
      items: [{ id: 'cmp_old', title: 'پیام در حال پیگیری', message: 'سلام', client_ids: ['c1'], state: 'sending', version: 2, recipients: 2, accepted: 1, delivered: state.delivered, failed: 0, unresolved: 1, credits: 6 }],
    });
    if (path.endsWith('/campaigns/audience')) return send({ items: [{ id: 'c1', name: 'علی', consent: true, opted_out: false }] });
    if (path === '/v1/provider/campaigns' && method === 'POST') return send({ id: 'cmp_new', version: 1 });
    if (path.endsWith('/estimate')) return send({ recipients: 1, excluded: 0, credits: 3, token: 'proof', preview: 'آرایشگاه آراد\nسلام\nلغو: https://example.test/unsubscribe/' });
    return send({ items: [], unread_count: 0, revision: '1' });
  });
  return { state, mutations };
}

test('disabling after preview blocks new sends while delivery history keeps updating', async ({ page }, info) => {
  await page.clock.install();
  const f = await fixture(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/provider/campaigns/');
  await page.getByRole('checkbox', { name: 'انتخاب علی' }).check();
  await page.getByLabel('عنوان برای خودت').fill('دعوت دوباره');
  await page.getByLabel('متن پیام').fill('سلام');
  await page.getByRole('button', { name: 'ذخیره و بررسی هزینه' }).click();
  const send = page.getByRole('button', { name: 'تأیید و ارسال' });
  await expect(send).toBeEnabled();
  const history = page.locator('article').filter({ hasText: 'پیام در حال پیگیری' });
  await expect(history.locator('.money-stats div').filter({ hasText: 'رسیده' }).locator('strong')).toHaveText('0');

  f.state.enabled = false;
  f.state.delivered = 1;
  await page.clock.runFor(16000);
  await expect(send).toBeDisabled();
  await expect(page.getByText('پیگیری پیام‌های ارسال‌شده ادامه دارد؛ پذیرش و رسیدن پیام را در سابقه ببین.')).toBeVisible();
  await expect(history.locator('.money-stats div').filter({ hasText: 'رسیده' }).locator('strong')).toHaveText('1');
  await page.getByText('افزایش اعتبار پیامک', { exact: true }).click();
  await expect(page.getByRole('button', { name: 'خرید اعتبار' })).toBeDisabled();
  expect(f.mutations).toEqual(['/v1/provider/campaigns']);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath('campaign-admission-paused.png'), fullPage: true });
});

test('disabled environment without credentials preserves readable history and explains recovery', async ({ page }, info) => {
  const f = await fixture(page, false, false);
  await page.setViewportSize({ width: 320, height: 844 });
  await page.goto('/provider/campaigns/');
  await expect(page.getByText('خرید اعتبار و ارسال تازه متوقف است. پیام‌های در صف تا فعال‌شدن دوباره متوقف می‌مانند.')).toBeVisible();
  await expect(page.getByText('پیگیری خودکار در این محیط فعال نیست. برای پیام‌های نامشخص با پشتیبانی هماهنگ کن.')).toBeVisible();
  await expect(page.getByText('پیام در حال پیگیری', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'ذخیره و بررسی هزینه' })).toBeDisabled();
  await expect(page.getByRole('checkbox', { name: 'انتخاب علی' })).toBeDisabled();
  expect(f.mutations).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath('campaign-recovery-unavailable.png'), fullPage: true });
});
