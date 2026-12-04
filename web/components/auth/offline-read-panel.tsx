"use client";
import dynamic from 'next/dynamic';
import { useEffect,useState,useSyncExternalStore } from 'react';
import { siteOnline } from '@/lib/browser-request';
import type { Session } from './session-provider';
export const OfflineReadPanel=dynamic(()=>import('./offline-read-content').then(m=>m.OfflineReadPanel),{ssr:false,loading:()=> <p role="status">نمای آفلاین در حال آماده‌شدن است…</p>});
export function useOfflineRead(session:Session){
 const v=session.views,revision=useSyncExternalStore(v.subscribe,v.getVersion,()=>0),[tick,expire]=useState(0),until=v.until();
 useEffect(()=>{if(!until)return;const t=setTimeout(()=>expire(n=>n+1),Math.max(1,until-Date.now()+1));return()=>clearTimeout(t)},[revision,until,tick]);
 return {unavailable:revision>0&&(v.isUnreachable()||!siteOnline()),values:v.read()};
}
