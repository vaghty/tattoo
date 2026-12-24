import test from 'node:test';
import assert from 'node:assert/strict';
import { authClient } from '../lib/api/auth.ts';

const body=(id, token)=>({id,realm:'provider',csrf_token:token,memberships:[{business_id:'biz_'+id,location_id:'loc',practitioner_id:'p'}]});
const response=(status,value)=>new Response(JSON.stringify(value),{status,headers:{'Content-Type':'application/json'}});
function browser(t, fetcher, onLock=async fn=>fn()){
  const document={cookie:'provider_csrf=old'};
  const previous={};
  for(const [name,value] of Object.entries({document,navigator:{onLine:true,locks:{request:(_key,fn)=>onLock(fn)}},window:new EventTarget()})){
    previous[name]=Object.getOwnPropertyDescriptor(globalThis,name);
    Object.defineProperty(globalThis,name,{value,configurable:true});
  }
  t.mock.method(globalThis,'fetch',(path,options)=>fetcher(path,options,document));
  t.after(()=>{for(const [name,d] of Object.entries(previous))if(d)Object.defineProperty(globalThis,name,d);else delete globalThis[name]});
  return document;
}
const command={method:'POST',key:'original',body:{date:'2026-12-29'}};

test('a command rejected under an old account cannot use another account token while awaiting the rotation lock',async t=>{
  const calls=[];
  const doc=browser(t,async(path,options)=>{
    calls.push({path,csrf:options.headers['X-CSRF-Token']});
    if(path.endsWith('/profile'))return response(200,body('new','foreign'));
    return response(options.headers['X-CSRF-Token']==='foreign'?200:401,{code:'session.expired'});
  },async fn=>{doc.cookie='provider_csrf=foreign';return fn()});
  const api=authClient('provider');
  await assert.rejects(api.call('/v1/provider/appointments',command),e=>e.status===401&&e.code==='auth.session_changed');
  assert.equal(calls.filter(r=>r.path.endsWith('/appointments')).length,1);
  assert.equal(calls.some(r=>r.csrf==='foreign'),false);
});

test('a different token discovered between the profile check and refresh cannot authorize old intent',async t=>{
  const calls=[];
  browser(t,async(path,options,doc)=>{
    calls.push({path,csrf:options.headers['X-CSRF-Token']});
    if(path.endsWith('/profile')){doc.cookie='provider_csrf=foreign';return response(401,{code:'session.expired'})}
    if(path.endsWith('/auth/refresh'))return response(200,body('other','foreign'));
    return response(options.headers['X-CSRF-Token']==='foreign'?200:401,{});
  });
  await assert.rejects(authClient('provider').call('/v1/provider/appointments',command),e=>e.status===401&&e.code==='auth.session_changed');
  assert.equal(calls.some(r=>r.path.endsWith('/auth/refresh')),false);
  assert.equal(calls.filter(r=>r.path.endsWith('/appointments')).length,1);
});

test('same-session refresh still repeats exactly the original authenticated command',async t=>{
  const calls=[];
  browser(t,async(path,options,doc)=>{
    calls.push({path,csrf:options.headers['X-CSRF-Token'],key:options.headers['Idempotency-Key'],body:options.body});
    if(path.endsWith('/profile'))return response(401,{});
    if(path.endsWith('/auth/refresh')){doc.cookie='provider_csrf=fresh';return response(200,body('same','fresh'))}
    return response(options.headers['X-CSRF-Token']==='fresh'?200:401,{saved:true});
  });
  const api=authClient('provider');
  const result=await api.call('/v1/provider/appointments',command);
  assert.deepEqual(result,{saved:true});
  const writes=calls.filter(r=>r.path.endsWith('/appointments'));
  assert.equal(writes.length,2);
  assert.deepEqual({...writes[0],csrf:'fresh'},writes[1]);
  assert.equal(calls.find(r=>r.path.endsWith('/auth/refresh')).csrf,'old');
});

