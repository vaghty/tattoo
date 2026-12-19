import { test, expect } from '@playwright/test';
import { premiumFixture, settled } from './helpers/premium-fixture';

const tabs = [
  ['امروز', '/'],
  ['تقویم', '/provider/calendar/'],
  ['خدمات', '/provider/services/'],
  ['صفحهٔ من', '/provider/profile/'],
] as const;

for (const width of [320, 390, 768, 1280]) {
  test(`provider chrome remains reachable and in RTL order at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 840 });
    await page.emulateMedia({ colorScheme: width === 320 ? 'dark' : 'light', reducedMotion: 'reduce' });
    await premiumFixture(page);
    await page.goto('/provider/profile/');
    await settled(page);

    const nav = page.getByRole('navigation', { name: 'ناوبری اصلی کسب‌وکار' });
    await expect(nav.getByRole('link')).toHaveCount(tabs.length);
    for (const [label, href] of tabs) {
      const link = nav.getByRole('link', { name: label, exact: true });
      await expect(link).toHaveAttribute('href', href);
      expect((await link.boundingBox())!.height).toBeGreaterThanOrEqual(44);
    }
    await expect(nav.getByRole('link', { name: 'صفحهٔ من' })).toHaveAttribute('aria-current', 'page');
    await expect(page.locator('.provider-header-handle')).toHaveText('@arad');
    await expect(page.getByRole('button', { name: 'اعلان‌ها' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'تنظیمات و مدیریت' })).toBeVisible();
    await expect(page.getByRole('navigation', { name: 'مدیریت کسب‌وکار' })).toHaveCount(0);
    const sidebar = await nav.boundingBox();
    const main = await page.getByRole('main').boundingBox();
    if (width <= 760) {
      expect(sidebar!.y).toBeGreaterThanOrEqual(main!.y + main!.height - 1);
      const positions = await nav.getByRole('link').evaluateAll(nodes => nodes.map(node => node.getBoundingClientRect().x));
      expect(positions).toEqual([...positions].sort((a, b) => b - a));
    } else {
      expect(sidebar!.x).toBeGreaterThanOrEqual(main!.x + main!.width - 1);
    }
  });
}

for (const width of [320, 390, 1280]) {
  test(`Services opens from provider home navigation and settings at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 840 });
    await premiumFixture(page);
    await page.goto('/');

    const nav = page.getByRole('navigation', { name: 'ناوبری اصلی کسب‌وکار' });
    const services = nav.getByRole('link', { name: 'خدمات', exact: true });
    await expect(services).toHaveCount(1);
    await services.click();
    await expect(page).toHaveURL(/\/provider\/services\/$/);
    const heading = page.getByRole('heading', { name: 'خدمات و قیمت‌ها', level: 1, exact: true });
    await expect(heading).toBeVisible();
    await expect(services).toHaveAttribute('aria-current', 'page');

    await page.goto('/provider/profile/');
    await page.getByRole('button', { name: 'تنظیمات و مدیریت' }).click();
    const settings = page.getByRole('dialog', { name: 'تنظیمات و مدیریت' });
    const menuServices = settings.getByRole('link', { name: 'خدمات', exact: true });
    await expect(menuServices).toHaveCount(1);
    await menuServices.click();
    await expect(settings).toHaveCount(0);
    await expect(page).toHaveURL(/\/provider\/services\/$/);
    await expect(heading).toBeVisible();
  });
}

