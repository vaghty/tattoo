"use client";
import { siteOnline } from '@/lib/browser-request';
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { platformURL } from '@/lib/site-context';
import { ProviderGate } from '@/components/provider/shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { ProPurchaseReceipt } from '@/components/subscription/receipt';
import { opaqueResourceID } from '@/lib/checkout-links';
import type { MoneyPayment } from '@/lib/api/contract';
import { CustomerGate, Status, toman, useMoneyCommand, type MoneyAPI } from './shared';
type PaymentSnapshot = MoneyPayment & { subscription_order_id?: string };
const offlinePaymentError = new Error('آفلاین هستی؛ برای بررسی تازهٔ پرداخت دوباره متصل شو.');

function offlinePaymentPanel(retry: () => void) {
  return <section className="money-card money-payment"><h2>وضعیت پرداخت</h2>
    <RequestState error={offlinePaymentError} retry={retry}/>
    <p>تا اتصال دوباره نمی‌توان وضعیت پرداخت را تأیید کرد. برای همین پرداخت دوباره پول واریز نکن.</p>
    <Button asChild variant="outline"><Link href={platformURL('/wallet/')}>بازگشت به نوبت‌های من</Link></Button>
  </section>;
}

export function PaymentPage(){const search=useSearchParams(),id=search.get('id')??'',realm=search.get('realm')==='provider'?'provider':'customer',resource=realm+':'+id,launch=search.get('start')==='1';return realm==='provider'?<ProviderGate title="وضعیت پرداخت" active="/provider/subscription/">{ctx=><PaymentPanel key={resource} api={ctx.api} realm={realm} id={id} launch={launch}/>}</ProviderGate>:<CustomerGate title="وضعیت پرداخت" renderOffline={offlinePaymentPanel}>{api=><PaymentPanel key={resource} api={api} realm={realm} id={id} launch={launch}/>}</CustomerGate>}
function PaymentPanel({api,realm,id,launch}:{api:MoneyAPI;realm:string;id:string;launch:boolean}){const cmd=useMoneyCommand(api);const [payment,setPayment]=useState<PaymentSnapshot|null>(null),[error,setError]=useState<Error|null>(null),[revision,setRevision]=useState(0),[redirecting,setRedirecting]=useState(false),[redirectError,setRedirectError]=useState<Error|null>(null);
 const launchPending=useRef(launch);
 const allowed=realm==='provider'&&payment?.id===id&&(payment.purpose==='subscription'||payment.purpose==='sms');
 const gateway=allowed&&payment?.redirect_url?safeGateway(payment.redirect_url):null;
 useEffect(()=>{
  if(!launchPending.current||payment?.state!=='ready'||payment.simulated||!gateway)return;
  launchPending.current=false;
  // Consume only the explicit launch intent before leaving. A bank callback or
  // browser Back returns to status checking and cannot restart the gateway.
  const current=new URL(window.location.href);current.searchParams.delete('start');
  window.history.replaceState(window.history.state,'',current.pathname+current.search);
  setRedirecting(true);setRedirectError(null);
  let fallback:ReturnType<typeof setTimeout>|undefined;
  const timer=setTimeout(()=>{
   try{window.location.assign(gateway);fallback=setTimeout(()=>{setRedirecting(false);setRedirectError(new Error('درگاه باز نشد. اتصال را بررسی کن؛ می‌توانی همین پرداخت را ادامه بدهی یا وضعیتش را دوباره بخوانی.'))},2500)}
   catch{setRedirecting(false);setRedirectError(new Error('درگاه باز نشد. همین پرداخت را با دکمهٔ ادامه باز کن.'))}
  },250);
  return()=>{clearTimeout(timer);if(fallback)clearTimeout(fallback)};
 },[payment?.state,payment?.simulated,gateway]);
 useEffect(()=>{
  let live=true,reading=false,terminal=false,failures=0;
  let timer:ReturnType<typeof setTimeout>|null=null,controller:AbortController|null=null;
  const available=()=>document.visibilityState!=='hidden'&&siteOnline();
  const clear=()=>{if(timer!==null){clearTimeout(timer);timer=null}};
  const pause=()=>{clear();controller?.abort();if(live&&!siteOnline()){setPayment(null);setError(offlinePaymentError)}};
  const schedule=(delay:number)=>{clear();if(live&&!terminal&&available())timer=setTimeout(()=>void read(),delay)};
  let currentState='';
  const paymentStateDelay=()=>failures?Math.min(4000*2**Math.min(failures,3),30000):['created','requesting'].includes(currentState)?1000:4000;
  async function read(){
   clear();if(!live||terminal||reading)return;
   if(!id){setError(new Error(realm==='provider'?'شناسهٔ پرداخت مشخص نیست. از صفحهٔ اشتراک ادامه بده.':'شناسهٔ پرداخت مشخص نیست. از فهرست نوبت‌ها یا جزئیات نوبت ادامه بده.'));terminal=true;return}
   if(!available()){if(!siteOnline())setError(offlinePaymentError);return}
   reading=true;const current=new AbortController();controller=current;
   try{
    const payment=await api.call<PaymentSnapshot>('/v1/'+realm+'/payments/'+encodeURIComponent(id),{fresh:true,signal:current.signal});
    if(payment.id!==id)throw new Error('شناسهٔ رسید با درخواست یکسان نیست. دوباره بررسی کن.');
    if(live&&!current.signal.aborted){setPayment(payment);currentState=payment.state;setError(null);terminal=payment.state==='paid'||payment.state==='failed'||payment.state==='review';failures=0}
   }catch(error){if(live&&!current.signal.aborted){setPayment(null);setError(error instanceof Error&&error.name==='AbortError'?new Error('اطلاعات پرداخت تغییر کرد؛ دوباره بررسی کن.'):error as Error);failures++}}
   finally{
    reading=false;if(controller===current)controller=null;
    if(!current.signal.aborted)schedule(paymentStateDelay());
   }
  }
  setPayment(null);setError(null);void read();
  // The realm gate resumes this effect only after account validation on
  // visibility/reconnect. Offline cancellation does not discard command state.
  const visibility=()=>{if(!available())pause()};
  document.addEventListener('visibilitychange',visibility);window.addEventListener('offline',pause);
  return()=>{live=false;pause();document.removeEventListener('visibilitychange',visibility);window.removeEventListener('offline',pause)};
 },[api,realm,id,revision]);
 const back=realm==='provider'?'/provider/subscription/':platformURL('/wallet/');
 if(realm==='provider'&&payment?.purpose==='subscription'&&payment.state==='paid'&&opaqueResourceID(payment.subscription_order_id)){
  return <ProPurchaseReceipt key={payment.subscription_order_id} api={api} orderID={payment.subscription_order_id} paymentID={payment.id} amountRial={payment.amount_rial}/>;
 }
 return <section className="money-card money-payment"><h2>وضعیت پرداخت</h2><RequestState error={cmd.error}/><RequestState error={redirectError} retry={()=>{setRedirecting(false);setRedirectError(null);setRevision(v=>v+1)}}/><RequestState error={error} retry={()=>setRevision(v=>v+1)}/>{!payment?!error?<Skeleton label="در حال بررسی پرداخت…"/>:<Button asChild variant="outline"><Link href={back}>بازگشت به {realm==='provider'?'اشتراک':'نوبت‌های من'}</Link></Button>:<><strong className="money-amount">{toman(payment.amount_rial)}</strong><Status value={payment.state}/><p>{payment.state==='paid'?(payment.purpose==='subscription'?'پرداخت اشتراک تأیید شد. وضعیت دوره را در صفحهٔ اشتراک ببین.':payment.purpose==='sms'?'اعتبار پیامک به حسابت اضافه شد.':'پرداخت قبلی تأیید شده است. وضعیت نوبت را جداگانه بررسی کن.'):payment.state==='review'?'این پرداخت نیاز به بررسی پشتیبانی دارد. شمارهٔ پیگیری را نگه دار و برای همین پرداخت دوباره پول واریز نکن.':payment.state==='failed'?'این پرداخت تأیید نشد.':!allowed&&payment.state==='ready'?'این صفحه فقط برای پیگیری پرداخت قبلی است.':'فقط پس از تأیید بانکی، پرداخت نهایی می‌شود. بستن این صفحه روند بررسی را متوقف نمی‌کند.'}</p>{allowed&&payment.simulated&&payment.state==='ready'?<div className="money-card"><p>محیط شبیه‌سازی؛ هیچ پول واقعی جابه‌جا نمی‌شود.</p><Button disabled={cmd.busy} onClick={()=>void cmd.run('/v1/'+realm+'/payments/'+encodeURIComponent(id)+'/simulate',{state:'settled'}).then(v=>{if(v)setRevision(n=>n+1)})}>شبیه‌سازی پرداخت موفق</Button><Button variant="outline" disabled={cmd.busy} onClick={()=>void cmd.run('/v1/'+realm+'/payments/'+encodeURIComponent(id)+'/simulate',{state:'failed'}).then(v=>{if(v)setRevision(n=>n+1)})}>شبیه‌سازی پرداخت ناموفق</Button></div>:null}{redirecting?<p role="status" className="money-help">در حال اتصال به درگاه امن پرداخت…</p>:null}{payment.state==='ready'&&gateway?<Button asChild><a href={gateway} referrerPolicy="origin">{redirecting?'باز کردن درگاه پرداخت':'ادامه در درگاه امن پرداخت'}</a></Button>:null}{payment.state==='ready'&&allowed&&payment.redirect_url&&!gateway?<p role="alert" className="money-help">نشانی درگاه قابل استفاده نیست. وضعیت همین پرداخت را دوباره بررسی کن.</p>:null}{payment.booking_id?<Button asChild variant="outline"><Link href={'/booking/?id='+encodeURIComponent(payment.booking_id)}>مشاهدهٔ وضعیت نوبت</Link></Button>:null}<Button asChild variant="outline"><Link href={back}>بازگشت به {realm==='provider'?'اشتراک':'نوبت‌های من'}</Link></Button><small>شمارهٔ پیگیری: <bdi>{payment.id}</bdi></small></>}</section>
}

function safeGateway(value:string){try{const url=new URL(value);return url.origin==='https://ipg.vandar.io'&&!url.username&&!url.password&&!url.search&&!url.hash&&url.pathname.startsWith('/v4/')&&url.pathname.length>4?url.href:null}catch{return null}}
