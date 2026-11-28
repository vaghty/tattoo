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
    w.handlers.fetch({ request: { method: 'GET', mode: 'navigate', url: 'https://fixture.test' + path }, respondWith: value => w.responses.push(value) });
    w.handlers.fetch({ request: { mode: 'cors', url: 'https://fixture.test' + path }, respondWith: value => w.responses.push(value) });
  }
  assert.equal(w.responses.length, 0);
});
test('offline navigation recovers the static document without an invented booking result', async () => {
  const w = worker(); let response;
  w.handlers.fetch({ request: { method: 'GET', mode: 'navigate', url: 'https://fixture.test/booking/?id=private' }, respondWith: value => { response = value; } });
  assert.equal(await response, w.offline);
  assert.equal(w.writes.length, 0);
});

test('online navigation consumes a preloaded response and only handles local GET pages', async () => {
  const w = worker();
  const response = { kind: 'current-network-response' };
  let work;
  const request = { method: 'GET', mode: 'navigate', url: 'https://fixture.test/booking/' };
  w.handlers.fetch({ request, preloadResponse: Promise.resolve(response), respondWith: value => { work = value; } });
  assert.equal(await work, response);
  for (const variant of [{ ...request, method: 'POST' }, { ...request, url: 'https://elsewhere.test/' }]) {
    w.handlers.fetch({ request: variant, respondWith: () => assert.fail('unexpected interception') });
  }
});

test('the cached offline document resumes its original navigation once after an origin check', async () => {
  const html = await readFile(new URL('../public/offline.html', import.meta.url), 'utf8');
  const script = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].at(-1)[1];
  const storage = new Map();
  const timers = [];
  const requests = [];
  let reloads = 0;
  vm.runInNewContext(script, {
    document: { documentElement: { dataset: {} }, querySelector: () => ({}), addEventListener() {} },
    addEventListener() {},
    location: { pathname: '/booking/', reload: () => reloads++ },
    sessionStorage: { getItem: key => storage.get(key), setItem: (key, value) => storage.set(key, value) },
    setTimeout: (fn, ms) => timers.push({ fn, ms }), clearTimeout() {}, AbortController,
    fetch: async (path, options) => {
      requests.push([path, options.method, options.credentials, options.cache]);
      return new Response(null, { headers: { 'Content-Type': 'image/svg+xml' } });
    },
  });
  timers.find(timer => timer.ms === 2500).fn();
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(requests, [['/logo.svg', 'HEAD', 'omit', 'no-store']]);
  assert.equal(reloads, 1);
  timers.find(timer => timer.ms === 6000).fn();
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(reloads, 1);
});
