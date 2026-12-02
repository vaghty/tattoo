"use client";
import { siteOnline } from '@/lib/browser-request';
import Link from 'next/link';
import { FinanceReauthenticate } from './reauthenticate';
import { useEffect, useState } from 'react';
import { Wallet, ArrowUpRight, ArrowDownLeft, CalendarDays, ChevronLeft, ShieldCheck, RefreshCw } from 'lucide-react';
import { ProviderGate } from '@/components/provider/shell';
import { Button } from '@/components/ui/button';
import { DatePicker } from '@/components/ui/date-picker';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import type { FinancialIdentity, MoneyWallet, MoneyPayment } from '@/lib/api/contract';
import { CustomerGate, MoneyInput, Status, toman, rial, digits, useMoneyCommand, paymentLink, type MoneyAPI } from './shared';
export function CustomerWallet(){return <CustomerGate title="نوبت‌ها و کیف پول">{api=><WalletPanel api={api} realm="customer"/>}</CustomerGate>}
export function ProviderMoney(){return <ProviderGate title="کیف پول و تسویه" active="/provider/money/">{ctx=><WalletPanel api={ctx.api} realm="provider"/>}</ProviderGate>}
type BookingItem={id:string;status:string;starts_at:string;service_name:string;total_rial:string};
function WalletPanel({api,realm}:{api:MoneyAPI;realm:'provider'|'customer'}){
 const provider=realm==='provider',base='/v1/'+realm;const [data,setData]=useState<MoneyWallet|null>(null),[bookings,setBookings]=useState<BookingItem[]|null>(null),[bookingsError,setBookingsError]=useState<Error|null>(null),[amount,setAmount]=useState('100000'),[action,setAction]=useState<'topup'|'refund'|'withdraw'|'sms'>(provider?'withdraw':'topup'),[error,setError]=useState<Error|null>(null),[notice,setNotice]=useState(''),[revision,setRevision]=useState(0);const cmd=useMoneyCommand(api);
 useEffect(()=>{
  let live=true,reading=false;const controller=new AbortController();
  const read=async()=>{
   if(document.visibilityState==='hidden'||!siteOnline()||reading)return;reading=true;
   const tasks:Promise<unknown>[]=[api.call<MoneyWallet>(base+'/wallet',{fresh:true,signal:controller.signal}).then(v=>{if(live){setData(v);setError(null)}}).catch(e=>{if(live)setError(e)})];
   if(!provider)tasks.push(api.call<{items:BookingItem[]}>('/v1/customer/bookings',{fresh:true,signal:controller.signal}).then(v=>{if(live){setBookings(v.items);setBookingsError(null)}}).catch(e=>{if(live)setBookingsError(e)}));
   await Promise.allSettled(tasks);reading=false;
  };void read();const t=setInterval(()=>void read(),15000);window.addEventListener('focus',read);
  return()=>{live=false;controller.abort();clearInterval(t);window.removeEventListener('focus',read)}
 },[api,base,provider,revision]);
 async function submit(){try{const value=rial(amount);if(action==='topup'&&Number(value)<Number(data?.minimum_payment_rial??'1000'))throw new Error('حداقل پرداخت درگاه '+toman(data?.minimum_payment_rial??'1000')+' است.');setNotice('');const path=action==='topup'?'/payments':action==='refund'?'/wallet/refunds':action==='sms'?'/wallet/sms':'/wallet/withdrawals';const out=await cmd.run<MoneyPayment|{id:string}>(base+path,action==='topup'?{amount_rial:value,quantity:0}:action==='sms'?{quantity:Number(digits(amount))}:{amount_rial:value});if(!out)return;if(action==='topup'){window.location.assign(paymentLink(out.id,realm,true));return}setNotice('درخواست ثبت شد؛ وضعیت نهایی در همین صفحه نمایش داده می‌شود.');setRevision(v=>v+1)}catch(e){cmd.setError(e as Error)}}
 return <div className="money-page" data-realm={realm}>
 {provider ? <div className="money-heading">
  <div><h2>دریافت‌ها و برداشت‌ها</h2><p>موجودی، مبالغ در انتظار و وضعیت برداشت‌ها را ببین.</p></div>
  <Button variant="outline" aria-label="به‌روزرسانی موجودی" onClick={() => setRevision(value => value + 1)}><RefreshCw size={17} aria-hidden="true"/></Button>
 </div> : null}
 <RequestState error={error} retry={()=>setRevision(v=>v+1)}/><RequestState error={cmd.error}/>{provider?<FinanceReauthenticate api={api} error={cmd.error} onReady={()=>cmd.setError(null)}/>:null}{notice?<p className="money-notice" role="status">{notice}</p>:null}
 {!provider ? <section className="money-card booking-list" id="bookings" aria-labelledby="customer-bookings-title">
   <div className="wallet-bookings-heading">
    <h2 id="customer-bookings-title"><CalendarDays size={19} aria-hidden="true"/>نوبت‌های من</h2>
    <Button variant="outline" size="icon" aria-label="به‌روزرسانی نوبت‌ها و موجودی" onClick={() => setRevision(value => value + 1)}><RefreshCw size={17} aria-hidden="true"/></Button>
   </div>
   <RequestState error={bookingsError} retry={() => setRevision(value => value + 1)}/>
   {!bookings && !bookingsError ? <Skeleton label="در حال خواندن نوبت‌ها…"/> :
    bookings?.length ? bookings.map(booking => <Link className="money-row wallet-booking-row" key={booking.id} href={'/booking/?id=' + encodeURIComponent(booking.id)}>
     <span><b>{booking.service_name}</b><small><time dateTime={booking.starts_at}>{new Date(booking.starts_at).toLocaleString('fa-IR', { timeZone: 'Asia/Tehran', dateStyle: 'medium', timeStyle: 'short' })}</time></small></span>
     <Status value={booking.status}/><ChevronLeft size={17} aria-hidden="true"/>
    </Link>) : !bookingsError ? <div className="money-empty"><p>هنوز نوبتی ثبت نکرده‌ای.</p><Button asChild variant="outline"><Link href="/discover/">پیداکردن آرایشگاه</Link></Button></div> : null}
  </section> : null}
 {!data?!error?<Skeleton label="در حال خواندن کیف پول…"/>:null:<><section className="money-balance"><div><Wallet size={25}/><span>{provider?'درآمد قابل برداشت':'موجودی قابل استفاده'}</span><strong>{toman(data.available_rial)}</strong></div><div><span>نزد نوبت‌ها</span><b>{toman(data.held_rial)}</b><small>{provider?'پس از پایان خدمت آزاد می‌شود':'تا انجام یا لغو نوبت نگهداری می‌شود'}</small></div></section>
 {provider?<section className="money-card"><h2>اعتبار خریداری‌شده</h2><strong>{toman(data.spending_rial??'0')}</strong><p className="money-help">برای خرید اعتبار پیامک؛ مبلغ استفاده‌نشده به منبع پرداخت برمی‌گردد و جزو درآمد قابل برداشت نیست.</p></section>:null}
 <div className="money-columns"><section className="money-card"><h2>{provider?'برداشت درآمد':'مدیریت اعتبار'}</h2>{<div className="money-tabs">{provider?<><button aria-pressed={action==='withdraw'} disabled={cmd.busy||cmd.unknown} onClick={()=>setAction('withdraw')}>برداشت درآمد</button><button aria-pressed={action==='sms'} disabled={cmd.busy||cmd.unknown} onClick={()=>setAction('sms')}>خرید پیامک از اعتبار</button></>:null}<button aria-pressed={action==='topup'} disabled={cmd.busy||cmd.unknown} onClick={()=>setAction('topup')}>افزایش اعتبار</button><button aria-pressed={action==='refund'} disabled={cmd.busy||cmd.unknown} onClick={()=>setAction('refund')}>بازگشت اعتبار</button></div>}
 <form onSubmit={e=>{e.preventDefault();void submit()}}><MoneyInput unit={action==='sms'?'پیامک':'تومان'} label={action==='sms'?'تعداد پیامک':action==='withdraw'?'مبلغ برداشت':'مبلغ'} value={amount} onChange={setAmount} disabled={cmd.busy||cmd.unknown}/><p className="money-help">{action==='topup'?'حداقل پرداخت درگاه '+toman(data.minimum_payment_rial??'1000')+' است. ':null}{action==='sms'?'هر پیامک ۱٬۰۰۰ تومان؛ فقط از اعتبار خریداری‌شده کسر می‌شود.':action==='withdraw'?'حداقل برداشت ۵٬۰۰۰ تومان است. زمان واریز به چرخهٔ بانکی بستگی دارد.':action==='refund'?'اعتبار استفاده‌نشده به همان منبع پرداخت برمی‌گردد. مبلغ در زمان بررسی قابل خرج‌کردن نیست.':provider?'اعتبار خریداری‌شده برای هزینهٔ پیامک قابل استفاده است.':'این اعتبار برای همهٔ نوبت‌های تو قابل استفاده است.'}</p>
 <Button disabled={cmd.busy||!amount||(action==='withdraw'?(!data.payouts_enabled||data.kyc.state!=='verified'):action==='sms'?!data.sms_enabled:(action==='topup'?(!data.payments_enabled||!data.refunds_enabled):!data.refunds_enabled))}>{cmd.busy?'در حال ثبت…':cmd.unknown?'بررسی همان درخواست':action==='withdraw'?'درخواست برداشت':action==='sms'?'خرید اعتبار پیامک':action==='refund'?'درخواست بازگشت وجه':'ادامه و پرداخت'}</Button></form>
 {provider&&!data.payouts_enabled?<p className="money-help">برداشت در حال حاضر در دسترس نیست؛ موجودی و سوابق را می‌توانی ببینی.</p>:null}{(!data.payments_enabled||!data.refunds_enabled)&&!provider?<p className="money-help">افزایش اعتبار هنوز فعال نیست؛ موجودی و سوابق تو محفوظ است.</p>:null}{provider&&data.kyc.state!=='verified'?<p className="money-help">برای برداشت، ابتدا اطلاعات هویتی را تکمیل کن.</p>:null}</section>
 {provider?<KYCForm api={api} data={data} onSaved={()=>setRevision(v=>v+1)}/>:null}</div>
 <section className="money-card"><h2>تاریخچهٔ کیف پول</h2>{data.transactions.length?data.transactions.map(t=><div className="money-row" key={t.id}>{Number(t.amount_rial)>0?<ArrowDownLeft size={18}/>:<ArrowUpRight size={18}/>}<span><b>{entryTitle(t.kind)}</b><small>{new Date(t.created_at).toLocaleString('fa-IR',{timeZone:'Asia/Tehran'})}</small></span><strong dir="ltr">{toman(t.amount_rial)}</strong></div>):<p className="money-empty">اولین تراکنشت اینجا ثبت می‌شود.</p>}</section>
 <section className="money-card">
  <h2>پرداخت‌ها و درخواست‌ها</h2>
  {data.payments.map(p=><Link className="money-row" href={paymentLink(p.id,realm)} key={p.id}><span><b>{p.purpose==='sms'?'خرید اعتبار پیامک':'افزایش اعتبار'}</b><small>{toman(p.amount_rial)}</small></span><Status value={p.state}/></Link>)}
  {data.outgoing.map(o=><div className="money-row" key={o.id}>
   <span>
    <b>{o.kind==='refund'?'بازگشت وجه':'برداشت درآمد'}</b>
    <small>{toman(o.amount_rial)}</small>
    {o.review_required?<small>مبلغ تا دریافت نتیجه از درگاه در رزرو می‌ماند.</small>:null}
    {['settled','partial','failed'].includes(o.state)&&o.settled_rial!==undefined?<small>واریزشده: {toman(o.settled_rial)} · برگشت به کیف پول: {toman(o.returned_rial??'0')}</small>:null}
   </span>
   <Status value={o.expired?'expired':o.review_required?'review_required':o.state}/>
   {o.state==='created'?<Button variant="outline" disabled={cmd.busy||cmd.unknown} onClick={()=>void cmd.run(base+'/wallet/outgoing/'+encodeURIComponent(o.id)+'/cancel',{}).then(v=>{if(v)setRevision(n=>n+1)})}>لغو درخواست در صف</Button>:null}
  </div>)}
  {!data.payments.length&&!data.outgoing.length?<p className="money-empty">درخواستی ثبت نشده است.</p>:null}
 </section></>}
 </div>
}
function entryTitle(kind:string){return ({'sms.purchase':'خرید اعتبار پیامک','wallet.topup':'افزایش اعتبار','booking.payment':'پرداخت نوبت','booking.released':'بازگشت وجه نوبت','service.completed':'درآمد خدمت','payout.reserved':'رزرو مبلغ برداشت','payout.released':'بازگشت برداشت ناموفق','refund.reserved':'رزرو بازگشت وجه','refund.released':'بازگشت درخواست ناموفق'} as Record<string,string>)[kind]??'تراکنش کیف پول'}
function KYCForm({api,data,onSaved}:{api:MoneyAPI;data:MoneyWallet;onSaved:()=>void}){
 const [form,setForm]=useState<FinancialIdentity>({first_name:'',last_name:'',national_code:'',birthday:'',iban:''}),[date,setDate]=useState(''),[edit,setEdit]=useState(false);const cmd=useMoneyCommand(api);
 function birthday(value:string){setDate(value);const parts=new Intl.DateTimeFormat('en-US-u-ca-persian',{timeZone:'Asia/Tehran',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(new Date(value+'T12:00:00+03:30'));const get=(type:string)=>parts.find(p=>p.type===type)?.value??'';setForm(v=>({...v,birthday:get('year')+'/'+get('month')+'/'+get('day')}))}
 return <section className="money-card"><h2><ShieldCheck size={19}/> اطلاعات برداشت</h2><Status value={data.kyc.state}/>{data.kyc.iban_last4?<p dir="ltr">IR •••• {data.kyc.iban_last4}</p>:null}<RequestState error={cmd.error}/><FinanceReauthenticate api={api} error={cmd.error} onReady={()=>cmd.setError(null)}/>{data.kyc.state==='verified'&&!edit?<Button variant="outline" onClick={()=>setEdit(true)}>تغییر اطلاعات و بررسی دوباره</Button>:<form onSubmit={e=>{e.preventDefault();void cmd.run('/v1/provider/kyc',form).then(out=>{if(out){setEdit(false);onSaved()}})}}><fieldset disabled={cmd.busy||cmd.unknown||!data.kyc_enabled}>{(['first_name','last_name','national_code','iban'] as const).map(key=><label className="money-field" key={key}>{{first_name:'نام',last_name:'نام خانوادگی',national_code:'کد ملی',iban:'شمارهٔ شبا'}[key]}<input required autoComplete={key==='first_name'?'given-name':key==='last_name'?'family-name':'off'} inputMode={key==='national_code'?'numeric':'text'} value={form[key]} dir={key==='iban'||key==='national_code'?'ltr':'rtl'} maxLength={key==='iban'?30:key==='national_code'?10:100} onChange={e=>setForm(v=>({...v,[key]:digits(e.target.value)}))}/></label>)}<DatePicker label="تاریخ تولد" value={date} min="1921-03-21" max={new Date().toISOString().slice(0,10)} onChange={birthday}/></fieldset><p className="money-help">شبا باید به نام خودت باشد. تغییر اطلاعات، برداشت را تا تأیید دوباره متوقف می‌کند.</p><Button disabled={cmd.busy||!date||!data.kyc_enabled}>{cmd.unknown?'بررسی همان درخواست':'ثبت و بررسی اطلاعات'}</Button>{!data.kyc_enabled?<p className="money-help">بررسی اطلاعات هویتی هنوز فعال نیست.</p>:null}</form>}</section>
}
