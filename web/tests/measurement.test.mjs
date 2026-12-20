import test from 'node:test';
import assert from 'node:assert/strict';
import { productSample, operationalSample } from '../lib/measurement.ts';

const sample = [true, 'booking', 'confirmed', 15127, 'mobile', 'fa', 'online', 'salon'];

test('measurement is opt-in per call and channels cannot be interchanged', () => {
  for (const consent of [false, null, undefined, 'true', 1, {}]) {
    assert.equal(productSample(consent, ...sample.slice(1)), null);
    assert.equal(operationalSample(consent, 'booking', 'ready', 450), null);
  }
  assert.equal(productSample(...sample).channel, 'product');
  assert.equal(productSample(false, ...sample.slice(1)), null);
  assert.equal(productSample(true, 'booking', 'ready', ...sample.slice(3)), null);
  assert.equal(operationalSample(true, 'booking', 'confirmed', 450), null);
});

test('project only enumerated dimensions and a coarse duration', () => {
  const result = productSample(...sample);
  assert.deepEqual(result, {
    channel: 'product', route: 'booking', outcome: 'confirmed', duration: '10–59s',
    device: 'mobile', locale: 'fa', network: 'online', business: 'salon',
  });
  assert.ok(Object.isFrozen(result));
  assert.deepEqual(operationalSample(true, 'profile', 'failed', 450), {
    channel: 'operational', route: 'profile', outcome: 'failed', duration: '<1s',
  });
  for (const [ms, bucket] of [[0,'<1s'],[999.9,'<1s'],[1000,'1–9s'],[10000,'10–59s'],[60000,'1–4m'],[300000,'5m+']]) {
    assert.equal(operationalSample(true, 'profile', 'ready', ms).duration, bucket);
  }
  for (const ms of [NaN, Infinity, -1, '1200', null]) {
    assert.equal(operationalSample(true, 'profile', 'ready', ms), null);
    assert.equal(productSample(...sample.slice(0,3), ms, ...sample.slice(4)), null);
  }
});

test('a submitted request, a proposal and confirmed access are distinct outcomes', () => {
  for (const [route, outcome] of [
    ['consultation','submitted'], ['proposal','accepted'], ['subscription','activated'],
    ['onboarding','sales_closed'], ['discovery','profile_opened'], ['profile','consultation_started'],
    ['booking','unknown'], ['booking','conflict'], ['booking','recovered'],
  ]) assert.equal(productSample(true, route, outcome, ...sample.slice(3))?.outcome, outcome);
  for (const [route, outcome] of [
    ['consultation','confirmed'], ['booking','submitted'], ['subscription','redirected'],
    ['proposal','confirmed'], ['onboarding','activated'], ['constructor','started'],
  ]) assert.equal(productSample(true, route, outcome, ...sample.slice(3)), null);
});

test('reject raw URLs, IDs, free text, credentials, images and untrusted objects without coercion', () => {
  const secrets = [
    '/business/@tenant?token=TEST', '09120000000', '123456', 'شناسه مشتری', 'data:image/png;base64,abc',
    { answer: 'private' }, { toString() { throw new Error('must never stringify'); } }, ['booking'], '__proto__',
  ];
  for (const secret of secrets) {
    for (let i=0; i<sample.length; i++) assert.equal(productSample(...sample.with(i, secret)), null);
    assert.equal(operationalSample(true, secret, 'failed', 40), null);
    assert.equal(operationalSample(true, 'booking', secret, 40), null);
    assert.equal(productSample(...sample, secret), null);
    assert.equal(operationalSample(true, 'booking', 'failed', 40, secret), null);
  }
});
