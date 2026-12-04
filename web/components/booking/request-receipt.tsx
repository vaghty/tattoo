"use client";
import { useEffect } from 'react';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { getPublicSite, platformURL, publicProfileURL } from '@/lib/public-site';
import { useCommand } from '@/components/provider/use-command';
import type { BookingRequestAction } from '@/lib/api/contract';
import { CustomerAuth } from './customer-auth';
import { RequestList, RequestTerms, RequestTimeline, requestStatus, useRequestRead } from './request-details';

export function RequestReceipt({ id }: { id:string }) {
 const {session,profile,status,suspended,error}=useSession('customer');
 useEffect(()=>{void session.ensure()},[session]);
 const list=id==='list';
 return <div className="client-surface booking-surface customer-checkout" data-private-surface="">
  <header className="booking-header"><div className="client-topbar">
    <a href={platformURL('/account/')}>حساب من</a><span className="booking-header-title">درخواست نوبت</span><ThemeToggle/>
  </div></header>
  <main id="main" className="booking-main">
   <section className="booking-content handshake-panel" aria-label="درخواست نوبت">
    <h1>{list?'درخواست‌های نوبت من':'وضعیت درخواست نوبت'}</h1>
    <RequestState pending={status==='unknown'||suspended} error={error} retry={()=>void session.ensure(true)}/>
    {!suspended&&status==='anonymous'&&<CustomerAuth onReady={()=>void session.ensure(true)}/>}
    {!suspended&&status==='authenticated'&&profile&&(list?<RequestList key={profile.id} api={session.api} realm="customer"/>:<CustomerRequest key={profile.id+':'+id} api={session.api} id={id}/>)}
   </section>
  </main>
 </div>;
}

function CustomerRequest({ api,id }: { api:SessionAPI;id:string }) {
 const path='/v1/customer/booking-requests/'+encodeURIComponent(id);
 const {data:request,error,pending,refresh}=useRequestRead(api,path);
 const command=useCommand(api);
 const done=()=>{command.clear();refresh()};
 async function respond(action:BookingRequestAction['action']){
  if(!request)return;
  if(await command.run(path+'/respond',{method:'POST',body:{action,version:request.version,revision:request.revision}}))done();
 }
 useEffect(()=>{
  if(request?.state!=='requested'||command.unknown||command.busy)return;
  const timer=setInterval(()=>{if(!document.hidden&&navigator.onLine)refresh()},20000);
  return()=>clearInterval(timer);
 },[request?.state,command.unknown,command.busy,refresh]);
 const tenant=getPublicSite()?.tenant;
 const disabled=pending||command.busy||command.unknown;
 return <>
  <RequestState error={error} pending={pending} retry={refresh}/>
  <RequestState error={command.error} retry={command.unknown?()=>void respond('cancel'):done}/>
  {!error&&request&&<>
   <p role="status" className="handshake-state">{requestStatus[request.state]}</p>
   <RequestTerms request={request}/>
   {request.state==='requested'&&<p>این زمان هنوز رزرو نشده است. وقتی کسب‌وکار پیشنهاد بدهد، در حسابت می‌بینی.</p>}
   {request.state==='offered'&&<p>اگر زمان یا مبلغ تغییر کرده، فقط با پذیرش همین پیشنهاد ادامه می‌دهی.</p>}
   {request.state==='payment_failed_retryable'&&<p>این تلاش نوبت را قطعی نکرد. می‌توانی جزئیات پرداخت قبلی را ببینی یا منتظر پیشنهاد تازه بمانی.</p>}
   <div className="handshake-actions">
    {request.state==='offered'&&<>
     <Button type="button" disabled={disabled} onClick={()=>void respond('accept')}>پذیرش پیشنهاد</Button>
     <Button variant="outline" type="button" disabled={disabled} onClick={()=>void respond('decline')}>رد پیشنهاد</Button>
    </>}
    {['requested','offered','payment_failed_retryable'].includes(request.state)&&<Button variant="outline" type="button" disabled={disabled} onClick={()=>void respond('cancel')}>لغو درخواست</Button>}
    {request.booking_id&&<Button asChild variant={request.state==='payment_pending'?'default':'outline'}><a
     href={'/booking/?id='+encodeURIComponent(request.booking_id)}>{request.state==='payment_pending'?'رفتن به پرداخت نوبت':'مشاهدهٔ رسید نوبت'}</a></Button>}
    {!request.booking_id&&['declined','cancelled','expired'].includes(request.state)&&<Button asChild variant="outline"><a href={publicProfileURL(request.quote.username)}>انتخاب زمان تازه</a></Button>}
    <Button type="button" variant="outline" disabled={disabled} onClick={done}>به‌روزرسانی وضعیت</Button>
   </div>
   <RequestTimeline request={request}/>
  </>}
  {tenant&&<a href={platformURL('/booking/?request='+encodeURIComponent(id))}>بازکردن همین درخواست در سایت اصلی وقتی</a>}
  <a href={platformURL('/booking/?request=list')}>همهٔ درخواست‌های من</a>
 </>;
}
