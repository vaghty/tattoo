import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import vm from 'node:vm';
const code=await readFile(new URL('../public/sw.js',import.meta.url),'utf8');
function worker(visible=false){
 const handlers={},shown=[],opened=[],messages=[];
 const self={location:{origin:'https://app.example'},addEventListener:(event,handler)=>{handlers[event]=handler},registration:{showNotification:async(...args)=>{shown.push(args)}},clients:{matchAll:async()=>visible?[{visibilityState:'visible',postMessage:value=>messages.push(value)}]:[],openWindow:async value=>opened.push(value)}};
 vm.runInNewContext(code,{self,URL,URLSearchParams});
 async function dispatch(name,value){let done;handlers[name]({...value,waitUntil:p=>{done=p}});await done}
 return {dispatch,shown,opened,messages};
}
test('background push uses generic content and a single notification',async()=>{
 const w=worker();await w.dispatch('push',{data:{json:()=>({notification:{title:'Private customer name'},data:{path:'/provider/calendar/?date=2026-10-02'}})}});
 assert.equal(w.shown.length,1);assert.equal(w.shown[0][0],'وقتی');assert.equal(w.shown[0][1].data.path,'/provider/calendar/?date=2026-10-02');assert.ok(!JSON.stringify(w.shown).includes('Private'));
});
test('foreground push invalidates the inbox and shows exactly once for userVisibleOnly',async()=>{
 const w=worker(true);await w.dispatch('push',{data:{json:()=>({})}});assert.equal(w.shown.length,1);assert.equal(w.messages[0].type,'barbers-notification');
});
test('notification click never opens external or unsupported destinations',async()=>{
 for(const path of ['https://evil.example','//evil.example','/\\evil.example','/v1/provider/profile','/provider/../account/','/%2e%2e/account/']){
  const w=worker();await w.dispatch('notificationclick',{notification:{close(){},data:{path}}});assert.equal(w.opened[0],'/');
 }
});
test('notification click preserves an allowed destination without arbitrary parameters',async()=>{
 const w=worker();await w.dispatch('notificationclick',{notification:{close(){},data:{path:'/provider/calendar/?date=2026-10-02&appointment=apt_abc123&token=private#unsafe'}}});assert.equal(w.opened[0],'/provider/calendar/?date=2026-10-02&appointment=apt_abc123');
});

test('ordinary booking notifications open their scoped same-origin receipt',async()=>{
 for(const realm of ['customer','provider']){
  const w=worker(),path='/booking/?realm='+realm+'&id=apt_fixture123';
  await w.dispatch('push',{data:{json:()=>({data:{path}})}});
  assert.equal(w.shown.length,1);
  assert.equal(w.shown[0][1].data.path,path);
  await w.dispatch('notificationclick',{notification:{close(){},data:w.shown[0][1].data}});
  assert.deepEqual(w.opened,[path]);
 }
});
test('booking receipt links retain only the recognized realm and appointment',async()=>{
 const w=worker(),path='/booking/?realm=customer&id=apt_fixture123';
 await w.dispatch('notificationclick',{notification:{close(){},data:{path:path+'&date=2026-10-02#ignored'}}});
 assert.deepEqual(w.opened,[path]);
 for(const malformed of ['/booking/','/booking/?realm=customer','/booking/?realm=staff&id=apt_fixture123','/booking/?realm=customer&id=unknown',
   '/booking/?realm=provider&realm=customer&id=apt_fixture123','/booking/?realm=customer&id=apt_fixture123&id=apt_fixture456']){
  const rejected=worker();
  await rejected.dispatch('notificationclick',{notification:{close(){},data:{path:malformed}}});
  assert.deepEqual(rejected.opened,['/']);
 }
});

