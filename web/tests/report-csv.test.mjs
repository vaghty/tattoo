import test from 'node:test';
import assert from 'node:assert/strict';
import { reportCSV } from '../lib/report-csv.ts';

test('daily CSV keeps exact Rial values and excludes contact, note and service text', () => {
  const csv = reportCSV({ timezone: 'Asia/Tehran', basis: 'appointment_start_date', generated_at: '2026-10-18T12:00:00Z', from: '2026-10-01', to: '2026-10-01', days: [{ date: '2026-10-01', appointments: 1, completed: 1, cancelled: 0, online_bookings: 0, manual_bookings: 1, scheduled_minutes: 30, scheduled_value_rial: '9007199254740993', recorded_receipts_rial: '9007199254740993', online_receipts_rial: '0', offline_receipts_rial: '9007199254740993', completed_outstanding_rial: '0', private_note: 'private note', phone: '+989121234567' }], services: [{ name: '=EXEC()' }], client_name: 'private name' });
  assert.ok(csv.startsWith('\uFEFF"timezone"'));
  assert.ok(csv.includes('"Asia/Tehran","appointment_start_date"'));
  assert.ok(csv.includes('"9007199254740993"'));
  assert.equal(csv.split('\r\n').length, 3);
  for (const privateText of ['private', '+989', '=EXEC', 'client_name']) assert.ok(!csv.includes(privateText));
});
