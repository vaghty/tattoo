import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import type { MediaFeed, Workspace } from '../lib/api/contract';

const image = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGOY66QIAAKAAQFUR7M4AAAAAElFTkSuQmCC', 'base64');
const photo = { name: 'barber.png', mimeType: 'image/png', buffer: image };
const choose = 'انتخاب عکس کسب‌وکار';
const cardName = 'عکس کسب‌وکار (اختیاری)';

test.beforeEach(async ({ page }) => {
  test.skip(process.env.PLAYWRIGHT_EXPORT !== '1', 'Uses the static export and intercepted API only.');
  const output = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out');
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(output, '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(output + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/plain', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream',
      headers: extname(file) === '.html' ? { 'content-security-policy': "img-src 'self' data:" } : undefined }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
});

async function fixture(page: Page, empty = false, firstAvatar: 'lost' | 'stale' = 'lost') {
  let workspace: Workspace = {
    id: empty ? '' : 'shop_avatar_fixture', username: empty ? '' : 'arad-shop', version: 1, published: false,
    document: {
      name: empty ? '' : 'آراد', owner_name: empty ? '' : 'آراد', address: empty ? '' : 'خیابان اول', neighborhood: empty ? '' : 'تهران',
      services: [{ id: 'hair', name: 'کوتاهی مو', price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false }],
      week: [{ day: 6, intervals: [{ start: '09:00', end: '18:00' }] }], exceptions: [],
    },
  };
  const feed: MediaFeed = { avatar_media_id: '', version: 11, items: [] };
  const writes: Array<{ path: string; key?: string; version?: string; body: unknown }> = [];
  let reads = 0;
  let firstAvatarAttempt = true;
  await page.route('**/v1/**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname, method = request.method();
    const send = (json: unknown, status = 200) => route.fulfill({ status, json });
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path === '/v1/provider/profile') return send({ id: 'provider_fixture', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'fixture-csrf', memberships: [], test_mode: true });
    if (path === '/v1/provider/workspace' && method === 'GET') return send(workspace);
    if (path === '/v1/provider/content' && method === 'GET') { reads++; return send(feed); }
    if (path === '/v1/provider/media/media_avatar' && method === 'GET') return route.fulfill({ contentType: 'image/png', body: image });
    if (method === 'GET') return send({ items: [], unread_count: 0 });
    const body = path === '/v1/provider/media' ? Boolean(request.postDataBuffer()?.includes(image)) : request.postDataJSON();
    writes.push({ path, key: request.headers()['idempotency-key'], version: request.headers()['if-match'], body });
    if (path === '/v1/provider/workspace') {
      workspace = { ...workspace, ...request.postDataJSON(), id: 'shop_avatar_fixture', username: 'arad-shop', version: workspace.version + 1 };
      return send(workspace);
    }
    if (path === '/v1/provider/media') return send({ id: 'media_avatar', width: 1, height: 1, url: '/v1/provider/media/media_avatar' });
    if (path === '/v1/provider/avatar') {
      if (firstAvatarAttempt) {
        firstAvatarAttempt = false;
        feed.version = 12;
        if (firstAvatar === 'stale') return send({ code: 'media.stale', message: 'نسخهٔ عکس تغییر کرده است.' }, 412);
        feed.avatar_media_id = 'media_avatar';
        return route.abort('failed');
      }
      feed.avatar_media_id = 'media_avatar';
      return send({ avatar_media_id: feed.avatar_media_id, version: ++feed.version });
    }
    return send({ code: 'fixture.unexpected', message: 'درخواست خارج از این سناریو است.' }, 404);
  });
  return { writes, reads: () => reads, workspace: () => workspace };
}

test('show optional photo only after workspace setup; Skip never reads or writes media and no photo is required to publish', async ({ page }) => {
  const f = await fixture(page, true);
  await page.goto('/provider/setup/');
  await expect(page.getByRole('heading', { name: cardName })).toHaveCount(0);
  await page.getByLabel('نام آرایشگاه (ضروری)', { exact: true }).fill('آراد');
  await page.getByLabel('شهر و محله (ضروری)', { exact: true }).fill('تهران');
  await page.getByLabel('آدرس دقیق (ضروری)', { exact: true }).fill('خیابان اول');
  await page.getByRole('button', { name: 'ادامه', exact: true }).click();
  const card = page.getByRole('region', { name: cardName });
  await expect(card).toBeVisible();
  expect(f.workspace().id).toBeTruthy();
  await card.getByRole('button', { name: 'بعداً', exact: true }).click();
  await expect(card).toHaveCount(0);
  expect(f.reads()).toBe(0);
  expect(f.writes.every(write => write.path === '/v1/provider/workspace')).toBe(true);
  // A workspace with bookable hours and a service opens the publication checklist directly.
  expect(f.workspace().published).toBe(false);
  expect(f.writes).toHaveLength(1);
  await page.getByRole('button', { name: 'انتشار صفحهٔ آرایشگاه', exact: true }).click();
  await expect.poll(() => f.workspace().published).toBe(true);
  expect(f.reads()).toBe(0);
  expect(f.writes.every(write => write.path === '/v1/provider/workspace')).toBe(true);
});

