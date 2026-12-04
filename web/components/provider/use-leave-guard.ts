"use client";
import { useEffect } from 'react';
const guards=new Map<symbol,()=>boolean>();
const active=()=>[...guards.values()].some(check=>check());
export const hasPendingDraft = active;
const unload=(event:BeforeUnloadEvent)=>{if(active()){event.preventDefault();event.returnValue=''}};
const click=(event:MouseEvent)=>{
 if(!active())return;
 const target=event.target instanceof Element?event.target.closest('a[href]'):null;
 if(!(target instanceof HTMLAnchorElement)||event.defaultPrevented||target.target==='_blank'||event.metaKey||event.ctrlKey||event.shiftKey||event.altKey)return;
 const url=new URL(target.href,location.href);if(url.href===location.href||['tel:','sms:','mailto:'].includes(url.protocol)||target.hasAttribute('download'))return;
 if(!window.confirm('تغییرات ذخیره نشده یا نتیجهٔ درخواست نامشخص است. از این صفحه خارج می‌شوی؟')){event.preventDefault();event.stopPropagation()}
};
const traverse=(event:Event)=>{const navigation=event as Event&{navigationType?:string};if(navigation.navigationType==='traverse'&&event.cancelable&&active()&&!window.confirm('تغییرات ذخیره نشده یا نتیجهٔ درخواست نامشخص است. از این صفحه خارج می‌شوی؟'))event.preventDefault()};
const navigation=()=> (window as Window&{navigation?:EventTarget}).navigation;
// One listener for nested editors; private drafts stay in memory, never localStorage.
export function useLeaveGuard(enabled:boolean,check?:()=>boolean){
 useEffect(()=>{
  if(!enabled)return;const id=Symbol();guards.set(id,check??(()=>true));
  if(guards.size===1){window.addEventListener('beforeunload',unload);document.addEventListener('click',click,true);navigation()?.addEventListener('navigate',traverse)}
  return()=>{guards.delete(id);if(!guards.size){window.removeEventListener('beforeunload',unload);document.removeEventListener('click',click,true);navigation()?.removeEventListener('navigate',traverse)}};
 },[enabled,check]);
}
