import { expect, test } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { premiumFixture, workspace } from './helpers/premium-fixture';

test('discovery displays only usable public avatar links and keeps photos out of its offline list', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await premiumFixture(page);
  const avatar = 'img_' + '1'.repeat(26);
  const missing = 'img_' + '2'.repeat(26);
  const entry = (username: string, name: string, avatar_media_id?: string) => ({
    ...workspace, id: username, username, document: { ...workspace.document, name }, avatar_media_id,
  });
  const imageReads: string[] = [], contentReads: string[] = [];
  let networkAvailable = true;
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if (path === '/v1/public/content') contentReads.push(path);
  });
  await page.route('**/v1/public/businesses?**', route => networkAvailable ? route.fulfill({ json: [
    entry('arad', 'آرایشگاه آراد', avatar),
    entry('bahar', 'بهار', missing),
    {...entry('saba', 'صبا'),business_type:'tattoo'},
    entry('navid', 'نوید', 'https://invalid.example/non-avatar.png'),
  ] }) : route.abort('internetdisconnected'));
  await page.route('**/v1/public/media/*', async route => {
    const path = new URL(route.request().url()).pathname;
    imageReads.push(path);
    if (path !== '/v1/public/media/' + avatar) return route.fulfill({ status: 404, body: '' });
    return route.fulfill({ body: await readFile('public/icon-192.png'), contentType: 'image/png' });
  });

  await page.goto('/discover/');
  const card = (name: string) => page.locator('.discover-card').filter({ has: page.getByRole('heading', { name, exact: true }) });
  const image = card('آرایشگاه آراد').locator('img');
  await expect(image).toHaveAttribute('src', '/v1/public/media/' + avatar);
  await expect(image).toHaveAttribute('loading', 'lazy');
  await expect(image).toHaveAttribute('alt', '');
  await expect.poll(() => image.evaluate(node => (node as HTMLImageElement).naturalWidth)).toBeGreaterThan(0);
  await expect(card('آرایشگاه آراد')).toHaveAttribute('href', '/business/@arad');

  await card('بهار').scrollIntoViewIfNeeded();
  await expect(card('بهار').locator('.discover-card-initial')).toHaveText('ب');
  await expect(card('بهار').locator('img')).toHaveCount(0);
  await expect(card('صبا').locator('.discover-card-initial')).toHaveText('ص');
  await expect(card('نوید').locator('.discover-card-initial')).toHaveText('ن');
  await expect(card('صبا').locator('img')).toHaveCount(0);
  await expect(card('نوید').locator('img')).toHaveCount(0);
  expect([...new Set(imageReads)].sort()).toEqual(['/v1/public/media/' + avatar, '/v1/public/media/' + missing]);
  expect(contentReads).toEqual([]);

  await expect(card('صبا')).toContainText('نمونه‌کار و مشاورهٔ تتو');
  const cached = await page.evaluate(() => localStorage.getItem('vaghty-public-directory-1'));
  expect(cached).toContain('آرایشگاه آراد');
  expect(cached).not.toContain('avatar_media_id');
  expect(cached).not.toContain(avatar);
  expect(cached).not.toContain(missing);

  networkAvailable = false;
  const previousImageReads = imageReads.length;
  await page.reload();
  const cachedDirectory = page.getByLabel('فهرست عمومی ذخیره‌شده');
  await expect(cachedDirectory.getByRole('heading', { name: 'آرایشگاه آراد' })).toBeVisible();
  await expect(cachedDirectory.locator('img')).toHaveCount(0);
  await expect(cachedDirectory).toContainText('استودیوی تتو');
  await expect(cachedDirectory.getByRole('link')).toHaveCount(0);
  expect(imageReads.length).toBe(previousImageReads);
});
