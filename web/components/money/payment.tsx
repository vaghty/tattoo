"use client";
import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { platformURL } from '@/lib/site-context';
import { ProviderGate } from '@/components/provider/shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import type { MoneyPayment } from '@/lib/api/contract';
import { CustomerGate, Status, toman, useMoneyCommand, type MoneyAPI } from './shared';
export function PaymentPage(){const search=useSearchParams(),id=search.get('id')??'',realm=search.get('realm')==='provider'?'provider':'customer',resource=realm+':'+id;return realm==='provider'?<ProviderGate title="وضعیت پرداخت" active="/provider/money/">{ctx=><PaymentPanel key={resource} api={ctx.api} realm={realm} id={id}/>}</ProviderGate>:<CustomerGate title="وضعیت پرداخت">{api=><PaymentPanel key={resource} api={api} realm={realm} id={id}/>}</CustomerGate>}
function PaymentPanel({api,realm,id}:{api:MoneyAPI;realm:string;id:string}){const cmd=useMoneyCommand(api);const [payment,setPayment]=useState<MoneyPayment|null>(null),[error,setError]=useState<Error|null>(null),[revision,setRevision]=useState(0);
 useEffect(()=>{
  let live=true,reading=false,terminal=false,failures=0;
  let timer:ReturnType<typeof setTimeout>|null=null,controller:AbortController|null=null;
  const available=()=>document.visibilityState!=='hidden'&&navigator.onLine!==false;
  const clear=()=>{if(timer!==null){clearTimeout(timer);timer=null}};
  const offline=()=>new Error('آفلاین هستی؛ برای بررسی تازهٔ پرداخت دوباره متصل شو.');
  const pause=()=>{clear();controller?.abort();if(live&&navigator.onLine===false){setPayment(null);setError(offline())}};
  const schedule=(delay:number)=>{clear();if(live&&!terminal&&available())timer=setTimeout(()=>void read(),delay)};
  async function read(){
   clear();if(!live||terminal||reading)return;
   if(!id){setError(new Error('شناسهٔ پرداخت مشخص نیست. از کیف پول یا جزئیات نوبت ادامه بده.'));terminal=true;return}
   if(!available()){if(navigator.onLine===false)setError(offline());return}
   reading=true;const current=new AbortController();controller=current;
   try{
    const payment=await api.call<MoneyPayment>('/v1/'+realm+'/payments/'+encodeURIComponent(id),{fresh:true,signal:current.signal});
    if(live&&!current.signal.aborted){setPayment(payment);setError(null);terminal=payment.state==='paid'||payment.state==='failed'||payment.state==='review';failures=0}
   }catch(error){if(live&&!current.signal.aborted){setPayment(null);setError(error instanceof Error&&error.name==='AbortError'?new Error('اطلاعات پرداخت تغییر کرد؛ دوباره بررسی کن.'):error as Error);failures++}}
   finally{
    reading=false;if(controller===current)controller=null;
    if(!current.signal.aborted)schedule(Math.min(4000*2**Math.min(failures,3),30000));
   }
  }
  setPayment(null);setError(null);void read();
  // The realm gate resumes this effect only after account validation on
  // visibility/reconnect. Offline cancellation does not discard command state.
  const visibility=()=>{if(!available())pause()};
  document.addEventListener('visibilitychange',visibility);window.addEventListener('offline',pause);
  return()=>{live=false;pause();document.removeEventListener('visibilitychange',visibility);window.removeEventListener('offline',pause)};
 },[api,realm,id,revision]);
 const back=realm==='provider'?(payment?.purpose==='sms'?'/provider/campaigns/':'/provider/money/'):platformURL('/wallet/');
 return <section className="money-card money-payment"><h2>وضعیت پرداخت</h2><RequestState error={cmd.error}/><RequestState error={error} retry={()=>setRevision(v=>v+1)}/>{!payment?!error?<Skeleton label="در حال بررسی پرداخت…"/>:<Button asChild variant="outline"><Link href={back}>بازگشت به کیف پول</Link></Button>:<><strong className="money-amount">{toman(payment.amount_rial)}</strong><Status value={payment.state}/><p>{payment.state==='paid'?(payment.purpose==='sms'?'اعتبار پیامک به حسابت اضافه شد.':'اعتبار به کیف پولت اضافه شد. اگر مهلت نوبت گذشته باشد، اعتبارت برای رزرو تازه محفوظ است.'):payment.state==='review'?'این پرداخت نیاز به بررسی پشتیبانی دارد. شمارهٔ پیگیری را نگه دار و برای همین پرداخت دوباره پول واریز نکن.':payment.state==='failed'?'این پرداخت تأیید نشد.':'فقط پس از تأیید بانکی، پرداخت نهایی می‌شود. بستن این صفحه روند بررسی را متوقف نمی‌کند.'}</p>{payment.simulated&&payment.state==='ready'?<div className="money-card"><p>محیط شبیه‌سازی؛ هیچ پول واقعی جابه‌جا نمی‌شود.</p><Button disabled={cmd.busy} onClick={()=>void cmd.run('/v1/'+realm+'/payments/'+encodeURIComponent(id)+'/simulate',{state:'settled'}).then(v=>{if(v)setRevision(n=>n+1)})}>شبیه‌سازی پرداخت موفق</Button><Button variant="outline" disabled={cmd.busy} onClick={()=>void cmd.run('/v1/'+realm+'/payments/'+encodeURIComponent(id)+'/simulate',{state:'failed'}).then(v=>{if(v)setRevision(n=>n+1)})}>شبیه‌سازی پرداخت ناموفق</Button></div>:null}{payment.state==='ready'&&payment.redirect_url?<Button asChild><a href={payment.redirect_url} referrerPolicy="origin">رفتن به درگاه امن پرداخت</a></Button>:null}{payment.booking_id?<Button asChild variant="outline"><Link href={'/booking/?id='+payment.booking_id}>مشاهدهٔ وضعیت نوبت</Link></Button>:null}<Button asChild variant="outline"><Link href={back}>بازگشت به {realm==='provider'&&payment.purpose==='sms'?'پیامک‌ها':'کیف پول'}</Link></Button><small>شمارهٔ پیگیری: <bdi>{payment.id}</bdi></small></>}</section>
}
