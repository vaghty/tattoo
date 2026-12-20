"use client";
import { siteOnline } from '@/lib/browser-request';
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { BookingMoney, CustomerBooking } from '@/lib/api/contract';
import { platformURL } from '@/lib/site-context';
import { toman, useMoneyCommand, paymentLink, type MoneyAPI } from './shared';
type FundsRead = {api:MoneyAPI;booking:CustomerBooking} & (
 {status:'loading'} | {status:'error';error:Error} | {status:'ready';money:BookingMoney}
);
export function BookingFunds({api,booking,onUpdate}:{api:MoneyAPI;booking:CustomerBooking;onUpdate:()=>void}){
 const [read,setRead]=useState<FundsRead>({api,booking,status:'loading'}),[revision,setRevision]=useState(0),[cancelConfirm,setCancelConfirm]=useState(false);const cmd=useMoneyCommand(api);
 // A fresh receipt is a new authoritative read even when its status is the
 // same. Hide the previous funding snapshot before the effect starts so its
 // amounts/actions cannot survive a receipt refresh or API-client change.
 const current=read.api===api&&read.booking===booking?read:null;
 const money=current?.status==='ready'?current.money:null;
 useEffect(()=>{
  let live=true;const controller=new AbortController();
  setRead({api,booking,status:'loading'});
  void api.call<BookingMoney>('/v1/customer/bookings/'+encodeURIComponent(booking.id)+'/money',{fresh:true,signal:controller.signal})
   .then(money=>{if(live)setRead({api,booking,status:'ready',money})}).catch(cause=>{
   if(!live||controller.signal.aborted)return;
   const error=cause instanceof Error&&cause.name!=='AbortError'?cause:new Error('اطلاعات پرداخت تغییر کرد؛ دوباره بررسی کن.');
   setRead({api,booking,status:'error',error});
  });
  return()=>{live=false;controller.abort()};
 },[api,booking,revision]);
 const [now,setNow]=useState(Date.now);const update=useRef(onUpdate),commandBusy=useRef(cmd.busy);update.current=onUpdate;commandBusy.current=cmd.busy;
 useEffect(()=>{if(booking.status!=='held')return;let readAt=Date.now();const timer=setInterval(()=>{const time=Date.now();setNow(time);if(time-readAt>=15000&&document.visibilityState!=='hidden'&&siteOnline()&&!commandBusy.current){readAt=time;update.current()}},1000);return()=>clearInterval(timer)},[booking.id,booking.status]);
 const expired=booking.status==='held'&&!!booking.hold_expires_at&&now>=Date.parse(booking.hold_expires_at),seconds=booking.hold_expires_at?Math.max(0,Math.ceil((Date.parse(booking.hold_expires_at)-now)/1000)):0;
 const pending=money?.pending_payment;
 const held=booking.status==='held';
 return <section className="money-card booking-funds" aria-busy={!current||current.status==='loading'}>
  <h2>سوابق پرداخت نوبت</h2>
  <RequestState error={current?.status==='error'?current.error:null} retry={()=>setRevision(v=>v+1)}/>
  <RequestState error={cmd.error}/>
  {held&&booking.hold_expires_at?<p className="booking-hold" role={expired?'status':'timer'} aria-live={expired?'polite':'off'}>
    {expired?'مهلت نگه‌داشتن این زمان تمام شد.':`زمان باقی‌مانده تا پایان مهلت: ${Math.floor(seconds/60).toLocaleString('fa-IR')}:${String(seconds%60).padStart(2,'0')}`}
  </p>:null}
  {cmd.unknown?<Button disabled={cmd.busy} onClick={()=>void cmd.retry().then(result=>{if(result)onUpdate()})}>بررسی همان درخواست لغو</Button>:null}
  {expired?<div className="money-actions">
    <Button variant="outline" disabled={cmd.busy} onClick={onUpdate}>بررسی وضعیت نوبت</Button>
    {!cmd.unknown&&!cmd.busy?<Button asChild variant="outline"><Link href={'/booking/?business='+encodeURIComponent(booking.quote.username)+'&services='+encodeURIComponent(booking.quote.services.map(service=>service.id).join(','))}>انتخاب زمان تازه</Link></Button>:null}
  </div>:null}
  {money?<>
    <div className="money-row"><span>پرداخت آنلاین</span><b>{toman(money.online_rial)}</b></div>
    <div className="money-row"><span>دریافت حضوری ثبت‌شده</span><b>{toman(money.offline_rial)}</b></div>
    {held||money.settlement_requested?<p className="money-help">پرداخت آنلاین برای این نوبت فعال نیست.</p>:null}
    {['held','confirmed'].includes(booking.status)&&!cmd.unknown?<div className="money-actions">
      {!cancelConfirm?<Button variant="outline" disabled={cmd.busy} onClick={()=>setCancelConfirm(true)}>لغو نوبت</Button>:<>
        <p>لغو این نوبت را تأیید می‌کنی؟</p>
        <Button variant="outline" disabled={cmd.busy} onClick={()=>setCancelConfirm(false)}>انصراف</Button>
        <Button variant="outline" disabled={cmd.busy} onClick={()=>void cmd.run('/v1/customer/bookings/'+encodeURIComponent(booking.id)+'/cancel',{}).then(v=>{if(v)onUpdate()})}>تأیید لغو نوبت</Button>
      </>}
    </div>:null}
    {pending?<Button asChild variant="outline"><Link href={paymentLink(pending.id,'customer')}>پیگیری پرداخت قبلی</Link></Button>:null}
    <Link href={platformURL('/wallet/')}>مشاهدهٔ نوبت‌های من</Link>
  </>:!current||current.status==='loading'?<p role="status">در حال بررسی سوابق…</p>:null}
 </section>
}
