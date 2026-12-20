import test from 'node:test';
import assert from 'node:assert/strict';
import { createReadCache } from '../lib/api/read-cache.ts';

test('reads coalesce, survive navigation, expire and isolate mutable drafts', async () => {
  let now = 0, calls = 0;
  const cache = createReadCache(() => now);
  const load = async () => { calls++; return { items: [1] }; };
  const [a, b] = await Promise.all([cache.read('workspace', load), cache.read('workspace', load)]);
  a.items.push(2);
  assert.deepEqual(b.items, [1]);
  assert.deepEqual(await cache.read('workspace', load), b);
  assert.equal(calls, 1);
  now = 30_001;
  await cache.read('workspace', load);
  assert.equal(calls, 2);
  await cache.read('workspace', load, true);
  assert.equal(calls, 3);
});
test('logout or mutation discards late reads even when transport ignores cancellation', async () => {
  const cache = createReadCache();
  let release;
  const result = cache.read('private', () => new Promise(r => { release = r; }));
  cache.clear();
  release({ previousAccount: true });
  await assert.rejects(result, { name: 'AbortError' });
  assert.equal(cache.peek('private'), null);
});
test('cache is bounded and a rejected read can be retried', async () => {
  const cache = createReadCache(Date.now, 2);
  cache.put('a', 1); cache.put('b', 2); cache.put('c', 3);
  assert.equal(cache.peek('a'), null);
  await assert.rejects(cache.read('failed', async () => { throw Error('offline'); }));
  assert.equal(await cache.read('failed', async () => 4), 4);
});

test('authoritative workspace put supersedes only its own in-flight GET', async () => {
  const cache = createReadCache();
  const old = Promise.withResolvers();
  const independent = Promise.withResolvers();
  const first = cache.read('workspace', () => old.promise);
  const follower = cache.read('workspace', () => assert.fail('duplicate read'));
  const other = cache.read('agenda', () => independent.promise);
  cache.put('workspace', { version: 2 });
  const next = Promise.withResolvers();
  const newer = cache.read('workspace', () => next.promise, true);
  old.resolve({ version: 1 });
  independent.resolve(['today']);
  await Promise.all([first, follower].map(p => assert.rejects(p, { name: 'AbortError' })));
  assert.deepEqual(await other, ['today']);
  assert.deepEqual(cache.peek('workspace'), { version: 2 });
  const shared = cache.read('workspace', () => assert.fail('lost newer read'), true);
  next.resolve({ version: 3 });
  assert.deepEqual(await newer, { version: 3 });
  assert.deepEqual(await shared, { version: 3 });
  assert.deepEqual(cache.peek('workspace'), { version: 3 });
});

test('inbox invalidation fences old filters without evicting workspace or unrelated reads',async()=>{
  const cache=createReadCache();
  const base='/v1/provider/notifications';
  const page=base+'?unread=1&before=7';
  const old=Promise.withResolvers();
  const active=Promise.withResolvers();
  const other=cache.read('/v1/provider/workspace',()=>active.promise);
  cache.put(base,{unread_count:3});
  cache.put(base+'?unread=0',{unread_count:3});
  cache.put(base+'-settings',true);
  cache.put('/v1/customer/notifications',true);
  const stale=cache.read(page,()=>old.promise);
  const follower=cache.read(page,()=>assert.fail('duplicate read'),true);
  cache.invalidateList(base);
  assert.equal(cache.peek(base),null);
  assert.equal(cache.peek(base+'?unread=0'),null);
  assert.equal(cache.peek(base+'-settings'),true);
  assert.equal(cache.peek('/v1/customer/notifications'),true);
  const fresh=cache.read(page,async()=>({unread_count:0}));
  old.resolve({unread_count:3});
  active.resolve({version:4});
  await Promise.all([stale,follower].map(read=>assert.rejects(read,{name:'AbortError'})));
  assert.deepEqual(await fresh,{unread_count:0});
  assert.deepEqual(cache.peek(page),{unread_count:0});
  assert.deepEqual(await other,{version:4});
});
