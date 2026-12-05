import { expect, test, type Locator, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

const image = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aY9sAAAAASUVORK5CYII=', 'base64');

test.use({ hasTouch: true, isMobile: true });
test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 465 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await premiumFixture(page);
});

async function outsideTap(page: Page, dialog: Locator) {
  const box = await dialog.boundingBox();
  expect(box && box.y > 18).toBe(true);
  await page.touchscreen.tap(22, Math.floor(box!.y / 2));
}

test('mobile settings scrolls within the sheet, keeps close available, and dismisses outside', async ({ page, browserName }) => {
  await page.goto('/provider/');
  const opener = page.getByRole('button', { name: 'تنظیمات و مدیریت' });
  await opener.tap();
  const dialog = page.getByRole('dialog', { name: 'تنظیمات و مدیریت' });
  const body = dialog.getByRole('region', { name: 'محتوای پنجره' });
  const close = dialog.getByRole('button', { name: 'بستن', exact: true });
  await expect(dialog).toBeVisible();
  expect(await dialog.getAttribute('dir')).toBe('rtl');
  const sheet = await dialog.boundingBox();
  const scroller = await body.boundingBox();
  const closeY = (await close.boundingBox())!.y;
  const before = await page.evaluate(() => window.scrollY);
  expect(await body.evaluate(node => node.scrollHeight > node.clientHeight)).toBe(true);
  if (browserName === 'webkit') {
    // Playwright does not implement a wheel in mobile WebKit. Exercise the
    // same scroll region with keyboard navigation rather than mutating scrollTop.
    await body.focus();
    await body.press('End');
  } else {
    await page.mouse.move(scroller!.x + 80, scroller!.y + 60);
    await page.mouse.wheel(0, 620);
  }
  await expect.poll(() => body.evaluate(node => node.scrollTop)).toBeGreaterThan(0);
  expect(await page.evaluate(() => window.scrollY)).toBe(before);
  expect((await close.boundingBox())!.y).toBe(closeY);
  expect((await dialog.boundingBox())!.y).toBe(sheet!.y);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  await expect(dialog.getByRole('link', { name: 'اشتراک من', exact: true })).toBeVisible();

  await outsideTap(page, dialog);
  await expect(dialog).toHaveCount(0);
  await expect(opener).toBeFocused();
  await opener.tap();
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(opener).toBeFocused();
});

test('a backdrop tap keeps a dirty portfolio upload and sends no autosave', async ({ page }) => {
  const writes: string[] = [];
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if (request.method() !== 'GET' && /\/v1\/provider\/(media|content)(?:\/|$)/.test(path)) writes.push(path);
  });
  await page.goto('/provider/profile/');
  const opener = page.getByRole('button', { name: 'نمونه‌کار تازه', exact: true });
  await opener.tap();
  const dialog = page.getByRole('dialog', { name: 'نمونه‌کار تازه' });
  await expect(dialog).toBeVisible();
  await dialog.getByLabel('انتخاب عکس', { exact: true }).setInputFiles({ name: 'fixture.png', mimeType: 'image/png', buffer: image });
  const caption = dialog.getByRole('textbox', { name: 'توضیح' });
  await caption.fill('پیش‌نویس نباید گم شود');
  await outsideTap(page, dialog);
  await expect(dialog).toBeVisible();
  await expect(caption).toHaveValue('پیش‌نویس نباید گم شود');
  await expect(dialog.getByRole('button', { name: 'ذخیره', exact: true })).toBeEnabled();
  expect(writes).toEqual([]);
});

test('guest portfolio viewer can be dismissed outside on a narrow phone', async ({ page }) => {
  await page.goto('/business/@arad');
  const opener = page.locator('.business-gallery').getByRole('button', { name: 'کوتاهی و استایل', exact: true }).first();
  await opener.tap();
  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole('button', { name: 'بستن', exact: true })).toBeInViewport();
  await expect(dialog.getByRole('region', { name: 'محتوای پنجره' })).toContainText('کوتاهی و استایل');
  await outsideTap(page, dialog);
  await expect(dialog).toHaveCount(0);
  await expect(opener).toBeFocused();
});

