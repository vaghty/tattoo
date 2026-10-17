"use client";
import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { BookingFunding, BookingMoney, CustomerBooking, MoneyWallet } from '@/lib/api/contract';
import { MoneyInput, toman, rial, useMoneyCommand, paymentLink, type MoneyAPI } from './shared';
type FundsRead = {api:MoneyAPI;booking:CustomerBooking} & (
 {status:'loading'} | {status:'error';error:Error} | {status:'ready';wallet:MoneyWallet;money:BookingMoney}
);
export function BookingFunds({api,booking,onUpdate}:{api:MoneyAPI;booking:CustomerBooking;onUpdate:()=>void}){
 const [read,setRead]=useState<FundsRead>({api,booking,status:'loading'}),[revision,setRevision]=useState(0),[extra,setExtra]=useState('0'),[useWallet,setUseWallet]=useState(true),[cancelConfirm,setCancelConfirm]=useState(false);const cmd=useMoneyCommand(api);
 // A fresh receipt is a new authoritative read even when its status is the
 // same. Hide the previous funding snapshot before the effect starts so its
 // amounts/actions cannot survive a receipt refresh or API-client change.
 const current=read.api===api&&read.booking===booking?read:null;
 const wallet=current?.status==='ready'?current.wallet:null,money=current?.status==='ready'?current.money:null;
 useEffect(()=>{
  let live=true;const controller=new AbortController();
  setRead({api,booking,status:'loading'});
  void Promise.all([
   api.call<MoneyWallet>('/v1/customer/wallet',{fresh:true,signal:controller.signal}),
   api.call<BookingMoney>('/v1/customer/bookings/'+encodeURIComponent(booking.id)+'/money',{fresh:true,signal:controller.signal}),
  ]).then(([wallet,money])=>{if(live)setRead({api,booking,status:'ready',wallet,money})}).catch(cause=>{
   if(!live||controller.signal.aborted)return;
   controller.abort(); // A failed pair cannot leave its sibling read running.
   const error=cause instanceof Error&&cause.name!=='AbortError'?cause:new Error('اطلاعات پرداخت تغییر کرد؛ دوباره بررسی کن.');
   setRead({api,booking,status:'error',error});
  });
  return()=>{live=false;controller.abort()};
 },[api,booking,revision]);
 const pending=wallet?.payments.find(p=>p.booking_id===booking.id&&!['paid','failed'].includes(p.state));
 const held=booking.status==='held',settlement=!!money?.settlement_requested&&!held,due=money?(held?Number(booking.quote.prepayment_rial)-Number(money.online_rial):Number(money.total_rial)-Number(money.online_rial)-Number(money.offline_rial)):0,contribution=wallet&&useWallet?Math.min(Number(wallet.available_rial),Math.max(0,due)):0,requestedTopup=Math.max(0,due-contribution)+(Number(extra)||0)*10,topup=requestedTopup>0?Math.max(1000,requestedTopup):0;
 async function pay(){try{rial(extra);const out=await cmd.run<BookingFunding>('/v1/customer/bookings/'+booking.id+'/fund',{wallet_rial:String(contribution),topup_rial:String(topup),settlement});if(out?.payment_id)window.location.assign(paymentLink(out.payment_id,'customer'));else if(out)onUpdate()}catch(e){cmd.setError(e as Error)}}
 return <section className="money-card booking-funds" aria-busy={!current||current.status==='loading'}><h2>{held?'پرداخت و تأیید نوبت':'پرداخت‌های نوبت'}</h2><RequestState error={current?.status==='error'?current.error:null} retry={()=>setRevision(v=>v+1)}/><RequestState error={cmd.error}/>{wallet&&money?<><div className="money-row"><span>پرداخت آنلاین</span><b>{toman(money.online_rial)}</b></div><div className="money-row"><span>دریافت حضوری ثبت‌شده</span><b>{toman(money.offline_rial)}</b></div>{held||settlement?<><label className="campaign-person"><input type="checkbox" checked={useWallet} disabled={cmd.busy||cmd.unknown} onChange={e=>setUseWallet(e.target.checked)}/><span>استفاده از کیف پول · {toman(wallet.available_rial)}</span></label><MoneyInput label="اعتبار اضافه برای کیف پول (اختیاری)" value={extra} onChange={setExtra} disabled={cmd.busy||cmd.unknown}/><div className="money-row"><span>از کیف پول</span><b>{toman(contribution)}</b></div><div className="money-row"><span>پرداخت در درگاه</span><b>{toman(topup)}</b></div><p className="money-help">اعتبار اضافه در کیف پول می‌ماند. مبلغ نوبت تا پایان خدمت نگهداری می‌شود.</p><Button disabled={!!pending||cmd.busy||due<0||(topup>0&&(!wallet.payments_enabled||!wallet.refunds_enabled))||(held&&!!booking.hold_expires_at&&Date.now()>=Date.parse(booking.hold_expires_at))} onClick={()=>void pay()}>{cmd.unknown?'بررسی همان درخواست':topup?'تأیید و ادامهٔ پرداخت':'تأیید پرداخت از کیف پول'}</Button></>:null}{['held','confirmed'].includes(booking.status)?<div className="money-actions">{!cancelConfirm?<Button variant="outline" disabled={cmd.busy||cmd.unknown} onClick={()=>setCancelConfirm(true)}>لغو نوبت</Button>:<><p className="money-help">تمام مبلغ پرداخت‌شدهٔ نوبت به کیف پول برمی‌گردد. لغو را تأیید می‌کنی؟</p><Button variant="outline" disabled={cmd.busy} onClick={()=>{void cmd.run('/v1/customer/bookings/'+booking.id+'/cancel',{}).then(v=>{if(v)onUpdate()})}}>تأیید لغو نوبت</Button></>}</div>:null}{pending?<Button asChild variant="outline"><Link href={paymentLink(pending.id,'customer')}>ادامهٔ پرداخت در جریان</Link></Button>:null}<Link href="/wallet/">مشاهدهٔ کیف پول و نوبت‌ها</Link></>:!current||current.status==='loading'?<p role="status">در حال بررسی موجودی…</p>:null}</section>
}