test('settings is a keyboard dialog with grouped destinations and persistent appearance', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 760 });
  await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'reduce' });
  await premiumFixture(page);
  await page.goto('/provider/profile/');
  await settled(page);

  const trigger = page.getByRole('button', { name: 'تنظیمات و مدیریت' });
  await trigger.focus();
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'تنظیمات و مدیریت' });
  await expect(dialog).toBeVisible();
  await expect(dialog.locator('a[href="/provider/money/"]')).toHaveCount(0);
  expect(await dialog.evaluate(node => node.contains(document.activeElement))).toBe(true);
  for (const [label, href] of [
    ['حساب و تنظیمات', '/provider/account/'],
    ['تاریخچهٔ نوبت‌ها', '/provider/calendar/history/'],
    ['مشتری‌ها', '/provider/clients/'],
    ['ساعت کاری', '/provider/hours/'],
    ['خدمات', '/provider/services/'],
    ['گزارش‌ها', '/provider/reports/'],
    ['پیشنهادها و تخفیف‌ها', '/provider/offers/'],
    ['اشتراک من', '/provider/subscription/'],
    ['پیامک', '/provider/campaigns/'],
  ]) await expect(dialog.getByRole('link', { name: label, exact: true })).toHaveAttribute('href', href);
  expect(await dialog.evaluate(node => node.scrollWidth <= node.clientWidth + 1)).toBe(true);
  await dialog.getByRole('button', { name: 'استفاده از ظاهر روشن' }).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await trigger.click();
  await dialog.getByRole('link', { name: 'مشتری‌ها', exact: true }).click();
  await expect(page).toHaveURL(/\/provider\/clients\/$/);
  await expect(dialog).toHaveCount(0);
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  await expect(page.getByRole('navigation', { name: 'ناوبری اصلی کسب‌وکار' }).getByRole('link', { name: 'صفحهٔ من' })).toHaveAttribute('aria-current', 'location');
});

test('expired provider session closes the settings portal and hides private chrome', async ({ page }) => {
  await premiumFixture(page);
  await page.goto('/');
  await page.getByRole('button', { name: 'تنظیمات و مدیریت' }).click();
  await expect(page.getByRole('dialog', { name: 'تنظیمات و مدیریت' })).toBeVisible();
  await page.route('**/v1/provider/profile', route => route.fulfill({
    status: 401,
    json: { code: 'auth.session_expired', message: 'وارد شو.', request_id: 'navigation-test' },
  }));
  await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')));
  await expect(page.getByRole('dialog', { name: 'تنظیمات و مدیریت' })).toHaveCount(0);
  await expect(page.getByRole('navigation', { name: 'ناوبری اصلی کسب‌وکار' })).toHaveCount(0);
});

test('declining to leave a dirty setup keeps the draft and settings sheet', async ({ page }) => {
  await premiumFixture(page);
  let release!: () => void;
  const save = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/provider/workspace', async route => {
    if (route.request().method() !== 'POST') return route.fallback();
    // Opening the sheet blurs the input; keep that autosave pending on a slow network.
    await save;
    return route.abort();
  });
  try {
    await page.goto('/provider/setup/');
    await page.getByRole('button', { name: /آرایشگاه تو/ }).click();
    const businessName = page.getByRole('textbox', { name: 'نام آرایشگاه (ضروری)', exact: true });
    await businessName.fill('پیش‌نویس محفوظ');
    await page.getByRole('button', { name: 'تنظیمات و مدیریت' }).click();
    const settings = page.getByRole('dialog', { name: 'تنظیمات و مدیریت' });
    let warned = false;
    page.once('dialog', async prompt => {
      warned = prompt.type() === 'confirm';
      await prompt.dismiss();
    });
    await settings.getByRole('link', { name: 'مشتری‌ها', exact: true }).click();
    expect(warned).toBe(true);
    await expect(page).toHaveURL(/\/provider\/setup\/$/);
    await expect(settings).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(businessName).toHaveValue('پیش‌نویس محفوظ');
  } finally { release(); }
});
for (const action of ['withdraw','topup','otp','sms']) {
 test(`retired provider wallet ignores ${action} deep links`, async ({page})=>{
  await premiumFixture(page);
  const requests:string[]=[];
  page.on('request',req=>{if(new URL(req.url()).pathname.includes('/v1/')) requests.push(req.url())});
  await page.goto('/provider/money/?action='+action);
  await expect(page.getByRole('heading',{name:'این بخش دیگر در دسترس نیست'})).toBeVisible();
  await expect(page.getByRole('link',{name:'مدیریت اشتراک'})).toHaveAttribute('href','/provider/subscription/');
  await expect(page.locator('form,button,input')).toHaveCount(0);
  expect(requests).toEqual([]);
 });
}
