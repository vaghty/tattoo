import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import type { MediaFeed, MediaItem } from '../lib/api/contract';

// A local PNG only; these fixtures never call the media server or a vendor.
const image = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aY9sAAAAASUVORK5CYII=', 'base64');
const existing: MediaItem = { id: 'content_existing', media_id: 'media_existing', kind: 'post', caption: 'نمونه‌کار موجود', archived: false, version: 7, created_at: '2026-10-17T06:00:00Z', expires_at: null };
type Command = { path: string; method: string; key: string | undefined; version: string | undefined; body: unknown };

test.beforeEach(async ({ page }) => {
  test.skip(process.env.PLAYWRIGHT_EXPORT !== '1', 'Uses the static export and intercepted API only.');
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/plain', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
});

async function fixture(page: Page, mode: 'create' | 'delete' | 'avatar') {
  const feed: MediaFeed = { avatar_media_id: mode === 'avatar' ? 'media_avatar' : '', version: 11, items: mode === 'delete' ? [{ ...existing }] : [] };
  const uploads: { key: string | undefined; hasFile: boolean; contentType: string }[] = [], commands: Command[] = [];
  const committed = new Set<string>();
  let creates = 0;
  await page.route('**/v1/**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname, method = request.method();
    const send = (json: unknown, status = 200) => route.fulfill({ status, json });
    if (path === '/v1/provider/profile') return send({ id: 'provider_profile_fixture', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'fixture-csrf', memberships: [], test_mode: true });
    if (path === '/v1/provider/workspace') return send({ id: 'business_profile_fixture', username: 'profile_fixture', version: 1, published: true, document: { name: 'آرایشگاه آزمون', owner_name: 'آراد', neighborhood: 'تهران', address: 'نشانی نمونه', services: [], week: [], exceptions: [] } });
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path === '/v1/provider/notifications') return send({ items: [], unread_count: 0, next_cursor: '' });
    if (path.startsWith('/v1/provider/media/') && method === 'GET') return route.fulfill({ contentType: 'image/png', body: image });
    if (path === '/v1/provider/content' && method === 'GET') return send(feed);
    if (path === '/v1/provider/media' && method === 'POST') {
      const bytes = request.postDataBuffer(), contentType = request.headers()['content-type'] ?? '';
      uploads.push({ key: request.headers()['idempotency-key'], hasFile: Boolean(bytes?.includes(image) && bytes.includes(Buffer.from('filename="portfolio.png"'))), contentType });
      // The fake server has accepted the asset before the first response is lost.
      if (uploads.length === 1) return route.abort('failed');
      return send({ id: 'media_uploaded', width: 1, height: 1, url: '/v1/provider/media/media_uploaded' });
    }
    if (method !== 'GET' && (path === '/v1/provider/content' || path === '/v1/provider/content/' + existing.id || path === '/v1/provider/avatar')) {
      const command: Command = { path, method, key: request.headers()['idempotency-key'], version: request.headers()['if-match'], body: request.postData() ? request.postDataJSON() : undefined };
      commands.push(command);
      // Commit once per key, then return the original result for the exact retry.
      if (!committed.has(command.key ?? '')) {
        committed.add(command.key ?? '');
        if (path === '/v1/provider/content' && method === 'POST') {
          creates++;
          feed.items.push({ ...existing, id: 'content_created', media_id: 'media_uploaded', caption: 'پیش‌نویس نگه‌داشته', version: 1 });
        } else if (path === '/v1/provider/content/' + existing.id && method === 'DELETE') feed.items = [];
        else if (path === '/v1/provider/avatar') { feed.avatar_media_id = ''; feed.version++; }
        return route.abort('failed');
      }
      if (method === 'DELETE') return route.fulfill({ status: 204 });
      return path === '/v1/provider/avatar' ? send({ avatar_media_id: feed.avatar_media_id, version: feed.version }) : send({ id: 'content_created', version: 1 });
    }
    return send({ code: 'fixture.unexpected', message: 'درخواست خارج از این سناریو است.', request_id: 'profile-fixture' }, 404);
  });
  return { feed, uploads, commands, committed, creates: () => creates };
}

test('lazy profile editor retains a dirty draft and upload/create keys after lost responses', async ({ page }, info) => {
  const f = await fixture(page, 'create');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/provider/profile/');
  await page.getByRole('button', { name: 'نمونه‌کار تازه', exact: true }).click();
  const dialog = page.getByRole('dialog'), caption = dialog.getByRole('textbox', { name: 'توضیح', exact: true }), file = dialog.getByLabel('انتخاب عکس');
  await file.setInputFiles({ name: 'portfolio.png', mimeType: 'image/png', buffer: image });
  await caption.fill('پیش‌نویس نگه‌داشته');
  await caption.blur();
  await expect(caption).toHaveValue('پیش‌نویس نگه‌داشته');
  await dialog.getByRole('button', { name: 'ذخیره', exact: true }).click();
  const retry = dialog.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست', exact: true });
  await expect(retry).toBeVisible();
  await expect(file).toBeDisabled(); await expect(caption).toBeDisabled();
  await page.keyboard.press('Escape'); await expect(dialog).toBeVisible();
  expect(f.uploads).toHaveLength(1); expect(f.commands).toHaveLength(0);

  await retry.click();
  await expect.poll(() => f.commands.length).toBe(1);
  await expect(retry).toBeVisible(); await expect(caption).toBeDisabled();
  expect(f.uploads).toHaveLength(2);
  expect(f.uploads[0].key).toBeTruthy(); expect(f.uploads[1].key).toBe(f.uploads[0].key);
  expect(f.uploads.every(upload => upload.hasFile && upload.contentType.startsWith('multipart/form-data; boundary='))).toBe(true);
  await dialog.getByRole('button', { name: 'بستن', exact: true }).click();
  await page.keyboard.press('Escape');
  await expect(retry).toBeVisible();
  expect(f.uploads).toHaveLength(2);
  expect(f.commands).toHaveLength(1);
  await page.screenshot({ path: info.outputPath('profile-create-unknown-390.png'), fullPage: true });

  await retry.click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'ویرایش نمونه‌کار پیش‌نویس نگه‌داشته', exact: true })).toBeVisible();
  expect(f.uploads).toHaveLength(2); // The accepted asset is reused after the content response is lost.
  expect(f.commands).toHaveLength(2); expect(f.commands[0].key).toBeTruthy();
  expect(f.commands[0]).toEqual(f.commands[1]);
  expect(f.commands[0]).toMatchObject({ path: '/v1/provider/content', method: 'POST', body: { media_id: 'media_uploaded', kind: 'post', caption: 'پیش‌نویس نگه‌داشته' } });
  expect(f.commands[0].key).not.toBe(f.uploads[0].key);
  expect(f.creates()).toBe(1); expect(f.feed.items).toHaveLength(1);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});

