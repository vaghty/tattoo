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
test('updated worker activates only after static offline fallback is cached',async()=>{
 const handlers={},events=[];
 const self={addEventListener:(name,handler)=>{handlers[name]=handler},skipWaiting:async()=>events.push('activate')};
 const caches={open:async()=>({add:async path=>events.push(path)})};
 vm.runInNewContext(code,{self,caches,URL,URLSearchParams});
 let done;handlers.install({waitUntil:promise=>{done=promise}});await done;
 assert.deepEqual(events,['/offline.html','activate']);
});
