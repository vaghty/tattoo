import { test } from 'node:test';
import assert from 'node:assert/strict';
import { foregroundRealm, createInboxTracker, notificationDestination, notifiedReview } from '../lib/notifications/in-app.ts';
import { openNotificationStream } from '../lib/provider-notification-stream.ts';

const row = (id, read_at = null) => ({ id, read_at, kind: 'appointment.confirmed', title: 'نوبت ثبت شد', body: 'جزئیات', href: '/', created_at: '2026-12-04T15:00:00Z' });

test('baseline, reconnect replays, and read-state changes never make old rows into fresh toasts', () => {
  const tracker = createInboxTracker();
  assert.deepEqual(tracker.reconcile([row('8'), row('7')]), []);
  assert.deepEqual(tracker.reconcile([row('9'), row('9'), row('8'), row('7', 'read')]).map(item => item.id), ['9']);
  assert.deepEqual(tracker.reconcile([row('9'), row('8'), row('7')]), []);
  assert.deepEqual(tracker.reconcile([row('10', 'read'), row('9')]), []);
  // A new authenticated principal starts at its own baseline.
  assert.deepEqual(createInboxTracker().reconcile([row('28')]), []);
});

test('each notification opens its actual realm and route without unrelated actions', () => {
  assert.equal(notificationDestination('/booking/?realm=provider&id=apt_x', 'provider'), '/booking/?realm=provider&id=apt_x');
  assert.equal(notificationDestination('/booking/?realm=customer&id=apt_x', 'customer'), '/booking/?realm=customer&id=apt_x');
  assert.equal(notificationDestination('/booking/?request=breq_sample', 'customer'), '/booking/?request=breq_sample');
  assert.equal(notificationDestination('/provider/calendar/?request=breq_sample', 'provider'), '/provider/calendar/?request=breq_sample');
  assert.equal(notificationDestination('/provider/profile/?review=cmt_demo', 'provider'), '/provider/profile/?review=cmt_demo');
  assert.equal(notificationDestination('/business/@arad?review=cmt_demo', 'customer'), '/business/@arad?review=cmt_demo');
  assert.equal(notificationDestination('/payment/?realm=customer&id=pay_test&start=1', 'customer'), '/payment/?realm=customer&id=pay_test');
  assert.equal(notificationDestination('/booking/?realm=provider&id=apt_x', 'customer'), '/account/');
  assert.equal(notificationDestination('https://outside.invalid', 'provider'), '/');
  assert.equal(notificationDestination('/provider/calendar/?date=2026-12-04&appointment=a1', 'provider'), '/provider/calendar/?date=2026-12-04&appointment=a1');
  assert.equal(notifiedReview('cmt_demo'), 'cmt_demo');
  assert.equal(notifiedReview('/different'), undefined);
});

test('the first-party foreground always selects the matching realm, not another signed role', () => {
  const search = (value = '') => new URLSearchParams(value);
  assert.equal(foregroundRealm('/provider/services', search(), false), 'provider');
  assert.equal(foregroundRealm('/', search(), false), 'provider');
  assert.equal(foregroundRealm('/booking/', search('realm=provider&id=apt_ok'), false), 'provider');
  assert.equal(foregroundRealm('/booking/', search('realm=provider'), false), null);
  assert.equal(foregroundRealm('/booking/', search('realm=&id=apt_ok'), false), null);
  assert.equal(foregroundRealm('/booking/', search('realm=provider&realm=customer&id=apt_ok'), false), null);
  assert.equal(foregroundRealm('/booking/', search('realm=customer&id=apt_ok&id=other'), false), null);
  assert.equal(foregroundRealm('/booking/', search('realm=customer&id=apt_ok'), false), 'customer');
  assert.equal(foregroundRealm('/payment/', search('realm=provider&id=pay_ok'), false), null);
  assert.equal(foregroundRealm('/payment/', search('id=pay_ok'), false), null);
  assert.equal(foregroundRealm('/booking/', search('request=breq_example'), false), 'customer');
  assert.equal(foregroundRealm('/business/@arad', search(), false), 'customer');
  assert.equal(foregroundRealm('/login/', search(), false), null);
  assert.equal(foregroundRealm('/booking/', search(), true), null);
});

test('customer socket retries when transport disappears without an SSE implementation', t => {
  const sockets = [], seen = [];
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const globals = { location: new URL('https://vaghty.com'), WebSocket: class {
    constructor(url) { assert.equal(url, 'wss://vaghty.com/v1/customer/notifications/stream'); sockets.push(this); }
    close() { this.closed = true; }
  }, EventSource: undefined };
  const old = Object.getOwnPropertyDescriptors(globalThis);
  for (const [k,v] of Object.entries(globals)) Object.defineProperty(globalThis, k, { value:v, configurable:true });
  t.after(() => { for (const k of Object.keys(globals)) { if (old[k]) Object.defineProperty(globalThis,k,old[k]); else delete globalThis[k]; } });
  const handlers = ['ready','hint','expired','down'].map(item => () => seen.push(item));
  const stop = openNotificationStream(...handlers, 'customer');
  sockets[0].onclose();
  t.mock.timers.tick(5001);
  assert.equal(sockets.length, 2);
  sockets[1].onopen();
  sockets[1].onmessage({ data: JSON.stringify({ event:'invalidate' }) });
  sockets[1].onmessage({ data: JSON.stringify({ event:'session-expired' }) });
  assert.equal(sockets[1].closed, true);
  assert.deepEqual(seen, ['down','ready','hint','expired']);
  stop();
  t.mock.timers.tick(65000);
  assert.equal(sockets.length, 2);
});

test('discarding the verified checkpoint never promotes a previous session inbox to new toasts', () => {
  const tracker = createInboxTracker();
  assert.deepEqual(tracker.reconcile([row('1')]), []);
  assert.deepEqual(tracker.reconcile([row('2'), row('1')]).map(item => item.id), ['2']);
  tracker.reset();
  assert.deepEqual(tracker.reconcile([row('6'), row('5')]), []);
  assert.deepEqual(tracker.reconcile([row('7'), row('6'), row('5')]).map(item => item.id), ['7']);
});
