"use client";
import { useEffect } from 'react';
const guards=new Set<symbol>();
const unload=(event:BeforeUnloadEvent)=>{event.preventDefault();event.returnValue=''};
const click=(event:MouseEvent)=>{
 const target=event.target instanceof Element?event.target.closest('a[href]'):null;
 if(!(target instanceof HTMLAnchorElement)||event.defaultPrevented||target.target==='_blank'||event.metaKey||event.ctrlKey||event.shiftKey||event.altKey)return;
 const url=new URL(target.href,location.href);if(url.href===location.href||url.protocol==='tel:')return;
 if(!window.confirm('تغییرات ذخیره نشده یا نتیجهٔ درخواست نامشخص است. از این صفحه خارج می‌شوی؟')){event.preventDefault();event.stopPropagation()}
};
// One listener for nested editors; private drafts stay in memory, never localStorage.
export function useLeaveGuard(active:boolean){
 useEffect(()=>{
  if(!active)return;const id=Symbol();guards.add(id);
  if(guards.size===1){window.addEventListener('beforeunload',unload);document.addEventListener('click',click,true)}
  return()=>{guards.delete(id);if(!guards.size){window.removeEventListener('beforeunload',unload);document.removeEventListener('click',click,true)}};
 },[active]);
}
