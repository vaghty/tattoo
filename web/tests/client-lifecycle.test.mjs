import assert from 'node:assert/strict';
import test from 'node:test';
import { clientLifecycle } from '../components/provider/client-lifecycle.ts';

const record = {
  client: { id: 'cli/test+space ?', archived: false },
  last_visit: null, next_visit: null, completed_appointments: 0,
};

test('a visit across midnight uses the Tehran date and never invents an appointment ID', () => {
  const view = clientLifecycle({
    ...record, next_visit: '2026-12-04T22:30:00.123456789Z',
  });
  assert.equal(view.kind, 'scheduled');
  assert.equal(view.next.date, '2026-12-05');
  assert.deepEqual(view.action, { kind: 'calendar', href: '/provider/calendar/?date=2026-12-05' });
});

test('server-active visits stay scheduled even if their start is already in the past', () => {
  const view = clientLifecycle({ ...record, next_visit: '2026-01-02T09:00:00+03:30' });
  assert.equal(view.kind, 'scheduled');
  assert.equal(view.action.kind, 'calendar');
});

test('no recorded next visit enables one client-scoped booking link with escaped ID', () => {
  const first = clientLifecycle(record);
  assert.equal(first.kind, 'first');
  assert.equal(first.action.href, '/provider/calendar/?book=1&client=cli%2Ftest%2Bspace+%3F');
  const returning = clientLifecycle({ ...record, last_visit: '2026-10-04T10:00:00Z', completed_appointments: 1 });
  assert.equal(returning.kind, 'unscheduled');
  assert.deepEqual(returning.action, first.action);
});

test('archive takes precedence and provides no calendar action', () => {
  const view = clientLifecycle({
    ...record, client: { ...record.client, archived: true }, next_visit: '2026-12-05T13:00:00Z',
  });
  assert.equal(view.kind, 'archived');
  assert.equal(view.next.kind, 'recorded');
  assert.equal(view.action, null);
});

test('missing or malformed next-visit data cannot be interpreted as no reservation', () => {
  for (const next_visit of [undefined, '', 'not-a-date', '2026-02-31T12:00:00Z', '2026-12-05']) {
    const view = clientLifecycle({ ...record, next_visit });
    assert.equal(view.kind, 'unavailable');
    assert.equal(view.action, null);
  }
  assert.equal(clientLifecycle({ ...record, completed_appointments: -1 }).completed, null);
});
