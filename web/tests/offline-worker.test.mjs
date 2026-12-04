import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash, webcrypto } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import vm from 'node:vm';

const code = await readFile(new URL('../public/sw.js', import.meta.url), 'utf8');
const origin = 'https://vaghty.com';
const html = '<html lang="fa"><head></head><body>generic shell</body></html>';
const fallback = '<html lang="fa"><head></head><body>offline fallback</body></html>';
const exampleChunk = '/_next/static/chunks/entry-abcdabcdabcdabcdabcdabcd.js';
const samples = { '/offline.html': fallback, '/': html, '/provider/calendar/': html,
  '/provider/calendar/index.txt': '1:flight-payload', [exampleChunk]: 'example();' };
const build = { revision: 'test-v1', bytes: 42, entries: Object.fromEntries(
  Object.entries(samples).map(([path, value]) => [path, [createHash('sha256').update(value).digest('base64'), Buffer.byteLength(value)]])) };

function worker({ active = false, overrides = {} } = {}) {
  const handlers = {}, writes = new Map(), requests = [], activations = [];
  let network = true;
  const self = { location: { origin }, addEventListener: (name, handler) => { handlers[name] = handler; },
    registration: { active: active ? {} : null, navigationPreload: { disable: async () => {} } },
    skipWaiting: async () => activations.push('skip-waiting'), clients: { claim: async () => {} } };
  const caches = { open: async () => ({
    put: async (url, response) => writes.set(url, response),
    keys: async () => [...writes.keys()].map(url => ({ url })),
    match: async url => writes.get(url)?.clone(),
  }), keys: async () => [] };
  async function fetch(url, options) {
    requests.push({ url: String(url), options });
    if (!network) throw new Error('offline');
    const pathname = new URL(url, origin).pathname;
    const value = overrides[pathname] ?? samples[pathname];
    const response = new Response(value, { status: value === undefined ? 404 : 200,
      headers: { 'Content-Type': /^\/(?:offline.html|$)|\/$/.test(pathname) ? 'text/html' : 'text/plain',
        'Content-Security-Policy': "default-src 'self'" } });
    Object.defineProperty(response, 'url', { value: String(url) });
    return response;
  }
  vm.runInNewContext(code.replace('const BUILD = null;', () => 'const BUILD = ' + JSON.stringify(build) + ';'),
    { self, caches, fetch, URL, URLSearchParams, Uint8Array, TextDecoder, TextEncoder, crypto: webcrypto,
      setTimeout, clearTimeout, AbortController, Response, Headers, btoa });
  function fire(name, value = {}) {
    let promise;
    handlers[name]({ ...value, waitUntil: p => { promise = p; }, respondWith: p => { promise = p; } });
    return promise;
  }
  return { fire, writes, requests, activations, offline: () => { network = false; } };
}
function request(path, { method = 'GET', mode = 'navigate', headers = {} } = {}) {
  const url = new URL(path, origin).href;
  return { method, mode, headers: new Headers(headers), url, toString: () => url };
}
async function warm(w) {
  let reply;
  await w.fire('message', { data: { type: 'vaghty-shell-warm' }, ports: [{ postMessage: value => { reply = value; } }] });
  return reply;
}
test('first install verifies public fallback before activation, but update waits for open apps', async () => {
  const w = worker(); await w.fire('install');
  assert.deepEqual([...w.writes.keys()], [origin + '/offline.html']);
  assert.deepEqual(w.activations, ['skip-waiting']);
  const update = worker({ active: true }); await update.fire('install');
  assert.equal(update.writes.size, 1);
  assert.deepEqual(update.activations, []);
  const broken = worker({ overrides: { '/offline.html': '<html>wrong build</html>' }});
  await assert.rejects(broken.fire('install'), /safe fallback/);
  assert.deepEqual(broken.activations, []);
});
test('warm is canonical, credentialless and offline navigation/RSC uses only verified static paths', async () => {
  const w = worker();
  await w.fire('install');
  const progress = await warm(w);
  assert.equal(progress.remaining, 0);
  assert.equal(progress.failed, false);
  assert.equal(w.writes.size, Object.keys(samples).length);
  assert.ok(w.requests.every(r => r.options.credentials === 'omit' && r.options.redirect === 'error'));
  w.offline();
  const navigation = await w.fire('fetch', { request: request('/provider/calendar/?date=2026-12-10') });
  assert.equal(await navigation.text(), html);
  const flight = await w.fire('fetch', { request: request('/provider/calendar/index.txt?_rsc=secret', { mode: 'cors' }) });
  assert.equal(await flight.text(), samples['/provider/calendar/index.txt']);
  assert.ok([...w.writes.keys()].every(url => !new URL(url).search));
  const sensitive = await w.fire('fetch', { request: request('/payment/?id=private') });
  assert.equal(await sensitive.text(), fallback);
});
test('no SW interception of API, POST, range or off-origin fetches', async () => {
  const w = worker();
  for (const [path, variant] of [
    ['/v1/provider/profile', {}], ['/v1/customer/bookings', { mode: 'cors' }],
    ['/v1', {}], ['/booking/', { method: 'POST' }],
    ['https://elsewhere.test/', {}], [exampleChunk, { mode: 'cors', headers: { Range: 'bytes=0-8' } }],
    ['/downloads/never-approved.js', { mode: 'cors' }],
  ]) {
    assert.equal(w.fire('fetch', { request: request(path, variant) }), undefined);
  }
  assert.equal(w.writes.size, 0);
});
test('only exact non-tenant site context can accompany a static document; changes fail closed', async () => {
  const tag = site => '<script id="vaghty-site" type="application/json">' + JSON.stringify(site) + '</script>';
  const apex = { apex_origin: origin, request_origin: origin, tenant_base_domain: 'vaghty.com', tenant: false };
  for (const [site, expected] of [[apex, true], [{ ...apex, customer_id: 'p-private' }, false],
    [{ ...apex, tenant: true }, false]]) {
    const value = html.replace('</head>', tag(site) + '</head>');
    const w = worker({ overrides: { '/': value, [exampleChunk]: 'another release' }});
    const result = await warm(w);
    assert.equal(w.writes.has(origin + '/'), expected);
    assert.equal(w.writes.has(origin + exampleChunk), false);
    assert.equal(result.failed, true);
    if (expected) assert.equal((await w.writes.get(origin + '/').text()), value);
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
