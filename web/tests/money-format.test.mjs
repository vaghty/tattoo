import test from 'node:test';
import assert from 'node:assert/strict';
import { money } from '../lib/money-format.ts';
import { money as legacyMoney } from '../lib/format.ts';

test('money formatting preserves exact Rial fractions and large values beyond Number precision', () => {
  assert.equal(money('0'), '۰ تومان');
  assert.equal(money('1'), '۰٫۱ تومان');
  assert.equal(money('9'), '۰٫۹ تومان');
  assert.equal(money('1005'), '۱۰۰٫۵ تومان');
  assert.equal(money('9900000'), '۹۹۰٬۰۰۰ تومان');
  assert.equal(money('9007199254740993009'), '۹۰۰٬۷۱۹٬۹۲۵٬۴۷۴٬۰۹۹٬۳۰۰٫۹ تومان');
  assert.equal(legacyMoney, money);
});

test('invalid monetary strings are rejected instead of coerced or rounded', () => {
  for (const value of ['', '-1', '1.1', '1e3', ' 10', '۱۰', 'not-an-amount']) assert.equal(money(value), 'قیمت نامعتبر');
});
