"use client";
import { Activity, useEffect, useState } from 'react';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { OfflineReadPanel, useOfflineRead } from '@/components/auth/offline-read-panel';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { getPublicSite, platformURL, publicProfileURL } from '@/lib/public-site';
import { useCommand } from '@/components/provider/use-command';
import type { BookingAvailability, BookingRequestAction } from '@/lib/api/contract';
import { DatePicker } from '@/components/ui/date-picker';
import { today } from '@/lib/format';
import { addDays } from './format';
import { CustomerAuth } from './customer-auth';
import { RequestList, RequestTerms, RequestTimeline, requestStatus, offerNeedsRefresh, useOfferClock, useRequestRead } from './request-details';

export function RequestReceipt({ id }: { id:string }) {
 const {session,profile,status,suspended,error}=useSession('customer');
 useEffect(()=>{void session.ensure()},[session]);
 const list=id==='list';
 const offline=useOfflineRead(session);
 const preview=offline.unavailable&&status!=='anonymous';
 return <div className="client-surface booking-surface customer-checkout" data-private-surface="">
  <header className="booking-header"><div className="client-topbar">
    <a href={platformURL('/account/')}>حساب من</a><span className="booking-header-title">درخواست نوبت</span><ThemeToggle/>
  </div></header>
  <main id="main" className="booking-main">
   <section className="booking-content handshake-panel" aria-label="درخواست نوبت">
    <h1>{list?'درخواست‌های نوبت من':'وضعیت درخواست نوبت'}</h1>
    {preview&&<OfflineReadPanel page={list?'/booking/':'/private-detail/'} realm="customer" values={offline.values} retry={()=>void session.resume()}/>}
    <Activity mode={preview?'hidden':'visible'}><RequestState pending={status==='unknown'||suspended} error={error} retry={()=>void session.ensure(true)}/>
    {!suspended&&status==='anonymous'&&<CustomerAuth onReady={()=>void session.ensure(true)}/>}
    {!suspended&&status==='authenticated'&&profile&&(list?<RequestList key={profile.id} api={session.api} realm="customer"/>:<CustomerRequest key={profile.id+':'+id} api={session.api} id={id}/>)}
    </Activity>
   </section>
  </main>
 </div>;
}

