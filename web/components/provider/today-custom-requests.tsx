"use client";
import { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { ArrowLeft, ClipboardList } from 'lucide-react';
import type { BookingRequestPage } from '@/lib/api/contract';
import type { ProviderContext } from './shell';
import { useCalendarLive } from './use-calendar-live';

export function TodayCustomRequests({api}:{api:ProviderContext['api']}){
 const [rows,setRows]=useState<BookingRequestPage|null>(null);
 const [error,setError]=useState(false);
 const [revision,setRevision]=useState(0);
 const load=useCallback(()=>setRevision(v=>v+1),[]);
 useCalendarLive(load);
 useEffect(()=>{
  const controller=new AbortController();
  void api.call<BookingRequestPage>('/v1/provider/booking-requests?pending_custom=1',{signal:controller.signal,fresh:true})
   .then(page=>{if(!controller.signal.aborted){setRows(page);setError(false)}})
   .catch(()=>{if(!controller.signal.aborted){setRows(null);setError(true)}});
  return()=>controller.abort();
 },[api,revision]);
 if(rows?.items.length===0&&!rows.next_cursor)return (
  <Link className="dh-inbox-quiet" href="/provider/calendar/?request=list">
   <ClipboardList size={17} aria-hidden="true"/>
   <span>درخواست تازه‌ای نداری</span>
   <span>همهٔ درخواست‌ها</span><ArrowLeft size={15} aria-hidden="true"/>
  </Link>
 );
 return <section className="dh-custom-requests" aria-labelledby="today-custom-requests-heading">
  <div><h2 id="today-custom-requests-heading"><ClipboardList size={17} aria-hidden="true"/>درخواست‌های اختصاصی</h2>
   <Link href="/provider/calendar/?request=list">همهٔ درخواست‌ها<ArrowLeft size={15} aria-hidden="true"/></Link></div>
  {rows?.items.length?<ul>{rows.items.slice(0,3).map(item=><li key={item.id}>
   <Link href={'/provider/calendar/?request='+encodeURIComponent(item.id)}>{item.customer_name||'درخواست مشتری'} <span>در انتظار پیشنهاد</span></Link>
  </li>)}</ul>:<p>{error?'فهرست تازه خوانده نشد؛ از صندوق درخواست‌ها بررسی کن.':rows?'بقیهٔ درخواست‌ها را در صندوق ببین.':'در حال خواندن درخواست‌ها…'}</p>}
 </section>;
}
