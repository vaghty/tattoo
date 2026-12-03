import { test, expect } from '@playwright/test';
import { premiumFixture, settled } from './helpers/premium-fixture';

test('secondary provider screens keep their functions without crowding small viewports', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'reduce' });
  await premiumFixture(page);

  await page.goto('/provider/clients/');
  const directory = page.getByRole('region', { name: 'مدیریت فهرست مشتری‌ها' });
  await expect(directory.getByRole('searchbox')).toBeVisible();
  await expect(directory.getByRole('button', { name: 'افزودن مشتری' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'پرونده علی رضایی' })).toBeVisible();
  await settled(page);

  await page.goto('/provider/reports/');
  const range = page.getByRole('region', { name: 'بازهٔ گزارش' });
  await expect(range.getByRole('button', { name: '۳۰ روز اخیر' })).toHaveAttribute('aria-pressed', 'true');
  await range.getByRole('button', { name: '۷ روز اخیر' }).click();
  await expect(range.getByRole('button', { name: '۷ روز اخیر' })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByRole('button', { name: 'دریافت CSV روزانه' })).toBeVisible();
  await settled(page);

  await page.goto('/provider/account/');
  await expect(page.getByRole('region', { name: 'اطلاعات خصوصی حساب' }).getByLabel('نام و نام خانوادگی')).toBeVisible();
  await expect(page.getByRole('link', { name: 'جزئیات اشتراک' })).toHaveAttribute('href', '/provider/subscription/');
  await expect(page.getByRole('button', { name: 'خروج از حساب' })).toBeVisible();
  await settled(page);
});
