import { expect, test, type Page } from '@playwright/test';
import type { ShopService, Workspace } from '../lib/api/contract';
import { premiumFixture, workspace as sampleWorkspace } from './helpers/premium-fixture';

const standard: ShopService = { id: 'hair', name: 'کوتاهی مو', price_rial: '3000000', duration_minutes: 30, deposit_percent: 25, archived: false };
const archived: ShopService = { id: 'old', name: 'رنگ موی قدیمی', price_rial: '6000000', duration_minutes: 90, deposit_percent: 0, archived: true };

async function catalogueFixture(page: Page, services: ShopService[]) {
  await premiumFixture(page);
  let current: Workspace = {
    ...sampleWorkspace, published: Boolean(services.length),
    document: { ...sampleWorkspace.document, services },
  };
  const writes: { key: string; version: string; body: Pick<Workspace, 'document' | 'published'> }[] = [];
  await page.route('**/v1/provider/workspace', async route => {
    const request = route.request();
    if (request.method() === 'GET') return route.fulfill({ json: current });
    const body = request.postDataJSON() as Pick<Workspace, 'document' | 'published'>;
    writes.push({ body, key: request.headers()['idempotency-key'], version: request.headers()['if-match'] });
    current = {
      ...current, ...body, version: current.version + 1,
      document: { ...body.document, services: body.document.services.map((item, index) => ({ ...item, id: item.id || `created-${index}` })) },
    };
    return route.fulfill({ json: current });
  });
  return { writes };
}

test('services at 320px show real filters and edit the selected archived service', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'reduce' });
  const { writes } = await catalogueFixture(page, [standard, archived]);
  await page.goto('/provider/services/');
  await expect(page.getByRole('heading', { name: 'خدمات و قیمت‌ها', level: 1, exact: true })).toBeVisible();
  await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1);
  await expect(page.locator('.save-bar')).toHaveCount(0);
  const filters = page.getByRole('group', { name: 'فیلتر وضعیت خدمات' });
  const active = filters.getByRole('button', { name: /^فعال/ });
  await active.click();
  await expect(active).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByRole('heading', { name: standard.name, exact: true })).toBeVisible();
  await expect(page.getByRole('heading', { name: archived.name, exact: true })).toHaveCount(0);
  await filters.getByRole('button', { name: /^بایگانی‌شده/ }).click();
  await expect(page.getByRole('heading', { name: standard.name, exact: true })).toHaveCount(0);
  const edit = page.getByRole('button', { name: `ویرایش ${archived.name}` });
  expect((await edit.boundingBox())?.height).toBeGreaterThanOrEqual(44);
  await edit.click();
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByLabel('نام خدمت ضروری')).toHaveValue(archived.name);
  await dialog.getByLabel('نام خدمت ضروری').fill('رنگ موی فصلی');
  await dialog.getByRole('button', { name: 'ادامه', exact: true }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('heading', { name: 'رنگ موی فصلی', exact: true })).toBeVisible();
  expect(writes).toHaveLength(1);
  expect(writes[0]).toMatchObject({ key: expect.any(String), version: '"1"', body: { published: true, document: { services: [standard, { ...archived, name: 'رنگ موی فصلی' }] } } });
  expect(writes[0].key.length).toBeGreaterThan(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});

test('services at 768px offer a first-service shortcut and an honest empty filter result', async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 900 });
  const { writes } = await catalogueFixture(page, []);
  await page.goto('/provider/services/');
  await expect(page.getByRole('heading', { name: 'اولین خدمتت را اضافه کن' })).toBeVisible();
  await page.getByRole('button', { name: 'اصلاح ریش', exact: true }).click();
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByLabel('نام خدمت ضروری')).toHaveValue('اصلاح ریش');
  await dialog.getByLabel('قیمت (تومان)').fill('250000');
  await dialog.getByRole('button', { name: 'ادامه', exact: true }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('heading', { name: 'اصلاح ریش', exact: true })).toBeVisible();
  await page.getByRole('button', { name: /^بایگانی‌شده/ }).click();
  await expect(page.getByRole('heading', { name: 'خدمت بایگانی‌شده‌ای نیست' })).toBeVisible();
  await page.getByRole('button', { name: 'نمایش همهٔ خدمات' }).click();
  await expect(page.getByRole('button', { name: /^همه/ })).toBeFocused();
  await expect(page.getByRole('heading', { name: 'اصلاح ریش', exact: true })).toBeVisible();
  expect(writes).toHaveLength(1);
  expect(writes[0].body.document.services).toEqual([{ id: '', name: 'اصلاح ریش', price_rial: '2500000', duration_minutes: 30, deposit_percent: 0, archived: false }]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
