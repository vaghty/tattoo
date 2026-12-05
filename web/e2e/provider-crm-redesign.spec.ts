import { test, expect, type Page } from '@playwright/test';
import type { ClientDetail } from '../lib/api/client-records';
import { premiumFixture } from './helpers/premium-fixture';

const client = { id: 'cli_00000000000000000000000001', name: 'مراجع آزمایشی', phone: '+989100000000', archived: false, version: 1 };
const detailPath = '/v1/provider/clients/' + client.id;
const originalNote = 'یادداشت فقط برای پروندهٔ آزمایشی';

async function fixture(page: Page, options: { archived?: boolean; next?: string | null; holdHistory?: boolean; receipts?: string } = {}) {
  await premiumFixture(page);
  const detail: ClientDetail = {
    client: { ...client, archived: options.archived ?? false },
    private_note: originalNote, note_version: 1,
    last_visit: '2026-10-04T09:00:00+03:30', next_visit: options.next ?? null,
    completed_appointments: 2, recorded_receipts_rial: options.receipts ?? '1000000',
    profile: { email: '', alternate_phone: '', company: '', address: '', birthday: '', description: '' },
    created_at: null, updated_at: null, activity: [], activity_truncated: false,
  };
  const relevant: string[] = [], writes: string[] = [];
  let release = () => {};
  const historyReady = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/**', async route => {
    const method = route.request().method();
    const path = new URL(route.request().url()).pathname;
    if (method !== 'GET' && method !== 'HEAD') writes.push(path);
    if (path === '/v1/provider/clients') return route.fulfill({ json: { items: [detail.client], next_cursor: '' } });
    if (path === detailPath) {
      relevant.push('record');
      return route.fulfill({ json: detail });
    }
    if (path === detailPath + '/appointments') {
      relevant.push('history');
      if (options.holdHistory) await historyReady;
      return route.fulfill({ json: { items: [], next_cursor: '' } });
    }
    return route.fallback();
  });
  return { relevant, writes, release };
}

async function openRecord(page: Page, archived = false) {
  await page.goto('/provider/clients/');
  if (archived) await page.getByLabel('نمایش بایگانی').check();
  await page.getByRole('button', { name: 'پرونده ' + client.name }).click();
  return page.getByRole('dialog', { name: client.name, exact: true });
}

test.use({ viewport: { width: 320, height: 640 }, hasTouch: true, timezoneId: 'America/New_York' });

test('CRM mobile shows the server-active day while independent history is still loading', async ({ page }) => {
  const f = await fixture(page, { next: '2026-12-04T22:30:00Z', holdHistory: true });
  try {
    const dialog = await openRecord(page);
    const card = dialog.getByRole('region', { name: 'نوبت در برنامه' });
    const calendar = card.getByRole('link', { name: 'دیدن روز نوبت در تقویم' });
    await expect(calendar).toHaveAttribute('href', '/provider/calendar/?date=2026-12-05');
    await expect(dialog.getByRole('link', { name: 'نوبت بعدی', exact: true })).toHaveCount(0);
    await expect.poll(() => [...f.relevant].sort()).toEqual(['history', 'record']);
    const hitTargets = await card.getByRole('group', { name: 'دسترسی سریع پرونده' }).getByRole('button').evaluateAll(nodes =>
      nodes.map(node => node.getBoundingClientRect().height)
    );
    expect(hitTargets.length).toBe(2);
    expect(hitTargets.every(height => height >= 44)).toBe(true);
    expect(await card.evaluate(node => node.scrollWidth <= node.clientWidth + 1)).toBe(true);
    await card.getByRole('button', { name: 'رفتن به سوابق' }).click();
    await expect(dialog.getByRole('heading', { name: 'سوابق نوبت‌ها' })).toBeFocused();
    f.release();
    await calendar.click();
    await expect(page).toHaveURL(/\/provider\/calendar\/\?date=2026-12-05$/);
    await expect(page.getByRole('heading', { name: 'تقویم نوبت‌ها', exact: true })).toBeVisible();
    await expect(page.getByRole('dialog', { name: 'نوبت دستی تازه', exact: true })).toHaveCount(0);
    expect(f.writes).toEqual([]);
  } finally { f.release(); }
});

test('CRM note quick access protects an unfinished note without losing the client booking path', async ({ page }) => {
  const f = await fixture(page);
  const dialog = await openRecord(page);
  const card = dialog.getByRole('region', { name: 'نوبت دیگری در پرونده نیست' });
  const calendar = card.getByRole('link', { name: 'نوبت بعدی', exact: true });
  await expect(calendar).toHaveAttribute('href', '/provider/calendar/?book=1&client=' + client.id);
  await card.getByRole('button', { name: 'رفتن به یادداشت خصوصی' }).click();
  await expect(dialog.getByRole('form', { name: 'بخش یادداشت خصوصی', exact: true })).toBeFocused();
  const note = dialog.getByRole('textbox', { name: 'یادداشت خصوصی', exact: true });
  await note.fill('پیش‌نویس هنوز ذخیره نشده');
  await expect(card.getByRole('button', { name: 'نوبت بعدی', exact: true })).toBeDisabled();
  await expect(calendar).toHaveCount(0);
  await expect(card.getByRole('status')).toContainText('تغییرات پرونده را ذخیره کن');
  await expect(note).toHaveValue('پیش‌نویس هنوز ذخیره نشده');
  await note.fill(originalNote);
  await expect(calendar).toHaveCount(1);
  expect(f.writes).toEqual([]);
});

test('CRM archived snapshots keep history without a new reservation', async ({ page }) => {
  const archived = await fixture(page, { archived: true, next: '2026-12-04T22:30:00Z' });
  const dialog = await openRecord(page, true);
  const card = dialog.getByRole('region', { name: 'مشتری بایگانی‌شده' });
  await expect(card).toBeVisible();
  await expect(card.getByRole('link')).toHaveCount(0);
  await expect(card.getByRole('button', { name: 'رفتن به سوابق' })).toBeVisible();
  expect(archived.writes).toEqual([]);
});

test('CRM malformed next visit avoids a false empty state and keeps other fields useful', async ({ page }) => {
  await fixture(page, { next: '2026-12-55T08:00:00Z', receipts: 'malformed' });
  const dialog = await openRecord(page);
  const card = dialog.getByRole('region', { name: 'زمان نوبت در دسترس نیست' });
  await expect(card.getByText('در دسترس نیست', { exact: true })).toHaveCount(2);
  await expect(card.getByRole('link')).toHaveCount(0);
  await expect(card.getByText('دریافتی ثبت‌شدهٔ خدمات انجام‌شده')).toBeVisible();
  await expect(card.getByText(/تومان/)).toHaveCount(0);
});
