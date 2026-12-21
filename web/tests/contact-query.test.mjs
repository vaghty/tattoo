import test from 'node:test';
import assert from 'node:assert/strict';
import { contactQuery } from '../lib/contact-query.ts';
import { dateKey, timeLabel } from '../lib/format.ts';

test('phone-shaped queries use ASCII digits and names retain their original script', () => {
  assert.equal(contactQuery('  +۹۸۹١۲۳۴۵۶۷۸۹  '), '+989123456789');
  assert.equal(contactQuery('۰۹۱۲ ٣٤٥ ۶۷۸۹'), '0912 345 6789');
  assert.equal(contactQuery('  علی‌رضا Studio ۲ '), 'علی‌رضا Studio ۲');
});

test('the canonical day and displayed time turn over together in Tehran', () => {
  const before = '2026-12-20T20:29:59Z', after = '2026-12-20T20:30:00Z';
  assert.equal(dateKey(new Date(before)), '2026-12-20');
  assert.equal(timeLabel(before), '۲۳:۵۹');
  assert.equal(dateKey(new Date(after)), '2026-12-21');
  assert.equal(timeLabel(after), '۰:۰۰');
});
