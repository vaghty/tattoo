import { test, expect } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

for (const width of [320, 768]) {
  test(`Today prioritizes real appointments above stats at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: width === 320 ? 'dark' : 'light', reducedMotion: 'reduce' });
    await premiumFixture(page);
    await page.goto('/');

    const home = page.locator('.dh-home');
    const agenda = home.getByRole('region', { name: 'برنامهٔ امروز', exact: true });
    const summary = home.getByRole('region', { name: 'خلاصهٔ امروز' });
    await expect(home.getByRole('heading', { name: 'آرایشگاه آراد', level: 1 })).toBeVisible();
    await expect(home.getByRole('link', { name: 'نوبت تازه' })).toHaveAttribute('href', /^\/provider\/calendar\/\?date=.+&book=1$/);
    await expect(home.getByRole('link', { name: 'پایان خدمت و ثبت دریافت' })).toHaveAttribute('href', /appointment=apt_1$/);
    await expect(agenda.getByRole('listitem')).toHaveCount(2);
    expect(await agenda.evaluate((node) => Boolean(node.compareDocumentPosition(document.querySelector('.dh-overview')!) & Node.DOCUMENT_POSITION_FOLLOWING))).toBe(true);
    if (width === 320) {
      expect((await agenda.boundingBox())!.y).toBeLessThan((await summary.boundingBox())!.y);
    }
    const all = agenda.getByRole('button', { name: 'همهٔ نوبت‌ها' });
    await all.focus();
    await all.press('Enter');
    await expect(all).toHaveAttribute('aria-pressed', 'true');
    await expect(agenda.getByRole('listitem')).toHaveCount(3);
    await expect(agenda.getByRole('link', { name: /امیر کریمی/ })).toHaveAttribute('href', /appointment=apt_2$/);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  });
}