test('closing a dirty media composer only offers to discard and never publishes', async ({ page }) => {
  const f = await fixture(page, 'create');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/provider/profile/');
  const opener = page.getByRole('button', { name: 'نمونه‌کار تازه', exact: true });
  await opener.click();
  const dialog = page.getByRole('dialog'), caption = dialog.getByRole('textbox', { name: 'توضیح', exact: true });
  await dialog.getByLabel('انتخاب عکس').setInputFiles({ name: 'portfolio.png', mimeType: 'image/png', buffer: image });
  await caption.fill('نمونه‌کار منتشرنشده');

  const prompts: string[] = [];
  let discard = false;
  page.on('dialog', async confirmation => {
    prompts.push(confirmation.message());
    if (discard) await confirmation.accept();
    else await confirmation.dismiss();
  });
  const close = dialog.getByRole('button', { name: 'بستن', exact: true });
  await close.click();
  // Count either signal so that the original accidental upload fails immediately.
  await expect.poll(() => prompts.length + f.uploads.length).toBe(1);
  expect(f.uploads).toHaveLength(0);
  expect(f.commands).toHaveLength(0);
  expect(prompts[0]).toContain('ذخیره نشده');
  await expect(caption).toHaveValue('نمونه‌کار منتشرنشده');

  const overlay = await page.locator('.app-dialog-overlay').boundingBox();
  const panel = await dialog.boundingBox();
  expect(overlay).not.toBeNull();
  expect(panel!.y).toBeGreaterThan(overlay!.y + 4);
  await page.mouse.click(overlay!.x + 4, overlay!.y + 4);
  await expect(dialog).toBeVisible();
  expect(prompts).toHaveLength(1);
  expect(f.uploads).toHaveLength(0);
  expect(f.commands).toHaveLength(0);

  discard = true;
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(opener).toBeFocused();
  expect(prompts).toHaveLength(2);
  expect(f.uploads).toHaveLength(0);
  expect(f.commands).toHaveLength(0);
  expect(f.feed.items).toHaveLength(0);
});

test('existing content deletion retries the original DELETE and version after a lost response', async ({ page }) => {
  const f = await fixture(page, 'delete');
  await page.goto('/provider/profile/');
  await page.getByRole('button', { name: 'ویرایش نمونه‌کار ' + existing.caption, exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByRole('button', { name: 'حذف', exact: true }).click();
  await dialog.getByRole('button', { name: 'تأیید حذف محتوا', exact: true }).click();
  const retry = dialog.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست', exact: true });
  await expect(retry).toBeVisible();
  await expect(dialog.getByRole('textbox', { name: 'توضیح', exact: true })).toBeDisabled();
  await dialog.getByRole('button', { name: 'بستن', exact: true }).click(); await expect(dialog).toBeVisible();
  await retry.click();
  await expect(dialog).toHaveCount(0); await expect(page.locator('.portfolio-item')).toHaveCount(0);
  expect(f.commands).toHaveLength(2); expect(f.commands[0].key).toBeTruthy();
  expect(f.commands[0]).toEqual(f.commands[1]);
  expect(f.commands[0]).toMatchObject({ path: '/v1/provider/content/' + existing.id, method: 'DELETE', version: '"7"' });
  expect(f.uploads).toHaveLength(0); expect(f.committed.size).toBe(1);
});

test('avatar clear keeps its original empty-media command and feed version after a lost response', async ({ page }) => {
  const f = await fixture(page, 'avatar');
  await page.goto('/provider/profile/');
  await expect(page.locator('.social-avatar img')).toBeVisible();
  await page.getByRole('button', { name: 'تغییر عکس پروفایل', exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByRole('button', { name: 'حذف عکس پروفایل', exact: true }).click();
  const retry = dialog.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست', exact: true });
  await expect(retry).toBeVisible();
  await page.keyboard.press('Escape'); await expect(dialog).toBeVisible();
  await retry.click();
  await expect(dialog).toHaveCount(0); await expect(page.locator('.social-avatar img')).toHaveCount(0);
  expect(f.commands).toHaveLength(2); expect(f.commands[0].key).toBeTruthy();
  expect(f.commands[0]).toEqual(f.commands[1]);
  expect(f.commands[0]).toMatchObject({ path: '/v1/provider/avatar', method: 'POST', version: '"11"', body: { media_id: '' } });
  expect(f.uploads).toHaveLength(0); expect(f.feed.version).toBe(12); expect(f.committed.size).toBe(1);
});