const strictData=(realm,notification_id,path)=>({realm,notification_id,path,tag:'vaghty-'+realm+'-'+notification_id});
test('strict FCM data supports current approved sender routes and per-event tags',async()=>{
 const routes=[
  ['provider','/booking/?realm=provider&id=apt_test-4'],['customer','/booking/?realm=customer&id=apt_test-4'],
  ['provider','/provider/calendar/?request=breq_sample'],['customer','/booking/?request=breq_sample'],
  ['provider','/provider/profile/?review=cmt_sample'],['customer','/account/'],
  ['provider','/'],['provider','/provider/account/'],['provider','/provider/subscription/']
 ];
 const w=worker(true);
 for(const [index,[realm,path]] of routes.entries()){
   const id=String(index+1);
   await w.dispatch('push',{data:{json:()=>({data:strictData(realm,id,path),notification:{title:'Private'}})}});
   const options=w.shown.at(-1)[1];
   assert.equal(options.tag,'vaghty-'+realm+'-'+id);
   assert.equal(options.data.path,path);assert.equal(options.data.realm,realm);
   assert.equal(w.messages.at(-1).realm,realm);assert.ok(!JSON.stringify(w.shown.at(-1)).includes('Private'));
   await w.dispatch('notificationclick',{notification:{close(){},data:options.data}});
   assert.equal(w.opened.at(-1),path);
 }
 assert.equal(new Set(w.shown.map(row=>row[1].tag)).size,routes.length);
 const same=strictData('provider','1','/booking/?realm=provider&id=apt_test-4');
 await w.dispatch('push',{data:{json:()=>({data:same})}});
 assert.equal(w.shown.at(-1)[1].tag,w.shown[0][1].tag);
});
test('strict FCM rejects foreign realm, malformed path/id/tag, arbitrary query and private external route fields',async()=>{
 const paths=['https://evil.example','//evil.example','/booking/?realm=provider&id=apt_here','/booking/?realm=customer&id=apt_here&id=apt_again','/booking/?realm=customer&id=apt_here&token=secret','/booking/?realm=customer&id=apt_here\n','/booking/?realm=customer&id=apt_here#fragment','/booking/?id=apt_here&realm=customer','/booking/?request=breq_ok&request=breq_other','/business/@username?review=cmt_sample','/provider/profile/?review=cmt_sample','/payment/?realm=customer&id=pay_test','/provider/../account/','/booking/?realm=customer&id=apt_'+ 'a'.repeat(97)];
 const rejected=paths.map(path=>strictData('customer','1',path));
 for(const id of ['0','01','-1','1\n','9223372036854775808','99999999999999999999'])rejected.push(strictData('customer',id,'/booking/?request=breq_ok'));
 rejected.push({...strictData('customer','1','/booking/?request=breq_ok'),tag:'unsafe'});
 rejected.push({...strictData('customer','1','/booking/?request=breq_ok'),token:'secret'});
 for(const data of rejected){
   const w=worker();await w.dispatch('push',{data:{json:()=>({data})}});
   assert.equal(w.shown.length,1);assert.equal(w.shown[0][1].data.path,'/account/');assert.equal(w.shown[0][1].tag,'barbers-inbox');
   await w.dispatch('notificationclick',{notification:{close(){},data:w.shown[0][1].data}});
   assert.deepEqual(w.opened,['/account/']);
 }
});
test('click focuses only the exact existing destination, not an arbitrary editor tab',async()=>{
 const handlers={},opened=[],focused=[],navigated=[];
 const realm='customer',path='/booking/?realm=customer&id=apt_test';
 const tabs=[{url:'https://app.example/provider/services/',focus:async()=>focused.push('editor'),navigate:async p=>navigated.push(p)},
  {url:'https://app.example'+path,focus:async()=>focused.push('exact')}];
 const self={location:{origin:'https://app.example'},addEventListener:(name,h)=>handlers[name]=h,clients:{matchAll:async()=>tabs,openWindow:async p=>opened.push(p)}};
 vm.runInNewContext(code,{self,URL,URLSearchParams});
 async function click(){let done;handlers.notificationclick({notification:{close(){},data:strictData(realm,'1',path)},waitUntil:p=>done=p});await done}
 await click();assert.deepEqual(focused,['exact']);assert.deepEqual(opened,[]);
 tabs.pop();await click();assert.deepEqual(navigated,[]);assert.deepEqual(opened,[path]);
});
