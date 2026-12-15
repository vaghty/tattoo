import { expect, test, type WebSocketRoute } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';
import { addDays } from '../components/calendar/model';
import { today } from '../lib/format';

test('chosen calendar day and one missed toast recover together after a provider connection returns', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  await premiumFixture(page);
  const initialDay = addDays(today(), 2), chosenDay = addDays(initialDay, 1);
  const previous = 'مراجعهٔ قبلی آزمایشی', next = 'مراجعهٔ تازه آزمایشی';
  const notice = 'نوبت تازه در زمان قطعی';
  const state = { online: true, client: previous };
  const writes: string[] = [], readRealms: string[] = [];
  const sockets: { realm: string; connection: WebSocketRoute }[] = [];
  const allNotices = (id: string, title: string) => ({
    id, title, kind: 'appointment.confirmed', body: 'اعلان آزمایشی',
    created_at: new Date().toISOString(), read_at: null,
    href: '/provider/calendar/?date=' + chosenDay + '&appointment=apt_fixture',
  });
  const items = [allNotices('1', 'اعلان قبلی آزمایشی')];
  await page.routeWebSocket(/\/v1\/(customer|provider)\/notifications\/stream$/, connection =>
    sockets.push({ connection, realm: new URL(connection.url()).pathname.split('/')[2] }));
  await page.route(/\/v1\/(customer|provider)\/notifications(\?.*)?$/, route => {
    const realm = new URL(route.request().url()).pathname.split('/')[2];
    readRealms.push(realm);
    return route.fulfill({ json: { items, unread_count: items.length, next_cursor: '' } });
  });
  await page.route('**/v1/provider/calendar/range?*', route => {
    const params = new URL(route.request().url()).searchParams;
    const days = [];
    for (let d = params.get('from')!; d <= params.get('to')!; d = addDays(d, 1)) {
      days.push({ date: d, spans: [{ start: '08:00', end: '10:00', state: 'free' }],
        appointments: d === chosenDay ? [{ id: 'apt_fixture', client_id: 'fixture-client', client_name: state.client,
          service_id: 'hair', service_name: 'خدمت آزمایشی', price_rial: '3000000', version: 1,
          starts_at: d + 'T10:00:00+03:30', ends_at: d + 'T10:30:00+03:30', status: 'confirmed' }] : [] });
    }
    return route.fulfill({ json: { days } });
  });
  await page.route('**/v1/**', route => {
    if (!['GET', 'HEAD'].includes(route.request().method())) writes.push(route.request().method());
    return state.online ? route.fallback() : route.abort('internetdisconnected');
  });
  await page.route('**/logo.svg', route => !state.online && route.request().method() === 'HEAD'
    ? route.abort('internetdisconnected') : route.fallback());
  const setNetwork = async (value: boolean) => {
    state.online = value;
    await page.evaluate(on => {
      Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => on });
      window.dispatchEvent(new Event(on ? 'online' : 'offline'));
    }, value);
  };

  await page.goto('/provider/calendar/?date=' + initialDay);
  const column = page.locator('.schedule-column');
  const toast = page.getByRole('complementary', { name: 'اعلان‌های تازه' });
  await expect(column).toHaveAttribute('data-date', initialDay);
  await page.getByRole('button', { name: 'بازهٔ بعدی' }).click();
  await expect(column).toHaveAttribute('data-date', chosenDay);
  await expect(column).toContainText(previous);
  await expect(page.getByRole('button', { name: 'اعلان‌ها، ۱ خوانده‌نشده' })).toBeVisible();
  await expect.poll(() => sockets.map(x => x.realm)).toEqual(['provider']);
  await expect(toast).toHaveCount(0);

  const first = sockets[0].connection;
  let disconnected = false;
  first.onClose(() => { disconnected = true; });
  await setNetwork(false);
  await expect.poll(() => disconnected).toBe(true);
  await expect(page.getByTestId('offline-read-panel')).toBeVisible();
  await expect(toast).toHaveCount(0);
  state.client = next;
  items.unshift(allNotices('2', notice));
  await setNetwork(true);

  await expect.poll(() => sockets.map(x => x.realm)).toEqual(['provider', 'provider']);
  await expect(column).toHaveAttribute('data-date', chosenDay);
  await expect(column).toContainText(next);
  await expect(column).not.toContainText(previous);
  await expect(toast.getByRole('link')).toHaveCount(1);
  await expect(toast.getByRole('link', { name: new RegExp(notice) })).toHaveAttribute('href', '/provider/calendar/?date=' + chosenDay + '&appointment=apt_fixture');
  await toast.getByRole('button', { name: /بستن اعلان/ }).click();
  const priorRead = readRealms.length;
  sockets[1].connection.send(JSON.stringify({ event: 'invalidate' }));
  sockets[1].connection.send(JSON.stringify({ event: 'invalidate' }));
  await expect.poll(() => readRealms.length).toBeGreaterThan(priorRead);
  await expect(toast).toHaveCount(0);
  expect(readRealms.every(realm => realm === 'provider')).toBe(true);
  expect(writes).toEqual([]);
});
