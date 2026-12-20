import { expect, test } from '@playwright/test';
import { today } from '../lib/format';
import { premiumFixture } from './helpers/premium-fixture';

const historyPath = '/provider/calendar/history/';
const common = { service_id: 'hair', service_name: 'کوتاهی مو', price_rial: '3000000', collected_rial: '0', version: 1 };
const recent = {
  ...common, id: 'apt_recent', client_id: 'client_recent', client_name: 'علی رضایی', status: 'confirmed',
  starts_at: `${today()}T10:00:00+03:30`, ends_at: `${today()}T10:30:00+03:30`, customer_booking: true,
};
const older = {
  ...common, id: 'apt_older', client_id: 'client_older', client_name: 'رضا احمدی', status: 'cancelled',
  starts_at: '2021-08-03T11:00:00+04:30', ends_at: '2021-08-03T11:30:00+04:30',
};

test.use({ viewport: { width: 320, height: 844 }, serviceWorkers: 'block' });

test('appointment history can be opened from the calendar and keeps older pages and filters', async ({ page }) => {
  await premiumFixture(page);
  const requests: string[] = [];
  let olderPages = 0;
  await page.route(url => url.pathname === '/v1/provider/appointments', async route => {
    const { search, searchParams } = new URL(route.request().url());
    requests.push(search);
    if (searchParams.has('cursor')) {
      olderPages++;
      if (olderPages === 1) return route.fulfill({ status: 500, json: { code: 'test.error', message: 'خطای آزمایشی' } });
      return route.fulfill({ json: { items: [older], next_cursor: '' } });
    }
    const items = [recent, older].filter(item => (
      (!searchParams.has('q') || item.client_name.includes(searchParams.get('q')!)) &&
      (!searchParams.has('status') || item.status === searchParams.get('status')) &&
      (!searchParams.has('from') || item.starts_at.slice(0, 10) >= searchParams.get('from')!)
    ));
    return route.fulfill({ json: { items: items.slice(0, 1), next_cursor: items.length > 1 ? 'older-page' : '' } });
  });

  await page.goto('/provider/calendar/');
  await page.locator('.calendar-workspace-actions').getByRole('link', { name: 'تاریخچهٔ نوبت‌ها' }).click();
  await expect(page).toHaveURL(new RegExp(`${historyPath}$`));
  await expect(page.getByRole('heading', { name: 'تاریخچهٔ نوبت‌ها', exact: true })).toBeVisible();
  await expect(page.getByText('علی رضایی', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'نمایش نوبت‌های قدیمی‌تر' }).click();
  await expect(page.getByRole('main').getByRole('alert')).toContainText('خطای آزمایشی');
  await expect(page.getByText('علی رضایی', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.getByText('رضا احمدی', { exact: true })).toBeVisible();
  await expect(page.getByRole('link', { name: /جزئیات نوبت رضا احمدی/ })).toHaveAttribute('href', '/booking/?realm=provider&id=apt_older');
  expect(requests.filter(query => query === '?cursor=older-page')).toHaveLength(2);

  await page.goto(`${historyPath}?status=cancelled`);
  await expect(page.getByRole('button', { name: 'لغو شده', exact: true })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByText('رضا احمدی', { exact: true })).toBeVisible();
  await page.getByRole('searchbox', { name: 'جستجوی نوبت' }).fill('علی');
  await page.getByRole('button', { name: 'جستجو', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'نوبتی با این فیلترها پیدا نشد' })).toBeVisible();
  expect(requests.some(query => new URLSearchParams(query).get('q') === 'علی')).toBe(true);

  await page.getByRole('form').getByRole('button', { name: 'پاک کردن فیلترها' }).click();
  await page.getByText('بازهٔ زمانی', { exact: true }).click();
  await page.getByRole('button', { name: 'از تاریخ انتخاب تاریخ شمسی', exact: true }).click();
  await page.getByRole('button', { name: 'امروز', exact: true }).click();
  await page.getByRole('button', { name: 'اعمال تاریخ', exact: true }).click();
  await expect.poll(() => requests.at(-1)).toBe(`?from=${today()}`);
  await expect(page.getByText('علی رضایی', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'نمایش نوبت‌های قدیمی‌تر' })).toHaveCount(0);
  expect(await page.locator('.provider-content').evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
});
