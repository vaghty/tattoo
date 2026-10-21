import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import vm from 'node:vm';

const code = await readFile(new URL('../public/sw.js', import.meta.url), 'utf8');
function worker() {
  const handlers = {}, writes = [], responses = [];
  const offline = { kind: 'static-offline-document' };
  const self = { location: { origin: 'https://fixture.test' }, addEventListener: (name, handler) => { handlers[name] = handler; }, skipWaiting: async () => {}, clients: { claim: async () => {} } };
  const caches = { open: async () => ({ add: async path => writes.push(path) }), match: async path => { assert.equal(path, '/offline.html'); return offline; }, keys: async () => [] };
  vm.runInNewContext(code, { self, caches, fetch: async () => { throw new Error('offline'); }, URL, URLSearchParams });
  return { handlers, writes, offline, responses };
}
test('only the static offline document is cached, without private responses', async () => {
  const w = worker(); let pending;
  w.handlers.install({ waitUntil: value => { pending = value; } }); await pending;
  assert.deepEqual(w.writes, ['/offline.html']);
  for (const path of ['/v1/provider/profile', '/v1/customer/bookings', '/v1/provider/wallet']) {
    w.handlers.fetch({ request: { mode: 'navigate', url: 'https://fixture.test' + path }, respondWith: value => w.responses.push(value) });
    w.handlers.fetch({ request: { mode: 'cors', url: 'https://fixture.test' + path }, respondWith: value => w.responses.push(value) });
  }
  assert.equal(w.responses.length, 0);
});
test('offline navigation recovers the static document without an invented booking result', async () => {
  const w = worker(); let response;
  w.handlers.fetch({ request: { mode: 'navigate', url: 'https://fixture.test/booking/?id=private' }, respondWith: value => { response = value; } });
  assert.equal(await response, w.offline);
  assert.equal(w.writes.length, 0);
});
