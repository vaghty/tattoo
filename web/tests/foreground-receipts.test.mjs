import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createForegroundReceipts } from '../lib/notifications/foreground-receipts.ts';

const installation = '12345678-1234-1234-1234-123456789012';
const binding = { installation_id: installation, transport: 'fcm', permission: 'granted', binding_generation: 73 };
const owner = { scope: 'realm/actor/epoch', csrf: 'synthetic-current' };
const delay = ms => new Promise(resolve => setTimeout(resolve, ms));
const notice = id => ({ id, kind: 'appointment.confirmed', title: 'fixture', body: 'fixture', href: '/', created_at: '', read_at: null });
const response = { remote_enabled: true, mock_enabled: false, devices: [binding] };

function fixture(realm = 'provider', get = () => Promise.resolve(response)) {
  const calls = [];
  let current = owner, install = installation, postError;
  const api = { async call(path, options) {
    calls.push({ path, ...options });
    if (path.endsWith('/notification-devices')) return get();
    if (postError) throw postError;
    return { acknowledged: options.body.ids.length };
  }};
  const q = createForegroundReceipts(api, realm, () => current, () => install);
  return { calls, q, setCurrent: value => { current = value; }, setInstall: value => { install = value; }, failPost: () => { postError = new Error('unknown outcome'); } };
}

test('offers and initial inbox data alone never perform a binding lookup or ACK', async t => {
  const f = fixture();
  t.after(() => f.q.close());
  f.q.offer([notice('51')], owner);
  f.q.surface(notice('51')); // Different object: not the actual offered toast.
  f.q.surface(notice('52')); // Initial baseline/unoffered.
  await delay(110);
  assert.deepEqual(f.calls, []);
});

for (const realm of ['customer', 'provider']) test(realm + ' genuine surfaced batch uses one exact lookup, scoped generation ACK, dedupe, and no read', async t => {
  const f = fixture(realm);
  t.after(() => f.q.close());
  const a = notice('1'), b = notice('2'), duplicate = notice('1');
  f.q.offer([a, b, duplicate], owner);
  f.q.surface(a); f.q.surface(a); f.q.surface(b); f.q.surface(duplicate);
  await delay(110);
  assert.equal(f.calls.length, 2);
  assert.equal(f.calls[0].path, '/v1/' + realm + '/notification-devices');
  assert.equal(f.calls[0].fresh, true);
  assert.equal(f.calls[1].path, '/v1/' + realm + '/notifications/ack');
  assert.equal(f.calls[1].method, 'POST');
  assert.deepEqual(f.calls[1].body, { ids: ['1','2'], installation_id: installation, binding_generation: 73 });
});

test('missing existing installation and stale read owner do not start lookup', async t => {
  const f = fixture();
  t.after(() => f.q.close());
  const a = notice('1'), b = notice('2');
  f.setInstall(null); f.q.offer([a], owner); f.q.surface(a);
  f.setInstall(installation); f.q.offer([b], { ...owner, csrf:'replaced-before-read-completed' }); f.q.surface(b);
  await delay(110);
  assert.equal(f.calls.length, 0);
});

for (const [label, change] of [['principal replacement', f => f.setCurrent({ ...owner, scope: 'new-actor' })],
 ['same-profile session replacement', f => f.setCurrent({ ...owner, csrf: 'new-cookie' })],
 ['installation changes', f => f.setInstall('other-installation')],
 ['background/offline cancellation', f => { f.setCurrent(null); f.q.cancel(); }]]) {
  test(label + ' during delayed lookup cannot submit a receipt', async t => {
    let release;
    const f = fixture('customer', () => new Promise(resolve => { release = resolve; }));
    t.after(() => f.q.close());
    const a=notice('1');
    f.q.offer([a],owner); f.q.surface(a);
    await delay(110);
    assert.equal(f.calls.length, 1);
    change(f);
    release(response);
    await delay(30);
    assert.equal(f.calls.length, 1);
  });
}

test('stale owner at later toast surface cannot claim newly authenticated realm', async t => {
  const f=fixture();
  t.after(() => f.q.close());
  const a=notice('1');
  f.q.offer([a],owner);
  f.setCurrent({ ...owner, csrf: 'new-same-profile-family' });
  f.q.surface(a);
  await delay(110);
  assert.equal(f.calls.length,0);
});

test('only one exact FCM device, granted permission, positive safe generation and enabled remote can ACK', async t => {
  for (const invalid of [
    { ...response, remote_enabled: false }, { ...response, devices: [] },
    { ...response, devices: [{ ...binding, installation_id: 'different' }] },
    { ...response, devices: [{ ...binding, permission: 'denied' }] },
    { ...response, devices: [{ ...binding, transport: 'mock' }] },
    { ...response, devices: [{ ...binding, binding_generation: 0 }] },
    { ...response, devices: [{ ...binding, binding_generation: Number.MAX_SAFE_INTEGER+1 }] },
    { ...response, devices: [{ ...binding, binding_generation: null }] },
    { ...response, devices: [binding,binding] }, { ...response, devices: null },
  ]) {
    const f=fixture('provider', async()=>invalid);
    const a=notice('1'); f.q.offer([a],owner); f.q.surface(a);
    await delay(90);
    assert.equal(f.calls.length,1,JSON.stringify(invalid));
    f.q.close();
  }
});

test('bounded batch and no automatic retry after uncertain outcome', async t => {
  const f=fixture();
  t.after(() => f.q.close());
  f.failPost();
  const items = Array.from({length:40}, (_,i)=>notice(String(i+1)));
  f.q.offer(items,owner); items.forEach(item=>f.q.surface(item));
  await delay(110);
  assert.equal(f.calls.length,2);
  assert.equal(f.calls[1].body.ids.length,16);
  items.forEach(item=>f.q.surface(item));
  await delay(160);
  assert.equal(f.calls.length,2);
});
