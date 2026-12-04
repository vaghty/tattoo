import { expect, test, type Page } from '@playwright/test';
import type { Appointment, ProviderHome } from '../lib/api/contract';
import { premiumFixture } from './helpers/premium-fixture';

const day = '2026-12-04';
const tomorrow = '2026-12-05';
const tehran = (date: string, time: string) => new Date(`${date}T${time}:00+03:30`);

function appointment(date: string, id: string, client_name: string, status: Appointment['status'], start: string, end: string): Appointment {
  return {
    id, client_id: id, client_name, status, service_id: 'hair', service_name: 'کوتاهی مو',
    price_rial: '3000000', version: 1,
    starts_at: tehran(date, start).toISOString(), ends_at: tehran(date, end).toISOString(),
  };
}

function snapshot(date: string, appointments: Appointment[]): Omit<ProviderHome, 'workspace'> {
  const completed = appointments.filter(item => item.status === 'completed').length;
  const in_progress = appointments.filter(item => item.status === 'in_progress').length;
  return {
    date, generated_at: tehran(date, '00:00').toISOString(), revision: date,
    calendar: { date, appointments, free: [{ start: '17:00', end: '19:00' }] },
    stats: { clients: appointments.length, completed, in_progress, income_rial: '0', profile_views: 0 },
    summary: {
      total: appointments.length, remaining: appointments.length - completed, completed, cancelled: 0,
      scheduled_rial: '0', outstanding_rial: '0', working_minutes: 600, booked_minutes: 0, free_minutes: 120, online_bookings: 0,
    },
    week: [],
  };
}

async function fixture(page: Page, readDay: (date: string) => Promise<Omit<ProviderHome, 'workspace'>> | Omit<ProviderHome, 'workspace'>) {
  await premiumFixture(page);
  const reads: string[] = [];
  await page.route('**/v1/provider/home?*', async route => {
    const date = new URL(route.request().url()).searchParams.get('date') ?? '';
    reads.push(date);
    await route.fulfill({ json: await readDay(date) });
  });
  return reads;
}

const unclosed = appointment(day, 'unclosed', 'سارا رضایی', 'in_progress', '09:00', '09:30');
const overdue = appointment(day, 'overdue', 'آوا حسینی', 'confirmed', '08:00', '08:30');
const next = appointment(day, 'next', 'ایلیا احمدی', 'confirmed', '11:00', '11:30');
const done = appointment(day, 'done', 'پارسا کیانی', 'completed', '10:00', '10:15');