test('mobile options menu fits and handles a long list without closing its parent sheet', async ({ page }) => {
  await page.goto('/provider/services/');
  await page.getByRole('button', { name: 'افزودن خدمت', exact: true }).tap();
  const dialog = page.getByRole('dialog', { name: 'خدمت تازه' });
  const trigger = dialog.getByRole('combobox', { name: 'مدت دقیق خدمت' });
  await trigger.tap();
  const list = page.getByRole('listbox');
  const viewport = list.locator('.choice-viewport');
  await expect(list).toBeVisible();
  await expect.poll(async () => {
    // Radix temporarily mounts offscreen before positioning the portal.
    const bounds = await list.boundingBox();
    return Boolean(bounds && bounds.x >= 0 && bounds.x + bounds.width <= 321 && bounds.y >= 0 && bounds.y + bounds.height <= 466);
  }).toBe(true);
  expect(await viewport.evaluate(node => node.scrollHeight > node.clientHeight)).toBe(true);
  await page.keyboard.press('End');
  const last = list.getByRole('option').last();
  await expect(last).toBeInViewport();
  await page.keyboard.press('Escape');
  await expect(list).toHaveCount(0);
  await expect(dialog).toBeVisible();
  await expect(trigger).toBeFocused();
});

test('sheet reduces its scrolling area when the mobile keyboard inset grows', async ({ page }) => {
  await page.goto('/provider/clients/');
  await page.getByRole('button', { name: 'افزودن مشتری', exact: true }).tap();
  const dialog = page.getByRole('dialog', { name: 'مشتری تازه' });
  const body = dialog.getByRole('region', { name: 'محتوای پنجره' });
  const contact = dialog.getByLabel('نام مشتری', { exact: true });
  await expect(contact).toBeVisible();
  await expect(dialog).toBeFocused();
  await contact.focus();
  await contact.fill('نام نمونه');
  // Simulate the input that ViewportObserver receives from the OS. This tests
  // layout behavior, not an actual Android/iOS keyboard.
  await page.evaluate(() => document.documentElement.style.setProperty('--keyboard-inset', '170px'));
  const box = await dialog.boundingBox();
  expect(box && box.y + box.height <= 465 - 170 + 1).toBe(true);
  expect(await body.evaluate(node => node.scrollHeight > node.clientHeight)).toBe(true);
  await expect(dialog.getByRole('button', { name: 'بستن', exact: true })).toBeInViewport();
  await expect(contact).toHaveValue('نام نمونه');
});

async function dragGrip(page: Page, handle: Locator, x: number, y: number) {
  const box = (await handle.boundingBox())!;
  const start = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  await page.mouse.move(start.x + x, start.y + y, { steps: 4 });
  await page.mouse.up();
}

for (const [width, motion] of [[320, 'reduce'], [390, 'no-preference']] as const) {
  test('mobile sheet ignores incidental grip drags at ' + width + 'px', async ({ page }) => {
    await page.setViewportSize({ width, height: 465 });
    await page.emulateMedia({ reducedMotion: motion });
    await page.goto('/provider/');
    const opener = page.getByRole('button', { name: 'تنظیمات و مدیریت' });
    await opener.tap();
    const sheet = page.getByRole('dialog', { name: 'تنظیمات و مدیریت' });
    const grip = sheet.getByRole('button', { name: 'بستن پنجره', exact: true });
    await expect(sheet).toBeVisible();
    await expect(sheet).toHaveAttribute('dir', 'rtl');
    const before = (await sheet.boundingBox())!.y;

    // Mouse exercises real pointer capture in both engines; touch taps still
    // verify the same control here. Physical touch drag requires a device.
    for (const [x, y] of [[30, 0], [0, -18], [0, 24]]) {
      await dragGrip(page, grip, x, y);
      await expect(sheet, 'incidental drag must not close the sheet: ' + x + ',' + y).toHaveAttribute('data-state', 'open', { timeout: 750 });
      await expect.poll(async () => (await sheet.boundingBox())?.y).toBeCloseTo(before, 0);
    }
    await dragGrip(page, grip, 0, 112);
    await expect(sheet).toHaveCount(0);
    await expect(opener).toBeFocused();
    await opener.tap();
    await grip.tap();
    await expect(sheet).toHaveCount(0);
    await expect(opener).toBeFocused();
    await opener.tap();
    await grip.focus();
    await page.keyboard.press('Space');
    await expect(sheet).toHaveCount(0);
    await expect(opener).toBeFocused();
  });
}
