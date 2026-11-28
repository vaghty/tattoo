"use client";
import { siteOnline } from '@/lib/browser-request';
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { BookingFunding, BookingMoney, CustomerBooking } from '@/lib/api/contract';
import { getPublicSite, platformURL } from '@/lib/site-context';
import { MoneyInput, toman, rial, useMoneyCommand, paymentLink, type MoneyAPI } from './shared';
type FundsRead = {api:MoneyAPI;booking:CustomerBooking} & (
 {status:'loading'} | {status:'error';error:Error} | {status:'ready';money:BookingMoney}
);
export function BookingFunds({api,booking,onUpdate}:{api:MoneyAPI;booking:CustomerBooking;onUpdate:()=>void}){
 const [read,setRead]=useState<FundsRead>({api,booking,status:'loading'}),[revision,setRevision]=useState(0),[extra,setExtra]=useState('0'),[useWallet,setUseWallet]=useState(true),[cancelConfirm,setCancelConfirm]=useState(false);const cmd=useMoneyCommand(api);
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
 const held=booking.status==='held',settlement=!!money?.settlement_requested&&!held,due=money?(held?Number(booking.quote.prepayment_rial)-Number(money.online_rial):Number(money.total_rial)-Number(money.online_rial)-Number(money.offline_rial)):0,contribution=money&&useWallet?Math.min(Number(money.available_rial),Math.max(0,due)):0,requestedTopup=Math.max(0,due-contribution)+(Number(extra)||0)*10,minimum=Number(money?.minimum_payment_rial??'1000'),topup=requestedTopup>0?Math.max(minimum,requestedTopup):0;
 async function pay(){try{rial(extra);const out=await cmd.run<BookingFunding>('/v1/customer/bookings/'+booking.id+'/fund',{wallet_rial:String(contribution),topup_rial:String(topup),settlement});if(out?.payment_id)window.location.assign(paymentLink(out.payment_id,'customer',true));else if(out)onUpdate()}catch(e){cmd.setError(e as Error)}}
 return <section className="money-card booking-funds" aria-busy={!current||current.status==='loading'}><h2>{held?'پرداخت و تأیید نوبت':'پرداخت‌های نوبت'}</h2><RequestState error={current?.status==='error'?current.error:null} retry={()=>setRevision(v=>v+1)}/><RequestState error={cmd.error}/>{held&&booking.hold_expires_at?<p className="booking-hold" data-expired={expired} role={expired?'status':'timer'} aria-live={expired?'polite':'off'}>{expired?'مهلت نگه‌داشتن این زمان تمام شد. وضعیت نوبت را بررسی کن؛ پرداخت تازه‌ای برای این زمان انجام نده.':`زمان برایت نگه داشته شده: ${Math.floor(seconds/60).toLocaleString('fa-IR')}:${String(seconds%60).padStart(2,'0')}`}</p>:null}{cmd.unknown?<Button disabled={cmd.busy} onClick={()=>void cmd.retry<BookingFunding>().then(out=>{if(out?.payment_id)window.location.assign(paymentLink(out.payment_id,'customer',true));else if(out)onUpdate()})}>بررسی همان درخواست</Button>:null}{expired?<div className="money-actions"><Button variant="outline" disabled={cmd.busy} onClick={onUpdate}>بررسی وضعیت نوبت</Button>{!cmd.unknown?<Button asChild variant="outline"><Link href={'/booking/?business='+encodeURIComponent(booking.quote.username)+'&services='+encodeURIComponent(booking.quote.services.map(service=>service.id).join(','))}>انتخاب زمان تازه</Link></Button>:<p className="money-help">ابتدا نتیجهٔ همان درخواست را بررسی کن. اگر پرداخت انجام شده باشد، اعتبارت محفوظ است.</p>}</div>:null}{money?<><div className="money-row"><span>پرداخت آنلاین</span><b>{toman(money.online_rial)}</b></div><div className="money-row"><span>دریافت حضوری ثبت‌شده</span><b>{toman(money.offline_rial)}</b></div>{held||settlement?<><label className="campaign-person"><input type="checkbox" checked={useWallet} disabled={cmd.busy||cmd.unknown} onChange={e=>setUseWallet(e.target.checked)}/><span>استفاده از کیف پول وقتی · {toman(money.available_rial)}</span></label>{!getPublicSite()?.tenant?<MoneyInput label="اعتبار اضافه برای کیف پول (اختیاری)" value={extra} onChange={setExtra} disabled={cmd.busy||cmd.unknown}/>:null}<div className="money-row"><span>از کیف پول</span><b>{toman(contribution)}</b></div><div className="money-row"><span>پرداخت در درگاه</span><b>{toman(topup)}</b></div>{requestedTopup>0&&requestedTopup<minimum?<p className="money-help">حداقل پرداخت درگاه {toman(minimum)} است؛ {toman(minimum-requestedTopup)} اضافه در کیف پول می‌ماند.</p>:null}<p className="money-help">اعتبار اضافه در کیف پول می‌ماند. مبلغ نوبت تا پایان خدمت نگهداری می‌شود.</p><Button disabled={!!pending||cmd.busy||cmd.unknown||due<0||(topup>0&&(!money.payments_enabled||!money.refunds_enabled))||expired} onClick={()=>void pay()}>{cmd.unknown?'بررسی همان درخواست':topup?'تأیید و ادامهٔ پرداخت':'تأیید پرداخت از کیف پول'}</Button></>:null}{['held','confirmed'].includes(booking.status)?<div className="money-actions">{!cancelConfirm?<Button variant="outline" disabled={cmd.busy||cmd.unknown} onClick={()=>setCancelConfirm(true)}>لغو نوبت</Button>:<><p className="money-help">تمام مبلغ پرداخت‌شدهٔ نوبت به کیف پول برمی‌گردد. لغو را تأیید می‌کنی؟</p><Button variant="outline" disabled={cmd.busy} onClick={()=>{void cmd.run('/v1/customer/bookings/'+booking.id+'/cancel',{}).then(v=>{if(v)onUpdate()})}}>تأیید لغو نوبت</Button></>}</div>:null}{pending?<Button asChild variant="outline"><Link href={paymentLink(pending.id,'customer')}>ادامهٔ پرداخت در جریان</Link></Button>:null}<Link href={platformURL('/wallet/')}>مشاهدهٔ کیف پول و نوبت‌ها</Link></>:!current||current.status==='loading'?<p role="status">در حال بررسی موجودی…</p>:null}</section>
}
