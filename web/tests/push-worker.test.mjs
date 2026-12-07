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