for (const width of [320, 768]) {
  test(`next customer is one visible tap away and follow-up stays available at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.emulateMedia({ colorScheme: width === 320 ? 'dark' : 'light', reducedMotion: 'reduce' });
    await page.clock.setFixedTime(tehran(day, '10:45'));
    const appointments = [done, next, unclosed, overdue];
    await fixture(page, date => snapshot(date, appointments));
    await page.route('**/v1/provider/calendar/range?*', route => {
      const { searchParams } = new URL(route.request().url());
      if (searchParams.get('from') !== day || searchParams.get('to') !== day) return route.fallback();
      return route.fulfill({ json: { days: [{ date: day, spans: [{ start: '00:00', end: '24:00', state: 'free' }], appointments }] } });
    });
    await page.goto('/');

    const hero = page.locator('.dh-next');
    const agenda = page.getByRole('region', { name: 'برنامهٔ امروز', exact: true });
    const action = hero.getByRole('link', { name: 'مشاهده و شروع خدمت' });
    await expect(hero.getByRole('heading', { name: next.client_name })).toBeVisible();
    await expect(action).toHaveAttribute('href', `/provider/calendar/?date=${day}&appointment=${next.id}`);
    await expect(action).toBeInViewport();
    expect((await action.boundingBox())!.height).toBeGreaterThanOrEqual(44);
    await expect(agenda.getByRole('listitem')).toHaveCount(3);
    await expect(agenda.getByRole('listitem').first()).toContainText(next.client_name);
    await expect(agenda.getByRole('link', { name: /سارا رضایی.*پایان ثبت نشده/ })).toHaveAttribute('href', /appointment=unclosed$/);
    await expect(agenda.getByRole('link', { name: /آوا حسینی.*زمان گذشته/ })).toHaveAttribute('href', /appointment=overdue$/);
    await agenda.getByRole('button', { name: 'همهٔ نوبت‌ها' }).press('Enter');
    await expect(agenda.getByRole('listitem')).toHaveCount(4);
    await expect(agenda.getByRole('listitem').first()).toContainText(overdue.client_name);
    await expect(agenda.getByRole('link', { name: /پارسا کیانی.*انجام شده/ })).toBeVisible();
    expect(await page.evaluate(() => ({
      direction: getComputedStyle(document.querySelector('.dh-home')!).direction,
      overflows: document.documentElement.scrollWidth > innerWidth + 1,
    }))).toEqual({ direction: 'rtl', overflows: false });

    await action.click();
    await expect(page).toHaveURL(new RegExp(`/provider/calendar/\\?date=${day}&appointment=${next.id}$`));
    await expect(page.getByRole('dialog', { name: 'جزئیات نوبت' })).toContainText(next.client_name);
  });
}

test('the visible agenda advances without a polling request and catches up on focus', async ({ page }) => {
  const current = appointment(day, 'current', 'نوید نادری', 'in_progress', '10:00', '10:30');
  await page.clock.install({ time: tehran(day, '10:28') });
  const reads = await fixture(page, date => snapshot(date, [current, next]));
  await page.goto('/');
  const hero = page.locator('.dh-next');
  await expect(hero.getByRole('heading', { name: current.client_name })).toBeVisible();
  await expect(hero.getByRole('link', { name: 'پایان خدمت و ثبت دریافت' })).toBeVisible();
  const before = reads.length;
  await page.clock.fastForward(2 * 60_000);
  await expect(hero.getByRole('heading', { name: next.client_name })).toBeVisible();
  expect(reads.length).toBe(before);

  await page.clock.setSystemTime(tehran(day, '12:00'));
  await page.evaluate(() => window.dispatchEvent(new Event('focus')));
  await expect(hero.getByText('نیاز به پیگیری', { exact: true })).toBeVisible();
  await expect(hero.getByRole('link', { name: 'پایان خدمت و ثبت دریافت' })).toHaveAttribute('href', /appointment=current$/);
});

test('Tehran midnight hides the old day and fetches the new day once', async ({ page }) => {
  await page.clock.install({ time: tehran(day, '23:59') });
  const newDayAppointment = appointment(tomorrow, 'tomorrow', 'بهنام مهری', 'confirmed', '09:00', '09:30');
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  const reads = await fixture(page, async date => {
    if (date === tomorrow) await pending;
    return snapshot(date, date === tomorrow ? [newDayAppointment] : [unclosed]);
  });
  await page.goto('/');
  const home = page.locator('.dh-home');
  const hero = home.locator('.dh-next');
  await expect(hero.getByRole('heading', { name: unclosed.client_name })).toBeVisible();

  try {
    await page.clock.setSystemTime(tehran(tomorrow, '00:00'));
    await page.evaluate(() => window.dispatchEvent(new Event('focus')));
    await expect(home.getByRole('link', { name: 'نوبت تازه' })).toHaveAttribute('href', `/provider/calendar/?date=${tomorrow}&book=1`);
    await expect(hero).toHaveCount(0);
    await expect(home.getByText(unclosed.client_name, { exact: true })).toHaveCount(0);
    await expect.poll(() => reads.filter(date => date === tomorrow)).toEqual([tomorrow]);
  } finally {
    release();
  }
  await expect(hero.getByRole('heading', { name: newDayAppointment.client_name })).toBeVisible();
  expect(reads.filter(date => date === tomorrow)).toEqual([tomorrow]);
});
