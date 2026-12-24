import test from 'node:test';
import assert from 'node:assert/strict';
import { createClient, RequestError } from '../lib/api/client.ts';

const response = (status, body, headers = {}) => new Response(JSON.stringify(body), {status,headers:{'Content-Type':'application/json','X-Request-ID':'req_test',...headers}});

test('mutation timeout has unknown outcome and never retries', async () => {
  let count=0;
  const client=createClient(async()=>{count++;throw new TypeError('network');});
  await assert.rejects(client.request('/v1/customer/bookings',{method:'POST',key:'logical-command',body:{quote:'q'}}),e=>e instanceof RequestError && e.outcomeUnknown);
  assert.equal(count,1);
});

test('one refresh serves concurrent 401s and preserves command key/version/body', async () => {
  const requests=[];let refreshes=0;
  const client=createClient(async(path,options)=>{
    requests.push(options);
    if(options.headers['X-CSRF-Token']!=='fresh')return response(401,{code:'session.expired',message:'expired'});
    return response(200,{saved:true});
  });
  let release;
  const barrier=new Promise(r=>{release=r});
  const rotate=async()=>{refreshes++;await barrier;return 'fresh'};
  const options={method:'POST',key:'logical-command',version:3,body:{value:1}};
  const work=Promise.all([client.authenticated('/v1/customer/bookings',options,rotate),client.authenticated('/v1/customer/bookings',options,rotate)]);
  await new Promise(r=>setTimeout(r,0));release();await work;
  assert.equal(refreshes,1);
  for(const r of requests){assert.equal(r.headers['Idempotency-Key'],'logical-command');assert.equal(r.headers['If-Match'],'"3"');assert.equal(r.body,'{"value":1}');}
});

test('validation/version/rate-limit errors retain actionable status without retry', async()=>{
  for(const status of [400,403,404,409,412,429,503]){
    let count=0;
    const client=createClient(async()=>{count++;return response(status,{code:'guard.failed',message:'guard',details:{name:'required'}},{'Retry-After':'60'})});
    await assert.rejects(client.request('/v1/provider/services'),e=>e.status===status && e.requestID==='req_test' && e.retryAfter===60);
    assert.equal(count,1);
  }
});

test('logout discards late private responses even if fetch ignores abort',async()=>{
  let resolve;
  const client=createClient(()=>new Promise(r=>{resolve=r}));
  const pending=client.request('/v1/customer/profile');
  client.dispose();resolve(response(200,{private:'previous account'}));
  await assert.rejects(pending,e=>e.name==='AbortError');
});

test('API wrapper rejects off-origin and normalized path escapes',async()=>{
  const client=createClient(async()=>{throw new Error('must not fetch')});
  for(const path of ['https://evil.test/v1/a','//evil.test/v1/a','/v1/../outside','/v1/%2e%2e/outside','/v1/\\evil'])await assert.rejects(client.request(path));
});

test('concurrent reads share one fetch but not mutable result objects',async()=>{
 let calls=0,release;const client=createClient(()=>{calls++;return new Promise(r=>{release=r})});
 const a=client.request('/v1/provider/home?date=2026-10-02');const b=client.request('/v1/provider/home?date=2026-10-02');
 release(response(200,{items:[1]}));const [one,two]=await Promise.all([a,b]);one.items.push(2);assert.deepEqual(two.items,[1]);assert.equal(calls,1);
 const next=client.request('/v1/provider/home?date=2026-10-02');release(response(200,{items:[3]}));await next;assert.equal(calls,2);
});
test('a mutation invalidates older reads and does not share subsequent reads',async()=>{
 let release;const client=createClient(async(path,options)=>options.method==='POST'?response(200,{saved:true}):new Promise(r=>{release=r}));
 const pending=client.request('/v1/provider/home');await client.request('/v1/provider/appointments',{method:'POST',key:'one'});release(response(200,{stale:true}));await assert.rejects(pending,e=>e.name==='AbortError');
});
test('reads with caller abort signals remain independent',async()=>{
 let count=0;const client=createClient(async()=>{count++;return response(200,{})});
 await Promise.all([client.request('/v1/provider/home',{signal:new AbortController().signal}),client.request('/v1/provider/home',{signal:new AbortController().signal})]);assert.equal(count,2);
});

test('known offline commands never send or become an uncertain commit', async () => {
 const descriptor=Object.getOwnPropertyDescriptor(globalThis,'navigator');
 Object.defineProperty(globalThis,'navigator',{configurable:true,value:{onLine:false}});
 try {
  let requests=0;const client=createClient(async()=>{requests++;return response(200,{saved:true})});
  await assert.rejects(client.request('/v1/provider/clients',{method:'POST',key:'one',body:{name:'draft'}}),e=>e.code==='network.offline'&&!e.outcomeUnknown);
  assert.equal(requests,0);
 } finally {
  if(descriptor)Object.defineProperty(globalThis,'navigator',descriptor);else delete globalThis.navigator;
 }
});

