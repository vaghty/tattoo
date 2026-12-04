import assert from 'node:assert/strict';
import test from 'node:test';
import { needsFollowUp, planToday } from '../components/provider/today-agenda.ts';

const zoned = time => `2026-12-04T${time}:00+03:30`;
const row = (id, status, start, end) => ({ id, status, starts_at: zoned(start), ends_at: zoned(end) });

test('an unfinished past service remains reviewable without masking genuinely upcoming work', () => {
  const overdue = row('overdue', 'confirmed', '08:00', '08:30');
  const unclosed = row('unclosed', 'in_progress', '09:00', '09:30');
  const upcoming = row('upcoming', 'confirmed', '11:00', '11:30');
  const completed = row('completed', 'completed', '10:00', '10:15');
  const input = [completed, upcoming, unclosed, overdue];
  const result = planToday(input, Date.parse(zoned('10:45')));

  assert.equal(result.next, upcoming);
  assert.deepEqual(result.remaining, [upcoming, overdue, unclosed]);
  assert.deepEqual(result.timeline, [overdue, unclosed, completed, upcoming]);
  assert.deepEqual(input, [completed, upcoming, unclosed, overdue], 'projection must not mutate the snapshot');
});

test('the current service keeps its close-and-record shortcut until the exact end boundary', () => {
  const current = row('current', 'in_progress', '10:00', '10:30');
  const upcoming = row('upcoming', 'confirmed', '11:00', '11:30');
  assert.equal(planToday([current, upcoming], Date.parse(zoned('10:29'))).next, current);
  assert.equal(planToday([current, upcoming], Date.parse(zoned('10:30'))).next, upcoming);
  assert.equal(needsFollowUp(current, Date.parse(zoned('10:30'))), true);
});

test('only open appointments can be follow-up; unfinished service is preferred when the day only has follow-up', () => {
  const overdue = row('overdue', 'confirmed', '08:00', '08:30');
  const unclosed = row('unclosed', 'in_progress', '09:00', '09:30');
  const other = ['completed', 'cancelled', 'pending', 'held'].map(status => row(status, status, '10:00', '10:30'));
  const now = Date.parse(zoned('12:00'));

  assert.equal(planToday([overdue, unclosed, ...other], now).next, unclosed);
  assert.equal(planToday([overdue], now).next, overdue);
  assert.deepEqual(planToday(other, now).remaining, []);
  assert.equal(planToday(other, now).next, undefined);
  assert.ok(other.every(item => !needsFollowUp(item, now)));
});
