import { test, expect } from '@playwright/test';
import { premiumFixture, workspace } from './helpers/premium-fixture';

test.use({ serviceWorkers: 'block' });

for (const [width, scheme] of [[320, 'dark'], [768, 'light']] as const) {
  test(`owner profile stays compact and editable at ${width}px ${scheme}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' });
    await premiumFixture(page);
    await page.goto('/provider/profile/');

    const main = page.getByRole('main');
    await expect(main.getByRole('heading', { name: workspace.document.name, level: 1 })).toBeVisible();
    await expect(main.getByRole('link', { name: /صفحهٔ عمومی/ })).toHaveAttribute('href', '/business/@arad');
    await expect(main.getByRole('link', { name: 'ویرایش صفحه', exact: true })).toHaveAttribute('href', '/provider/setup/');
    await expect(main.getByRole('link', { name: /حساب و تنظیمات|گزارش کسب‌وکار|کیف پول/ })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'تنظیمات و مدیریت', exact: true })).toBeVisible();
    await expect(main.locator('.portfolio-item')).toHaveCount(6);
    await expect(main.getByRole('button', { name: 'نمونه‌کارها', exact: true })).toHaveAttribute('aria-pressed', 'true');

    const post = main.getByRole('button', { name: 'ویرایش نمونه‌کار کوتاهی و استایل', exact: true }).first();
    await post.focus();
    await page.keyboard.press('Enter');
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(post).toBeFocused();

    await main.getByRole('button', { name: 'استوری‌ها', exact: true }).click();
    await expect(main.getByRole('button', { name: 'استوری‌ها', exact: true })).toHaveAttribute('aria-pressed', 'true');
    await expect(main.locator('.portfolio-item')).toHaveCount(1);
    await expect(main.getByRole('button', { name: 'استوری تازه', exact: true })).toBeVisible();

    const share = main.getByRole('button', { name: 'لینک رزرو و ابزار معرفی صفحه', exact: true });
    await expect(share).toHaveAttribute('aria-expanded', 'false');
    await share.click();
    await expect(main.getByRole('textbox', { name: 'آدرس صفحهٔ رزرو' })).toHaveValue(/\/business\/@arad$/);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await share.click();
    await expect(main.getByRole('textbox', { name: 'آدرس صفحهٔ رزرو' })).toHaveCount(0);
  });
}

test('draft page hides public actions and an unavailable portfolio can be retried', async ({ page }) => {
  await premiumFixture(page);
  await page.route('**/v1/provider/workspace', route => route.fulfill({ json: { ...workspace, published: false } }));
  let reads = 0;
  await page.route('**/v1/provider/content', route => {
    if (++reads === 1) return route.fulfill({ status: 503, json: { code: 'service.unavailable', message: 'دریافت محتوا ممکن نبود' } });
    return route.fulfill({ json: { avatar_media_id: '', version: 1, items: [] } });
  });
  await page.goto('/provider/profile/');
  const main = page.getByRole('main');
  await expect(main.getByText('پیش‌نویس صفحه')).toBeVisible();
  await expect(main.getByRole('link', { name: /صفحهٔ عمومی/ })).toHaveCount(0);
  await expect(main.getByRole('button', { name: 'لینک رزرو و ابزار معرفی صفحه', exact: true })).toHaveCount(0);
  const error = main.getByRole('alert');
  await expect(error).toBeVisible();
  await expect(main.getByText('نمونه‌کارت را نشان بده')).toHaveCount(0);
  await error.getByRole('button', { name: /تلاش دوباره|بررسی وضعیت/ }).click();
  await expect(main.getByText('نمونه‌کارت را نشان بده')).toBeVisible();
  await expect(main.getByRole('button', { name: 'نمونه‌کار تازه', exact: true })).toBeEnabled();
});
