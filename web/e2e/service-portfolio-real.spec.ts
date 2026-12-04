import { randomInt, randomUUID } from 'node:crypto';
import { expect, test, type APIResponse } from '@playwright/test';

const origin = 'http://127.0.0.1:18080';
const headers = (csrf: string, version?: number) => ({
  Origin: origin, 'X-CSRF-Token': csrf, 'Idempotency-Key': randomUUID(),
  ...(version === undefined ? {} : { 'If-Match': '"' + version + '"' }),
});
async function data(response: APIResponse) {
  expect(response.ok(), await response.text()).toBe(true);
  return response.json();
}

test('real browser and PostgreSQL: one post lives in both galleries and remains in global posts', async ({ browser }) => {
  const ownerContext = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 }, locale: 'fa-IR', serviceWorkers: 'block' });
  const guestContext = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 }, locale: 'fa-IR', serviceWorkers: 'block' });
  try {
    const owner = await ownerContext.newPage();
    const guest = await guestContext.newPage();
    const challenge = await data(await owner.request.post('/v1/provider/auth/otp/request', {
      headers: { Origin: origin }, data: { phone: '091' + String(randomInt(100_000_000)).padStart(8, '0') },
    }));
    expect(challenge.test_mode, 'requires the isolated test SMS provider').toBe(true);
    const auth = await data(await owner.request.post('/v1/provider/auth/otp/verify', {
      headers: { Origin: origin }, data: { challenge_id: challenge.challenge_id, code: '123456' },
    }));
    expect(auth.test_mode).toBe(true);
    const csrf = auth.csrf_token as string;
    const before = await data(await owner.request.get('/v1/provider/workspace'));
    const names = ['کوتاهی برای آزمون', 'رنگ برای آزمون'];
    const caption = 'یک نمونه‌کار مشترک';
    const workspace = await data(await owner.request.post('/v1/provider/workspace', {
      headers: headers(csrf, before.version),
      data: { published: true, document: {
        name: 'گالری آزمون', owner_name: 'آراد آزمون', address: 'خیابان آزمون، پلاک ۱۲',
        neighborhood: 'تهران، محله آزمون',
        services: names.map(name => ({ id: '', name, price_rial: '3000000', duration_minutes: 30, deposit_percent: 0, archived: false })),
        week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '08:00', end: '20:00' }] })),
        exceptions: [],
      } },
    }));
    const ids = workspace.document.services.map((service: { id: string }) => service.id) as string[];
    await owner.goto('/provider/profile/');
    await owner.getByRole('button', { name: 'نمونه‌کار تازه', exact: true }).click();
    const pixels = await owner.evaluate(() => {
      const canvas = document.createElement('canvas');
      canvas.width = canvas.height = 256;
      const paint = canvas.getContext('2d')!;
      paint.fillStyle = '#d04822';
      paint.fillRect(0, 0, 256, 256);
      return canvas.toDataURL('image/png').split(',')[1];
    });
    await owner.getByLabel('انتخاب عکس').setInputFiles({ name: 'portfolio.png', mimeType: 'image/png', buffer: Buffer.from(pixels, 'base64') });
    await owner.getByRole('textbox', { name: 'توضیح', exact: true }).fill(caption);
    for (const name of names) await owner.getByRole('checkbox', { name, exact: true }).check();
    const create = owner.waitForResponse(r => r.url().endsWith('/v1/provider/content') && r.request().method() === 'POST');
    await owner.getByRole('button', { name: 'ذخیره', exact: true }).click();
    expect((await create).ok()).toBe(true);
    await expect(owner.getByRole('button', { name: 'ویرایش نمونه‌کار ' + caption, exact: true })).toBeVisible();

    const owned = await data(await owner.request.get('/v1/provider/content'));
    const post = owned.items.find((item: { caption: string }) => item.caption === caption);
    expect(post).toBeTruthy();
    expect([...post.service_ids].sort()).toEqual([...ids].sort());
    const publicFeed = async () => data(await guest.request.get('/v1/public/content?' + new URLSearchParams({ id: workspace.id })));
    const publicResult = await publicFeed();
    expect(publicResult.items.filter((item: { id: string }) => item.id === post.id)).toHaveLength(1);
    for (const id of ids) {
      expect(publicResult.service_portfolios.find((item: { service_id: string }) => item.service_id === id)?.post_ids).toEqual([post.id]);
    }
    await guest.goto('/business/@' + encodeURIComponent(workspace.username));
    await expect(guest.getByRole('button', { name: caption, exact: true })).toBeVisible();
    await guest.getByRole('tab', { name: 'خدمات', exact: true }).click();
    for (const name of names) {
      const launcher = guest.getByRole('button', { name: 'نمونه‌کارهای ' + name, exact: true });
      await launcher.click();
      const gallery = guest.getByRole('dialog');
      await expect(gallery).toBeVisible();
      const photo = gallery.getByRole('img', { name: caption, exact: true });
      await expect(photo).toBeVisible();
      await expect.poll(() => photo.evaluate(image => (image as HTMLImageElement).naturalWidth)).toBeGreaterThan(0);
      await guest.keyboard.press('Escape');
      await expect(gallery).toBeHidden();
      await expect(launcher).toBeFocused();
    }

    // Detaching from one service is not deletion, and does not upload again.
    const resource = '/v1/provider/service-portfolios/' + encodeURIComponent(ids[0]);
    const link = await data(await owner.request.get(resource));
    await data(await owner.request.patch(resource, {
      headers: headers(csrf, link.version), data: { post_ids: [] },
    }));
    const after = await publicFeed();
    expect(after.items.find((item: { id: string }) => item.id === post.id)?.media_id).toBe(post.media_id);
    expect(after.service_portfolios?.find((item: { service_id: string }) => item.service_id === ids[0])?.post_ids ?? []).toEqual([]);
    expect(after.service_portfolios.find((item: { service_id: string }) => item.service_id === ids[1])?.post_ids).toEqual([post.id]);
    expect((await guest.request.get(resource)).status()).toBe(401);

    const latest = (await data(await owner.request.get('/v1/provider/content'))).items.find((item: { id: string }) => item.id === post.id);
    const postResource = '/v1/provider/content/' + encodeURIComponent(post.id);
    await data(await owner.request.patch(postResource, {
      headers: headers(csrf, latest.version), data: { caption, archived: true },
    }));
    const hidden = await publicFeed();
    expect(hidden.items.some((item: { id: string }) => item.id === post.id)).toBe(false);
    expect((hidden.service_portfolios ?? []).some((item: { post_ids: string[] }) => item.post_ids.includes(post.id))).toBe(false);
    expect((await guest.request.get('/v1/public/media/' + encodeURIComponent(post.media_id))).status()).toBe(404);

    const archived = (await data(await owner.request.get('/v1/provider/content'))).items.find((item: { id: string }) => item.id === post.id);
    expect(archived.service_ids).toEqual([ids[1]]);
    await data(await owner.request.patch(postResource, {
      headers: headers(csrf, archived.version), data: { caption, archived: false },
    }));
    const restored = await publicFeed();
    expect(restored.service_portfolios.find((item: { service_id: string }) => item.service_id === ids[1])?.post_ids).toEqual([post.id]);
    expect(await guest.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  } finally {
    await guestContext.close();
    await ownerContext.close();
  }
});
