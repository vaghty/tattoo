import { test } from 'node:test';
import assert from 'node:assert/strict';
import { otpDigits, otpPhoneMatches } from '../lib/otp-input.ts';

test('normalizes both local digit sets, separators and leading zeros', () => {
  assert.equal(otpDigits('۰١-۲۳۴ ۵'), '012345');
  assert.equal(otpDigits('a0 1-٢٫۳۴5'), '012345');
  assert.equal(otpDigits(''), '');
});

test('an overlong paste is distinguishable and cannot become six valid digits', () => {
  assert.equal(otpDigits('۱۲۳۴۵۶۷۸۹'), '1234567');
});

test('same-realm recovery only accepts the equivalent canonical mobile number', () => {
  assert.equal(otpPhoneMatches('۰۹۱۲ (۱۲۳) ۴۵۶۷', '+989121234567'), true);
  assert.equal(otpPhoneMatches('۰۰۹۸۹۱۲۱۲۳۴۵۶۷', '+989121234567'), true);
  assert.equal(otpPhoneMatches('0912 123 4567', '+989121234567'), true);
  assert.equal(otpPhoneMatches('0912 123 4567', '+989111234567'), false);
  assert.equal(otpPhoneMatches('x 0912 123 4567', '+989121234567'), false);
});