test('preview is local until explicit Save, discard is safe, and lost avatar response reuses the command', async ({ page }) => {
  const f = await fixture(page);
  await page.setViewportSize({ width: 320, height: 844 });
  await page.goto('/provider/setup/');
  const trigger = page.getByRole('button', { name: choose, exact: true });
  await expect(trigger).toBeVisible();
  expect(f.reads()).toBe(0);
  await trigger.click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('انتخاب عکس', { exact: true }).setInputFiles(photo);
  const preview = dialog.getByAltText('پیش‌نمایش تصویر انتخاب‌شده');
  await expect(preview).toBeVisible();
  await expect.poll(() => preview.evaluate(img => (img as HTMLImageElement).naturalWidth)).toBe(1);
  expect(f.writes).toHaveLength(0);
  await page.keyboard.press('Escape');
  await dialog.getByRole('button', { name: 'دور ریختن تغییرات', exact: true }).click();
  await expect(dialog).toHaveCount(0);
  await expect(trigger).toBeFocused();
  expect(f.writes).toHaveLength(0);

  await trigger.click();
  await dialog.getByLabel('انتخاب عکس', { exact: true }).setInputFiles(photo);
  await dialog.getByRole('button', { name: 'ذخیرهٔ عکس پروفایل', exact: true }).click();
  const retry = dialog.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست', exact: true });
  await expect(retry).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(dialog).toBeVisible();
  await retry.click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText('عکس کسب‌وکار ذخیره شد.')).toBeVisible();
  expect(f.workspace().published).toBe(false);
  expect(f.writes.map(write => write.path)).toEqual(['/v1/provider/media', '/v1/provider/avatar', '/v1/provider/avatar']);
  expect(f.writes[0]).toMatchObject({ body: true });
  expect(f.writes[1]).toMatchObject({ version: '"11"', body: { media_id: 'media_avatar' } });
  expect(f.writes[1].key).toBeTruthy();
  expect(f.writes[2]).toEqual(f.writes[1]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});

test('standalone services and hours never show or read the onboarding avatar', async ({ page }) => {
  const f = await fixture(page);
  for (const path of ['/provider/services/', '/provider/hours/']) {
    await page.goto(path);
    await expect(page.getByRole('main')).toBeVisible();
    await expect(page.getByRole('heading', { name: cardName })).toHaveCount(0);
  }
  expect(f.reads()).toBe(0);
  expect(f.writes).toHaveLength(0);
});

test('stale avatar version refreshes read-only; a fresh write needs another explicit Save', async ({ page }) => {
  const f = await fixture(page, false, 'stale');
  await page.goto('/provider/setup/');
  await page.getByRole('button', { name: choose, exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('انتخاب عکس', { exact: true }).setInputFiles(photo);
  await dialog.getByRole('button', { name: 'ذخیرهٔ عکس پروفایل', exact: true }).click();
  await dialog.getByRole('button', { name: 'خواندن نسخهٔ تازه', exact: true }).click();
  await expect.poll(f.reads).toBe(2);
  await expect(dialog.getByLabel('انتخاب عکس', { exact: true })).toBeVisible();
  expect(f.writes.map(write => write.path)).toEqual(['/v1/provider/media', '/v1/provider/avatar']);
  expect(f.writes[1].version).toBe('"11"');

  await dialog.getByLabel('انتخاب عکس', { exact: true }).setInputFiles(photo);
  await dialog.getByRole('button', { name: 'ذخیرهٔ عکس پروفایل', exact: true }).click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes[3]).toMatchObject({ path: '/v1/provider/avatar', version: '"12"' });
  expect(f.writes[3].key).not.toBe(f.writes[1].key);
  expect(f.workspace().published).toBe(false);
});

test('a corrupt photo cannot enable Save or start a media command', async ({ page }) => {
  const f = await fixture(page);
  await page.goto('/provider/setup/');
  await page.getByRole('button', { name: choose, exact: true }).click();
  const dialog = page.getByRole('dialog');
  const corrupt = { ...photo, buffer: image.subarray(0, 24) };
  await dialog.getByLabel('انتخاب عکس', { exact: true }).setInputFiles(corrupt);
  await expect(dialog.getByRole('alert')).toContainText('عکس قابل پیش‌نمایش نیست');
  await expect(dialog.getByRole('button', { name: 'ذخیرهٔ عکس پروفایل', exact: true })).toBeDisabled();
  expect(f.writes).toHaveLength(0);
});
