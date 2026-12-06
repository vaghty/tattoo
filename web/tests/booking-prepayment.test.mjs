import test from 'node:test';
import assert from 'node:assert/strict';
import { bookingPrepaymentOverride, isReviewPrepaymentValid } from '../components/booking/prepayment.ts';

test('signed Rial default stays exact and is not sent as a custom override', () => {
  const full = { deposit_rial: '200005', total_rial: '200005', prepayment_rial: '200005' };
  const discounted = { ...full, total_rial: '900000', prepayment_rial: '300000' };
  assert.equal(isReviewPrepaymentValid('200005', full), true);
  assert.equal(bookingPrepaymentOverride('200005', full), undefined);
  assert.equal(isReviewPrepaymentValid('200005', discounted), true);
  assert.equal(bookingPrepaymentOverride('200005', discounted), undefined);
});

test('only an in-range whole Toman override can be sent explicitly in exact Rial', () => {
  const q = { deposit_rial: '200005', total_rial: '900000', prepayment_rial: '300000' };
  assert.equal(bookingPrepaymentOverride('300000', q), '300000');
  assert.equal(bookingPrepaymentOverride('400010', q), '400010');
  for (const value of ['', '200000', '300001', '900010', '3e5', '-300000']) {
    assert.equal(isReviewPrepaymentValid(value, q), false, value);
    assert.equal(bookingPrepaymentOverride(value, q), undefined, value);
  }
  assert.equal(isReviewPrepaymentValid('0', {deposit_rial:'0',total_rial:'0',prepayment_rial:'0'}), true);
});