test('after observing a profile, an external cookie replacement never becomes a stale write credential',async t=>{
  const sent=[];
  const doc=browser(t,async(path,options)=>{
    sent.push(options.headers['X-CSRF-Token']);
    assert.equal(path,'/v1/provider/appointments');
    return response(options.headers['X-CSRF-Token']==='foreign'?200:403,{code:'auth.csrf'});
  });
  const api=authClient('provider');
  api.bind(body('same','old'));
  doc.cookie='provider_csrf=foreign';
  await assert.rejects(api.call('/v1/provider/appointments',command),e=>e.status===401&&e.code==='auth.session_changed');
  assert.deepEqual(sent,[]);
});

test('same actor refresh renews the memory binding for later deliberate writes',async t=>{
  const tokens=[];
  browser(t,async(path,options,doc)=>{
    if(path.endsWith('/profile'))return response(401,{});
    if(path.endsWith('/auth/refresh')){doc.cookie='provider_csrf=fresh';return response(200,body('same','fresh'))}
    tokens.push(options.headers['X-CSRF-Token']);
    return response(options.headers['X-CSRF-Token']==='fresh'?200:401,{saved:true});
  });
  const api=authClient('provider');
  api.bind(body('same','old'));
  await api.call('/v1/provider/appointments',command);
  await api.call('/v1/provider/appointments',{...command,key:'new-intent'});
  assert.deepEqual(tokens,['old','fresh','fresh']);
});

test('verified account identity must also match a refresh result, even if cookie was renewed',async t=>{
  const tokens=[];
  browser(t,async(path,options,doc)=>{
    if(path.endsWith('/profile'))return response(401,{});
    if(path.endsWith('/auth/refresh')){doc.cookie='provider_csrf=fresh';return response(200,body('other','fresh'))}
    tokens.push(options.headers['X-CSRF-Token']);
    return response(options.headers['X-CSRF-Token']==='fresh'?200:401,{});
  });
  const api=authClient('provider');
  api.bind(body('same','old'));
  await assert.rejects(api.call('/v1/provider/appointments',command),e=>e.status===401&&e.code==='auth.session_changed');
  assert.deepEqual(tokens,['old']);
});

test('bound private GET cannot start or disclose results after replacement; profile is revalidation only',async t=>{
 const calls=[],started=Promise.withResolvers(),release=Promise.withResolvers();
 const doc=browser(t,async(path)=>{
  calls.push(path);
  if(path.endsWith('/profile'))return response(200,body('new','foreign'));
  started.resolve();await release.promise;return response(200,{private:'foreign'});
 });
 const api=authClient('provider');
 api.bind(body('same','old'));
 const pending=api.call('/v1/provider/clients');
 await started.promise;doc.cookie='provider_csrf=foreign';release.resolve();
 await assert.rejects(pending,e=>e.code==='auth.session_changed');
 await assert.rejects(api.call('/v1/provider/clients'),e=>e.code==='auth.session_changed');
 assert.equal(calls.length,1);
 const now=await api.profile();
 assert.equal(now.id,'new');
 api.bind(now);
 assert.equal(api.current(),true);
});

test('unbound personalized POST never returns a stale account result after cookie replacement',async t=>{
 const started=Promise.withResolvers(),release=Promise.withResolvers();
 const doc=browser(t,async(path,options)=>{
  assert.equal(path,'/v1/provider/appointments');
  assert.equal(options.headers['X-CSRF-Token'],'old');
  started.resolve();await release.promise;return response(200,{private:'old-account'});
 });
 const api=authClient('provider');
 const pending=api.call('/v1/provider/appointments',command);
 await started.promise;doc.cookie='provider_csrf=foreign';release.resolve();
 await assert.rejects(pending,{name:'AbortError'});
});

test('malformed or mismatched profile must not bind an actor or a CSRF credential',async t=>{
  browser(t,async()=>assert.fail('malformed profile must not issue a request'));
  const api=authClient('provider');
  for(const profile of [{...body('same','old'),csrf_token:undefined},{...body('same','foreign')},{...body('same','old'),realm:'customer'},{...body('same','old'),memberships:null}]){
    assert.throws(()=>api.bind(profile),e=>e.code==='auth.session_changed');
  }
});
