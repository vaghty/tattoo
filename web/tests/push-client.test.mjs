import * as browserRequest from '../lib/browser-request.ts';
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import vm from 'node:vm';
import ts from 'typescript';
const source=await readFile(new URL('../lib/notifications/push.ts',import.meta.url),'utf8');
const code=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
const installSource=await readFile(new URL('../lib/notifications/installation.ts',import.meta.url),'utf8');
const installCode=ts.transpileModule(installSource,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
const clientSource=await readFile(new URL('../lib/api/client.ts',import.meta.url),'utf8');
const clientCode=ts.transpileModule(clientSource,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
const mockState={devices:[],mock_enabled:true,remote_enabled:false};
const remoteState={devices:[],mock_enabled:false,remote_enabled:true};
const config={NEXT_PUBLIC_PUSH_MODE:'firebase',NEXT_PUBLIC_FIREBASE_API_KEY:'synthetic',NEXT_PUBLIC_FIREBASE_PROJECT_ID:'synthetic',NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID:'synthetic',NEXT_PUBLIC_FIREBASE_APP_ID:'synthetic',NEXT_PUBLIC_FIREBASE_VAPID_KEY:'synthetic'};
function adapter(env={},overrides={}){
 const values=new Map();let prompts=0, sdkLoads=0, tokenReads=0, deletes=0, workerCalls=0, scope='old', visible=true, sessionCSRF='session-A';
 let sequence=0;const randomUUID=()=> `12345678-1234-1234-1234-${String(++sequence).padStart(12,'0')}`;
 const clientContext={exports:{},require:()=>({...browserRequest,commandKey:randomUUID}),crypto:{randomUUID},URL,AbortController,AbortSignal,FormData,DOMException,fetch,setTimeout,clearTimeout};vm.runInNewContext(clientCode,clientContext);
 const permission={permission:'default',requestPermission:async()=>{prompts++;const result=overrides.permission?await overrides.permission(): 'granted';permission.permission=result;return result}};
 const registration={showNotification:async()=>{}};
 const sdk={isSupported:async()=>true,getMessaging:()=>({}),getToken:async()=>{tokenReads++;return overrides.token?await overrides.token(): 'synthetic-fake-token'},deleteToken:async()=>{deletes++}};
 const firebaseApp={getApps:()=>[],initializeApp:()=>({})};
 const storage={getItem:key=>values.get(key),setItem:(key,value)=>values.set(key,value)}, installationContext={exports:{},localStorage:storage};vm.runInNewContext(installCode,installationContext);
 const modules=n=>n==='./installation'?installationContext.exports:n==='firebase/app'?(sdkLoads++,firebaseApp):n==='firebase/messaging'?(sdkLoads++,sdk):n.includes('session-cookie')?{csrf:()=>sessionCSRF}:clientContext.exports;
 const context={exports:{},require:modules,process:{env},localStorage:storage,crypto:{randomUUID},window:{Notification:{},PushManager:{},isSecureContext:true},document:{get hidden(){return !visible}},navigator:{serviceWorker:{register:async()=>{workerCalls++;return registration},ready:Promise.resolve(registration)}},Notification:permission,DOMException,setTimeout,clearTimeout};vm.runInNewContext(code,context);
 const bound=(call,realm='provider',signal=new AbortController().signal)=>{const api={call,commandScope:()=>scope};return context.exports.deviceContext(api,realm,signal,context.exports.deviceOwner(api,realm))};
 return {api:context.exports,client:clientContext.exports,values,prompts:()=>prompts,sdkLoads:()=>sdkLoads,tokenReads:()=>tokenReads,deletes:()=>deletes,workerCalls:()=>workerCalls,bound,setScope:s=>{scope=s},setCSRF:s=>{sessionCSRF=s},hide:()=>{visible=false},permission};
}
test('mock device opt-in never asks browser permission or stores a token',async()=>{
 const a=adapter({NODE_ENV:'development'});const calls=[];
 await a.api.enableDevice(a.bound(async(...args)=>{calls.push(args)}),'mock',mockState);
 assert.equal(a.prompts(),0);assert.equal(a.api.pushMode,'mock');assert.equal(calls[0][0],'/v1/provider/notification-devices');assert.equal(calls[0][1].body.transport,'mock');assert.equal(calls[0][1].body.token,'');assert.equal(a.values.size,1);assert.equal(a.api.installationID(),a.api.installationID());
});
test('missing Firebase configuration fails before asking permission',async()=>{
 const a=adapter({NEXT_PUBLIC_PUSH_MODE:'firebase'});
 await assert.rejects(a.api.enableDevice(a.bound(async()=>assert.fail('must not register')),'fcm',remoteState));
 assert.equal(a.prompts(),0);
});
test('production defaults to off and disable revokes only this installation',async()=>{
 const a=adapter({NODE_ENV:'production'});const calls=[];a.api.installationID();
 await a.api.disableDevice(a.bound(async(...args)=>calls.push(args)));
 assert.equal(a.api.pushMode,'off');assert.equal(calls[0][1].method,'DELETE');assert.equal(calls[0][1].body.installation_id,a.api.installationID());assert.equal(a.prompts(),0);
});
test('test notification sends idempotency header and preserves intent after unknown outcome',async()=>{
 const a=adapter();const sent=[];let fail=true;
 const client=a.client.createClient(async(path,options)=>{sent.push({path,options});if(fail)throw new Error('offline');return new Response(JSON.stringify({devices:2}),{status:200,headers:{'Content-Type':'application/json'}})});
 const ctx=a.bound(client.request),intent={current:null};
 await assert.rejects(a.api.sendTestNotification(ctx,intent));const key=intent.current;assert.ok(key);
 fail=false;assert.equal((await a.api.sendTestNotification(ctx,intent)).devices,2);assert.equal(intent.current,null);
 assert.equal(sent[0].options.headers['Idempotency-Key'],key);assert.equal(sent[1].options.headers['Idempotency-Key'],key);assert.equal(sent[0].options.body,sent[1].options.body);
 await a.api.sendTestNotification(ctx,intent);assert.notEqual(sent[2].options.headers['Idempotency-Key'],key);
});
test('known server rejection discards test notification intent',async()=>{
 const a=adapter(),intent={current:null};const client=a.client.createClient(async()=>new Response(JSON.stringify({code:'request.denied',message:'Denied',request_id:''}),{status:403,headers:{'Content-Type':'application/json'}}));
 await assert.rejects(a.api.sendTestNotification(a.bound(client.request),intent));assert.equal(intent.current,null);
});
test('both realms use only their own explicitly scoped device endpoints',async()=>{
 const a=adapter({NODE_ENV:'development'}),calls=[];
 for(const realm of ['customer','provider']){
   const ctx=a.bound(async (...args)=>{calls.push(args);return mockState},realm);
   await a.api.deviceState(ctx);await a.api.enableDevice(ctx,'mock',mockState);await a.api.disableDevice(ctx);
 }
 assert.deepEqual(calls.map(c=>[c[0],c[1].method??'GET']),[
  ['/v1/customer/notification-devices','GET'],['/v1/customer/notification-devices','POST'],['/v1/customer/notification-devices','DELETE'],
  ['/v1/provider/notification-devices','GET'],['/v1/provider/notification-devices','POST'],['/v1/provider/notification-devices','DELETE']]);
 assert.equal(a.prompts(),0);assert.equal(a.sdkLoads(),0);
 const customer=a.bound(async()=>assert.fail('no customer mock fanout test'),'customer');
 await assert.rejects(a.api.sendTestNotification(customer,{current:null}));
});
test('remote disabled, absent remote capability and wrong mock mode cannot trigger Firebase or prompt',async()=>{
 const a=adapter(config);const ctx=a.bound(async()=>assert.fail('no register'));
 for(const caps of [{...remoteState,remote_enabled:false},{devices:[],mock_enabled:false}]){
   assert.equal(a.api.registrationAvailable(caps,'fcm'),false);
   await assert.rejects(a.api.enableDevice(ctx,'fcm',caps));
 }
 await assert.rejects(a.api.enableDevice(ctx,'mock',mockState));
 assert.equal(a.prompts(),0);assert.equal(a.sdkLoads(),0);assert.equal(a.values.size,0);
});
test('explicit Firebase opt-in registers scoped token and no token is persisted; disable never deletes shared endpoint',async()=>{
 const a=adapter(config),calls=[];
 const ctx=a.bound(async(...args)=>calls.push(args),'customer');
 await a.api.enableDevice(ctx,'fcm',remoteState);
 assert.equal(a.prompts(),1);assert.equal(a.tokenReads(),1);
 assert.equal(calls[0][0],'/v1/customer/notification-devices');
 assert.equal(calls[0][1].body.token,'synthetic-fake-token');
 assert.equal(a.values.size,1);assert.ok(![...a.values.values()].includes('synthetic-fake-token'));
 await a.api.disableDevice(ctx);assert.equal(calls[1][1].method,'DELETE');assert.equal(a.deletes(),0);
});
test('renewal never prompts when permission is default or denied, and granted renewal uses existing registration',async()=>{
 const a=adapter(config);let calls=0;const ctx=a.bound(async()=>{calls++});
 await assert.rejects(a.api.enableDevice(ctx,'fcm',remoteState,false));
 a.permission.permission='denied';await assert.rejects(a.api.enableDevice(ctx,'fcm',remoteState,false));
 assert.equal(a.prompts(),0);assert.equal(a.tokenReads(),0);assert.equal(calls,0);
 a.permission.permission='granted';await a.api.enableDevice(ctx,'fcm',remoteState,false);
 assert.equal(a.prompts(),0);assert.equal(a.tokenReads(),1);assert.equal(calls,1);
});
test('account replacement during permission prompt cannot call SDK or registration',async()=>{
 let resolve;const a=adapter(config,{permission:()=>new Promise(r=>resolve=r)});
 const ctx=a.bound(async()=>assert.fail('stale registration'));
 const pending=a.api.enableDevice(ctx,'fcm',remoteState);
 a.setScope('new');resolve('granted');
 await assert.rejects(pending,{name:'AbortError'});
 assert.equal(a.sdkLoads(),0);assert.equal(a.values.size,0);
});
test('account replacement or component close during SDK token result never binds the token',async()=>{
 for(const mode of ['scope','abort','hidden']){
   let resolve,begin;const started=new Promise(r=>begin=r);
   const a=adapter(config,{token:()=>{begin();return new Promise(r=>resolve=r)}});a.permission.permission='granted';
   const controller=new AbortController(),ctx=a.bound(async()=>assert.fail('stale register'),'customer',controller.signal);
   const pending=a.api.enableDevice(ctx,'fcm',remoteState);await started;
   if(mode==='scope')a.setScope('different');else if(mode==='abort')controller.abort();else a.hide();
   resolve('synthetic-token');await assert.rejects(pending,{name:'AbortError'});
   assert.equal(a.values.size,0);
 }
});
test('device state/disable do not allocate installation when no local ID exists; stale GET is fenced',async()=>{
 const a=adapter(config);
 let resolve;const ctx=a.bound(()=>new Promise(r=>resolve=r));
 const pending=a.api.deviceState(ctx);a.setScope('new');resolve(remoteState);
 await assert.rejects(pending,{name:'AbortError'});
 assert.equal(a.values.size,0);
 await assert.rejects(a.api.disableDevice(a.bound(async()=>assert.fail('no local binding'))));
 assert.equal(a.values.size,0);
});


test('stale-render regression must never apply a previously loaded settings action to new stable API scope',async()=>{
 const a=adapter({NODE_ENV:'development'});let scope='old-render', writes=0;
 const api={commandScope:()=>scope,call:async()=>{writes++}};
 const renderOwner=a.api.deviceOwner(api,'provider'),lifetime=new AbortController();
 scope='replacement-session';
 await assert.rejects(async()=>{
   const ctx=a.api.deviceContext(api,'provider',lifetime.signal,renderOwner);
   await a.api.enableDevice(ctx,'mock',mockState);
 });
 assert.equal(writes,0);
});
test('same-profile replacement session cookie fences a stale render and an already-pending permission gesture',async()=>{
 let resolve;const a=adapter(config,{permission:()=>new Promise(r=>resolve=r)});
 const scope='unchanged-profile-epoch';
 const api={commandScope:()=>scope,call:async()=>assert.fail('stale binding')};
 const owner=a.api.deviceOwner(api,'customer'),controller=new AbortController();
 const ctx=a.api.deviceContext(api,'customer',controller.signal,owner);
 const pending=a.api.enableDevice(ctx,'fcm',remoteState);
 a.setCSRF('independent-session-B');resolve('granted');
 await assert.rejects(pending,{name:'AbortError'});
 assert.throws(()=>a.api.deviceContext(api,'customer',controller.signal,owner),{name:'AbortError'});
 assert.equal(a.sdkLoads(),0);
});