test('older browsers can cancel reads and receive independent JSON responses', async t => {
  t.mock.method(AbortSignal, 'any', () => assert.fail('requires AbortSignal.any'));
  const previous = globalThis.structuredClone;
  globalThis.structuredClone = undefined;
  try {
    const client = createClient(async (_path, { signal }) => {
      if (signal.aborted) throw new DOMException('cancelled', 'AbortError');
      return response(200, { items: [] });
    });
    const first = client.request('/v1/customer/profile').then(result => result.items.push(1));
    const other = client.request('/v1/customer/profile');
    await first;
    assert.deepEqual(await other, { items: [] });
    const abort = new AbortController();
    abort.abort();
    await assert.rejects(client.request('/v1/customer/profile', { signal: abort.signal }), { name: 'AbortError' });
  } finally {
    globalThis.structuredClone = previous;
  }
});

test('401 recovery serializes the original immutable command after nested form mutation', async () => {
  const started = Promise.withResolvers(), release = Promise.withResolvers();
  const requests = [];
  const client = createClient(async (path, options) => {
    requests.push({ path, ...options });
    return options.headers['X-CSRF-Token'] === 'fresh'
      ? response(200, { saved: true }) : response(401, { code: 'session.expired' });
  });
  const intent = { method: 'PATCH', csrf: 'old', key: 'original-key', version: 3, body: { service: { name: 'قبل' } } };
  const pending = client.authenticated('/v1/provider/workspace', intent, async () => {
    started.resolve(); await release.promise; return 'fresh';
  });
  await started.promise;
  intent.method = 'DELETE'; intent.key = 'different-key'; intent.version = 4;
  intent.body.service.name = 'بعد';
  release.resolve();
  await pending;
  assert.equal(requests.length, 2);
  assert.equal(requests[1].method, requests[0].method);
  assert.equal(requests[1].headers['Idempotency-Key'], requests[0].headers['Idempotency-Key']);
  assert.equal(requests[1].headers['If-Match'], requests[0].headers['If-Match']);
  assert.equal(requests[1].body, requests[0].body);
});

test('401 recovery preserves original multipart fields and upload bytes without persistence', async () => {
  const started = Promise.withResolvers(), release = Promise.withResolvers();
  const requests = [];
  const data = new FormData();
  data.append('question', 'اول');
  data.append('question', 'دوم');
  data.append('image', new Blob(['synthetic-image'], { type: 'image/png' }), 'reference.png');
  const client = createClient(async (_path, options) => {
    const fields = [];
    for (const [k,v] of options.body) fields.push([k, typeof v === 'string' ? v : [v.name, v.type, await v.text()]]);
    requests.push(fields);
    return options.headers['X-CSRF-Token'] === 'fresh' ? response(200, {}) : response(401, { code: 'session.expired' });
  });
  const pending = client.authenticated('/v1/customer/uploads', { method: 'POST', key: 'original-upload', csrf: 'old', body: data }, async () => {
    started.resolve(); await release.promise; return 'fresh';
  });
  await started.promise;
  data.delete('question'); data.set('image', new Blob(['replacement']), 'other.png'); data.append('extra', 'new');
  release.resolve();
  await pending;
  assert.equal(requests.length, 2);
  assert.deepEqual(requests[1], requests[0]);
});

test('an aborted intent cannot leave again after shared auth rotation', async () => {
  const started = Promise.withResolvers(), release = Promise.withResolvers();
  const abort = new AbortController();
  let requests = 0;
  const client = createClient(async (_path, options) => {
    requests++;
    return options.headers['X-CSRF-Token'] === 'fresh' ? response(200, {}) : response(401, { code: 'session.expired' });
  });
  const pending = client.authenticated('/v1/provider/workspace', { method: 'PATCH', signal: abort.signal, csrf: 'old', key: 'one', body: {name: 'draft'} }, async () => {
    started.resolve(); await release.promise; return 'fresh';
  });
  await started.promise;
  abort.abort();
  release.resolve();
  await assert.rejects(pending, { name: 'AbortError' });
  assert.equal(requests, 1);
});

test('overlapping 401s from different observed session tokens never share a rotation result',async()=>{
 const pending=Promise.withResolvers(),entered=Promise.withResolvers();
 const requests=[];
 const client=createClient(async(_path,options)=>{
  requests.push(options.headers['X-CSRF-Token']);
  return options.headers['X-CSRF-Token']==='fresh-old'?response(200,{}):response(401,{});
 });
 const first=client.authenticated('/v1/provider/workspace',{csrf:'old',method:'POST',key:'old-intent'},async()=>{entered.resolve();await pending.promise;return 'fresh-old'});
 await entered.promise;
 await assert.rejects(client.authenticated('/v1/provider/workspace',{csrf:'other',method:'POST',key:'other-intent'},()=>assert.fail('wrong rotation')),e=>e.status===401&&e.code==='auth.session_changed');
 pending.resolve();await first;
 assert.deepEqual(requests,['old','other','fresh-old']);
});
