import { test } from 'node:test';
import assert from 'node:assert/strict';
import { digits, priceDigits, grouped, tomanPreview, intervalError, serviceError, durationLabel } from '../lib/setup/fields.ts';
import { dateLabel, dateKey } from '../lib/format.ts';
test('money accepts both local digit sets and preserves exact Rial/Toman values', () => {
  assert.equal(digits('۱۲٣٤'), '1234');
  assert.equal(priceDigits('۲٬۰۰۰,۰۰۰'), '2000000');
  assert.equal(grouped('100000000000'), '100,000,000,000');
  assert.deepEqual(tomanPreview('2000000'), { number: '200,000 تومان', words: 'دویست هزار تومان' });
  assert.deepEqual(tomanPreview('2000001'), { number: '200,000.1 تومان', words: 'دویست هزار تومان و یک ریال' });
  assert.equal(tomanPreview('100000000000').words, 'ده میلیارد تومان');
  assert.equal(tomanPreview(''), null);
});
test('service validation respects canonical floor and API duration limits', () => {
  const service = { name: 'کوتاهی مو', price_rial: '200000', duration_minutes: 30 };
  assert.equal(serviceError(service), '');
  for (const price_rial of ['', null, undefined]) assert.equal(serviceError({ ...service, price_rial }), '');
  for (const price_rial of ['0','199999', '100000000001', 'NaN']) assert.ok(serviceError({ ...service, price_rial }));
  for (const duration_minutes of [0, 6, 485]) assert.ok(serviceError({ ...service, duration_minutes }));
  assert.equal(durationLabel(90), '۱ ساعت و ۳۰ دقیقه');
});
test('schedule accepts closures and breaks but rejects reversed and overlapping times', () => {
  assert.equal(intervalError([]), '');
  assert.equal(intervalError([{start:'09:00',end:'12:00'},{start:'13:00',end:'18:00'}]), '');
  for (const intervals of [[{start:'18:00',end:'09:00'}], [{start:'09:00',end:'12:00'},{start:'11:00',end:'18:00'}], [{start:'09:00',end:'24:00'}]]) assert.ok(intervalError(intervals));
});
test('display dates use Tehran across host time zones at Nowruz', () => {
  const original = process.env.TZ;
  try {
    const expected = dateLabel('2026-03-21');
    for (const zone of ['Pacific/Honolulu','Pacific/Kiritimati','America/Los_Angeles','Asia/Tehran']) { process.env.TZ = zone; assert.equal(dateLabel('2026-03-21'), expected); }
    assert.match(expected, /فروردین/);
    assert.equal(dateKey(new Date('2026-03-20T21:00:00Z')), '2026-03-21');
  } finally { if (original === undefined) delete process.env.TZ; else process.env.TZ = original; }
});
