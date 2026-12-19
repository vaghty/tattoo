import { expect, test } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

test.use({ viewport: { width: 320, height: 568 } });

test('keyboard dismissal returns to the main landmark when the opener disappears', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await premiumFixture(page);
  await page.goto('/provider/');
  const opener = page.locator('.provider-menu-trigger');
  await opener.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'تنظیمات و مدیریت' });
  await expect(dialog).toBeFocused();
  await expect(dialog).toHaveCSS('animation-name', 'none');
  await page.keyboard.press('Tab');
  await expect(dialog.locator(':focus')).toBeInViewport();
  await opener.evaluate(node => node.remove());
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('main')).toBeFocused();
});

test('pending client save blocks repeat input and incidental dismissal', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await premiumFixture(page);
  let writes = 0;
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/provider/clients', async route => {
    if (route.request().method() !== 'POST') return route.fallback();
    writes++;
    await pending;
    await route.fulfill({ json: { id: 'new-client', version: 1 } });
  });
  await page.goto('/provider/clients/');
  await page.getByRole('button', { name: 'افزودن مشتری', exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('نام مشتری').fill('نگین');
  await dialog.getByLabel('شمارهٔ مشتری').fill('09121234567');
  const save = dialog.locator('button[type="submit"]');
  try {
    await save.press('Enter');
    await expect(save).toBeDisabled();
    await expect(save).toHaveAttribute('aria-busy', 'true');
    await expect.poll(() => writes).toBe(1);
    await page.keyboard.press('Enter');
    await page.keyboard.press('Space');
    await save.click({ force: true });
    await page.keyboard.press('Escape');
    await expect(dialog).toBeVisible();
  } finally {
    release();
  }
  await expect(dialog).toHaveCount(0);
  expect(writes).toBe(1);
});
