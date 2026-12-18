import { expect, test } from '@playwright/test';
import { premiumFixture, workspace } from './helpers/premium-fixture';

for (const [width, colorScheme] of [[320, 'dark'], [768, 'light']] as const) {
  test(`search-first discovery and booking-first business ${width}px ${colorScheme}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 780 });
    await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
    await premiumFixture(page);
    await page.route('**/v1/public/businesses/arad',route=>route.fulfill({json:{
      ...workspace,business_type:'salon',document:{...workspace.document,custom_requests_enabled:true}
    }}));
    const filters: string[] = [];
    await page.route('**/v1/public/businesses?**', route => {
      filters.push(new URL(route.request().url()).searchParams.get('neighborhood') ?? '');
      return route.fulfill({ json: [workspace] });
    });
    const signInRequests: string[] = [];
    page.on('request', request => {
      if (/\/v1\/customer\/auth\//.test(request.url())) signInRequests.push(request.url());
    });
    const pageErrors: Error[] = [];
    page.on('pageerror', error => pageErrors.push(error));

    await page.goto('/discover/');
    const nav = page.getByRole('navigation', { name: 'منوی مشتری' });
    const tabs = nav.getByRole('link');
    await expect(tabs).toHaveCount(4);
    await expect(nav.getByRole('link', { name: 'آرایشگاه‌ها', exact: true })).toHaveAttribute('aria-current', 'page');
    expect(await tabs.evaluateAll(items => items.every(item => item.getBoundingClientRect().height >= 44))).toBe(true);
    await expect(page.getByRole('search')).toBeInViewport();
    await expect(page.locator('.discover-card').first()).toBeInViewport();

    const place = page.getByRole('searchbox', { name: 'شهر و محله' });
    await place.fill('یوسف‌آباد');
    await page.getByRole('button', { name: 'جست‌وجو', exact: true }).click();
    await expect(page.getByRole('button', { name: 'حذف فیلتر یوسف‌آباد' })).toBeVisible();
    await expect.poll(() => filters.at(-1)).toBe('یوسف‌آباد');
    await page.getByRole('button', { name: 'حذف فیلتر یوسف‌آباد' }).click();
    await expect(place).toHaveValue('');
    await expect.poll(() => filters.at(-1)).toBe('');
    await page.goBack();
    await expect(place).toHaveValue('یوسف‌آباد');
    await expect.poll(() => filters.at(-1)).toBe('یوسف‌آباد');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);

    const profileCard = page.locator('.discover-card').filter({ hasText: 'آرایشگاه آراد' });
    await expect(profileCard).toHaveAttribute('href', '/business/@arad');
    await profileCard.click();
    await expect(page.getByRole('heading', { name: 'آرایشگاه آراد', exact: true })).toBeVisible();
    const actions = page.locator('.business-actions');
    const reserve = actions.getByRole('link', { name: 'رزرو نوبت', exact: true });
    await expect(reserve).toHaveAttribute('href', '/booking/?business=arad');
    await expect(reserve).toBeInViewport();
    expect(await actions.evaluate(node => Boolean(node.nextElementSibling?.classList.contains('business-counts')))).toBe(true);
    const customRequest = page.getByRole('link', { name: 'درخواست سرویس اختصاصی', exact: true });
    await expect(customRequest).toHaveAttribute('href', '/booking/?business=arad&custom=1');
    await expect(customRequest).toBeVisible();
    expect(await customRequest.evaluate(node => node.previousElementSibling?.classList.contains('business-counts') && node.getBoundingClientRect().height >= 44)).toBe(true);


    await expect(page.getByRole('tablist', {name:'بخش‌های صفحه'}).getByRole('tab')).toHaveCount(5);
    await expect(page.getByRole('tab', {name:'نظرها', exact:true})).toBeVisible();
    const works = page.getByRole('tab', { name: 'نمونه‌کارها' });
    const services = page.getByRole('tab', { name: 'خدمات' });
    await works.focus();
    await works.press('ArrowLeft');
    await expect(services).toBeFocused();
    await expect(services).toHaveAttribute('aria-selected', 'true');
    await expect(page.getByRole('tabpanel', { name: 'خدمات' })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);

    await reserve.click();
    await expect(page).toHaveURL(/\/booking\/\?business=arad$/);
    await expect(page.getByRole('heading', { name: 'چه خدماتی می‌خواهی؟' })).toBeVisible();
    expect(signInRequests).toEqual([]);
    expect(pageErrors).toEqual([]);
  });
}

test('salon with intake off keeps direct booking and hides custom entry',async({page})=>{
  await premiumFixture(page);
  await page.route('**/v1/public/businesses/arad',route=>route.fulfill({json:{
    ...workspace,business_type:'salon',document:{...workspace.document,custom_requests_enabled:false}
  }}));
  await page.goto('/business/@arad');
  await expect(page.getByRole('link',{name:'رزرو نوبت',exact:true})).toBeVisible();
  await expect(page.getByRole('link',{name:'درخواست سرویس اختصاصی'})).toHaveCount(0);
});