function CustomerRequest({ api,id }: { api:SessionAPI;id:string }) {
 const path='/v1/customer/booking-requests/'+encodeURIComponent(id);
 const {data:request,error,pending,refresh}=useRequestRead(api,path);
 const command=useCommand(api);
 const done=()=>{command.clear();refresh()};
 const custom=request?.kind==='custom';
 const legacyDeposit=Boolean(request?.proposal&&[request.proposal.deposit_rial,request.proposal.prepayment_rial].some(value=>value&&value!=='0'));
 const now=useOfferClock(request?[request]:[]);
 const stale=request && offerNeedsRefresh(request,now);
 const choose=!stale&&!legacyDeposit&&custom&&request.state==='offered'&&request.proposal&&!request.proposal.date;
 const [date,setDate]=useState(today),[start,setStart]=useState('');
 const [slots,setSlots]=useState<BookingAvailability|null>(null),[slotError,setSlotError]=useState<Error|null>(null),[slotRead,setSlotRead]=useState(0);
 const [loadingSlots,setLoadingSlots]=useState(false);
 const version=request?.version, revision=request?.revision;
 useEffect(()=>{
  if(!choose||!version||!revision)return;
  const controller=new AbortController();
  setSlots(null);setStart('');setSlotError(null);setLoadingSlots(true);
  const query=new URLSearchParams({date,version:String(version),revision:String(revision)});
  void api.call<BookingAvailability>(path+'/slots?'+query,{signal:controller.signal,fresh:true})
   .then(value=>{if(!controller.signal.aborted)setSlots(value)})
   .catch(err=>{if(!controller.signal.aborted&&err instanceof Error)setSlotError(err)})
   .finally(()=>{if(!controller.signal.aborted)setLoadingSlots(false)});
  return()=>controller.abort();
 },[api,path,Boolean(choose),version,revision,date,slotRead]);
 async function respond(action:BookingRequestAction['action']){
  if(!request||pending||command.busy||command.unknown||offerNeedsRefresh(request,Date.now()))return;
  const body:BookingRequestAction={action,version:request.version,revision:request.revision};
  if(action==='accept'&&choose){if(!start||slots?.date!==date)return;body.date=date;body.start=start}
  if(await command.run(path+'/respond',{method:'POST',body}))done();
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
  <RequestState error={command.error} retry={command.unknown?()=>void command.retry().then(ok=>{if(ok)done()}):()=>{done();setSlotRead(n=>n+1)}}/>
  {!error&&request&&<>
   <div role="status" aria-atomic="true" className="request-summary" data-state={stale?'stale':request.state}>
    <p className="handshake-state">{stale?'مهلت پیشنهاد باید دوباره بررسی شود.':requestStatus[request.state]}</p>
    {request.state==='requested'&&<p>{custom?'درخواست ارسال شد و هنوز نوبتی ثبت نشده. وقتی کسب‌وکار مدت و شرایط را پیشنهاد دهد، اینجا می‌بینی.':'این زمان هنوز رزرو نشده است. وقتی کسب‌وکار پیشنهاد بدهد، در حسابت می‌بینی.'}</p>}
    {!stale&&request.state==='offered'&&<p>{legacyDeposit?'برای ادامه از کسب‌وکار پیشنهاد تازه بخواه.':'نوبت توست که پیشنهاد را بررسی کنی. این زمان تا تأیید نهایی رزرو نمی‌شود.'}</p>}
    {request.state==='payment_failed_retryable'&&<p>این تلاش نوبت را قطعی نکرد. می‌توانی جزئیات پرداخت قبلی را ببینی یا منتظر پیشنهاد تازه بمانی.</p>}
    {request.state==='accepted'&&<p>پیشنهاد را پذیرفتی. برای اطمینان از ثبت نوبت، وضعیت را به‌روزرسانی کن.</p>}
    {request.state==='confirmed'&&request.booking_id&&<p>زمان قطعی و جزئیات را در رسید نوبت ببین.</p>}
   </div>
   <RequestTerms request={request} realm="customer"/>
   {choose&&<fieldset className="custom-offer-form" disabled={disabled}>
    <legend>انتخاب وقت از تقویم</legend>
    <div className="handshake-edit">
     <DatePicker label="تاریخ نوبت" value={date} min={today()} max={addDays(today(),180)} onChange={value=>{setStart('');setDate(value)}}/>
     <label>ساعت آزاد<select value={start} disabled={loadingSlots||slots?.date!==date||slots.slots.length===0} onChange={event=>setStart(event.target.value)}>
      <option value="">انتخاب ساعت</option>{slots?.slots.map(item=><option key={item.start} value={item.start}>{item.start} تا {item.end}</option>)}
     </select></label>
    </div>
    <RequestState error={slotError} pending={loadingSlots} retry={()=>{done();setSlotRead(n=>n+1)}}/>
    {slots?.date===date&&!slots.slots.length&&<p>وقتی به اندازهٔ مدت این خدمت آزاد نیست. روز دیگری انتخاب کن.</p>}
   </fieldset>}
   <div className="handshake-actions">
    {!stale&&request.state==='offered'&&<>
     <Button type="button" disabled={disabled||legacyDeposit||Boolean(choose&&(!start||loadingSlots||slots?.date!==date))} onClick={()=>void respond('accept')}>
      {custom?'تأیید نهایی نوبت':'پذیرش پیشنهاد'}
     </Button>
     <Button variant="outline" type="button" disabled={disabled} onClick={()=>void respond('decline')}>رد پیشنهاد</Button>
    </>}
    {stale&&<Button type="button" disabled={disabled} onClick={refresh}>بررسی دوبارهٔ پیشنهاد</Button>}
    {!stale&&['requested','offered','payment_failed_retryable'].includes(request.state)&&<Button variant="outline" type="button" disabled={disabled} onClick={()=>void respond('cancel')}>لغو درخواست</Button>}
    {request.booking_id&&request.state==='confirmed'&&<Button asChild variant="outline"><a
     href={'/booking/?id='+encodeURIComponent(request.booking_id)}>مشاهدهٔ رسید نوبت</a></Button>}
    {!request.booking_id&&['declined','cancelled','expired'].includes(request.state)&&<Button asChild variant="outline"><a href={publicProfileURL(request.quote.username)}>{custom?'بازگشت به کسب‌وکار':'انتخاب زمان تازه'}</a></Button>}
    <Button type="button" variant="outline" disabled={disabled} onClick={done}>به‌روزرسانی وضعیت</Button>
   </div>
   <RequestTimeline request={request}/>
  </>}
  {tenant&&<a href={platformURL('/booking/?request='+encodeURIComponent(id))}>بازکردن همین درخواست در سایت اصلی وقتی</a>}
  <a href={platformURL('/booking/?request=list')}>همهٔ درخواست‌های من</a>
 </>;
}
