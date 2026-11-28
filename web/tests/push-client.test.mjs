import * as browserRequest from '../lib/browser-request.ts';
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import vm from 'node:vm';
import ts from 'typescript';
const source=await readFile(new URL('../lib/notifications/push.ts',import.meta.url),'utf8');
const code=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
const clientSource=await readFile(new URL('../lib/api/client.ts',import.meta.url),'utf8');
const clientCode=ts.transpileModule(clientSource,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
function adapter(env={}){
 const values=new Map();let prompts=0;
 let sequence=0;const randomUUID=()=> `12345678-1234-1234-1234-${String(++sequence).padStart(12,'0')}`;
 const clientContext={exports:{},require:()=>({...browserRequest,commandKey:randomUUID}),crypto:{randomUUID},URL,AbortController,AbortSignal,FormData,DOMException,fetch,setTimeout,clearTimeout};vm.runInNewContext(clientCode,clientContext);
 const context={exports:{},require:()=>clientContext.exports,process:{env},localStorage:{getItem:key=>values.get(key),setItem:(key,value)=>values.set(key,value)},crypto:{randomUUID},window:{Notification:{}},Notification:{requestPermission:async()=>{prompts++;return 'granted'}},setTimeout,clearTimeout};
 vm.runInNewContext(code,context);return {api:context.exports,client:clientContext.exports,values,prompts:()=>prompts};
}
test('mock device opt-in never asks browser permission or stores a token',async()=>{
 const a=adapter({NODE_ENV:'development'});const calls=[];
 await a.api.enableDevice({call:async(...args)=>{calls.push(args)}},'mock');
 assert.equal(a.prompts(),0);assert.equal(a.api.pushMode,'mock');assert.equal(calls[0][0],'/v1/provider/notification-devices');assert.equal(calls[0][1].body.transport,'mock');assert.equal(calls[0][1].body.token,'');assert.equal(a.values.size,1);assert.equal(a.api.installationID(),a.api.installationID());
});
test('missing Firebase configuration fails before asking permission',async()=>{
 const a=adapter({NEXT_PUBLIC_PUSH_MODE:'firebase'});
 await assert.rejects(a.api.enableDevice({call:async()=>assert.fail('must not register')},'fcm'));
 assert.equal(a.prompts(),0);
});
test('production defaults to off and disable revokes only this installation',async()=>{
 const a=adapter({NODE_ENV:'production'});const calls=[];
 await a.api.disableDevice({call:async(...args)=>calls.push(args)},'mock');
 assert.equal(a.api.pushMode,'off');assert.equal(calls[0][1].method,'DELETE');assert.equal(calls[0][1].body.installation_id,a.api.installationID());assert.equal(a.prompts(),0);
});
test('test notification sends idempotency header and preserves intent after unknown outcome',async()=>{
 const a=adapter();const sent=[];let fail=true;
 const client=a.client.createClient(async(path,options)=>{sent.push({path,options});if(fail)throw new Error('offline');return new Response(JSON.stringify({devices:2}),{status:200,headers:{'Content-Type':'application/json'}})});
 const api={call:client.request},intent={current:null};
 await assert.rejects(a.api.sendTestNotification(api,intent));const key=intent.current;assert.ok(key);
 fail=false;assert.equal((await a.api.sendTestNotification(api,intent)).devices,2);assert.equal(intent.current,null);
 assert.equal(sent[0].options.headers['Idempotency-Key'],key);assert.equal(sent[1].options.headers['Idempotency-Key'],key);assert.equal(sent[0].options.body,sent[1].options.body);
 await a.api.sendTestNotification(api,intent);assert.notEqual(sent[2].options.headers['Idempotency-Key'],key);
});
test('known server rejection discards test notification intent',async()=>{
 const a=adapter(),intent={current:null};const client=a.client.createClient(async()=>new Response(JSON.stringify({code:'request.denied',message:'Denied',request_id:''}),{status:403,headers:{'Content-Type':'application/json'}}));
 await assert.rejects(a.api.sendTestNotification({call:client.request},intent));assert.equal(intent.current,null);
});
