"use client";
import {flushSync} from "react-dom";
import { recoveryError, requireCommandId, unresolvedCommand } from './command-result';
import {displayTotal,needsReview,receiptStep} from './receipt-state';
import dynamic from 'next/dynamic';
const BookingReceipt=dynamic(()=>import('./booking-receipt').then(m=>m.BookingReceipt),{ssr:false,loading:()=> <p role="status">در حال آماده‌کردن رسید…</p>});
const BookingFunds=dynamic(()=>import('@/components/money/booking-funds').then(m=>m.BookingFunds),{ssr:false,loading:()=> <p role="status">در حال آماده‌کردن پرداخت…</p>});
const ProviderReceipt=dynamic(()=>import('./provider-receipt').then(m=>m.ProviderReceipt),{ssr:false,loading:()=> <p role="status">در حال خواندن نوبت کسب‌وکار…</p>});
const CustomBookingRequest=dynamic(()=>import('./custom-request').then(m=>m.CustomBookingRequest),{ssr:false,loading:()=> <p role="status">در حال آماده‌کردن درخواست…</p>});
const RequestReceipt=dynamic(()=>import('./request-receipt').then(m=>m.RequestReceipt),{ssr:false,loading:()=> <p role="status">در حال دریافت درخواست…</p>});
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import { Skeleton } from '@/components/ui/skeleton';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { ArrowRight, Check, CalendarDays, Clock, MapPin, Scissors, ShieldCheck } from 'lucide-react';
const TimeStep = dynamic(() => import('./time-step').then(module => module.TimeStep), { loading: () => <Skeleton label="در حال آماده‌سازی ساعت‌ها…"/> });
import { bookingPrepaymentOverride } from './prepayment';
const ReviewStep = dynamic(() => import('./review-step').then(module => module.ReviewStep), { loading: () => <Skeleton label="در حال دریافت جزئیات نوبت…"/> });
import { Button } from '@/components/ui/button';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { RequestState } from '@/components/ui/request-state';
import { createClient, commandKey, RequestError } from '@/lib/api/client';
import { authClient, csrf } from '@/lib/api/auth';
import { decodeBookingEntry, restoreBookingStep } from '@/lib/booking-receipt-query';
import type { AuthProfile, BookingRequestCommand, Workspace } from '@/lib/api/contract';
import type { Booking, Quote, QuoteInput } from './types';
const QuoteDetails = dynamic(() => import('./quote-details').then(module => module.QuoteDetails), { loading: () => <Skeleton label="در حال دریافت جزئیات نوبت…"/> });
// Customer authentication is needed only after the public service/time review.
const CustomerAuth=dynamic(()=>import('./customer-auth').then(m=>m.CustomerAuth),{ssr:false,loading:()=> <p role="status">در حال بررسی حساب مشتری…</p>});
import { toman, addDays, persianDate } from './format';
import { today } from '@/lib/format';
import { getPublicSite, publicProfileURL, platformURL } from '@/lib/public-site';
import './booking-offers.css';
import './experience.css';
const titles=['چه خدماتی می‌خواهی؟','چه زمانی برایت مناسب است؟','جزئیات نوبت','تأیید شماره برای ثبت نوبت','تأیید نهایی نوبت','نوبتت ثبت شد'];
type PublicWorkspace=Workspace&{username?:string};
export function BookingJourney(){
 const search=useSearchParams();
 const entry=decodeBookingEntry(search,getPublicSite()?.username);
 switch(entry.kind){
  case 'invalid': return <ProviderReceipt query=""/>;
  case 'provider': return <ProviderReceipt query={search.toString()}/>;
  case 'request': return <RequestReceipt key={entry.id} id={entry.id}/>;
  case 'custom': return <CustomBookingRequest key={entry.handle} handle={entry.handle}/>;
  case 'receipt': return <Journey key={'receipt:'+entry.id} handle="" receiptID={entry.id}/>;
  case 'standard': return <Journey key={'business:'+entry.handle} handle={entry.handle} receiptID=""/>;
 }
}
function checkReceipt(b:Booking,id:string){
 if(!b || b.id!==id || !b.quote?.business_id || !Array.isArray(b.quote.services) || !b.status)
  throw new Error('اطلاعات نوبت با درخواست هم‌خوانی ندارد. دوباره بررسی کن.');
}

function Journey({handle,receiptID}:{handle:string;receiptID:string}){
 const search=useSearchParams();
 const [selectedOffer,setSelectedOffer]=useState(search.get('offer')??'');
 const [celebrate,setCelebrate]=useState(false);
 useEffect(()=>{if(!celebrate)return;const timer=setTimeout(()=>setCelebrate(false),600);return()=>clearTimeout(timer)},[celebrate]);
 const [api]=useState(createClient),[customer]=useState(()=>authClient('customer'));
 const heading=useRef<HTMLHeadingElement>(null),lock=useRef(false),intent=useRef<{key:string;body:unknown}|null>(null),confirmKey=useRef(''),customerID=useRef(''),sessionEpoch=useRef(0),receiptRead=useRef<AbortController|null>(null),revalidate=useRef<()=>void>(()=>{});
 const [shop,setShop]=useState<PublicWorkspace|null>(null),[ids,setIDs]=useState<string[]>([]),[date,setDate]=useState(today),[start,setStart]=useState(''),[slots,setSlots]=useState<{start:string;end:string}[]>([]),[quote,setQuote]=useState<Quote|null>(null),[booking,setBooking]=useState<Booking|null>(null),[step,setStep]=useState(0),[busy,setBusy]=useState(false),[loading,setLoading]=useState(true),[error,setError]=useState<Error|null>(null),[now,setNow]=useState(Date.now()),[reload,setReload]=useState(0),[slotsRevision,setSlotsRevision]=useState(0),[receiptAuth,setReceiptAuth]=useState(false),[draftReady,setDraftReady]=useState(false),[prepayment,setPrepayment]=useState(''),[protectedBlocked,setProtectedBlocked]=useState(false);
 const [readyAccount,setReadyAccount]=useState(''),[requestNote,setRequestNote]=useState('');
 const [availabilityKey,setAvailabilityKey]=useState('');
 const [availabilityLoading,setAvailabilityLoading]=useState(false);
 const readyFocus=useRef('');
 const [slotNotice,setSlotNotice]=useState('');
 const stageHistory=useRef(false);
 const uncertain=error instanceof RequestError&&(error.outcomeUnknown||error.code==='command.in_flight');
 useLeaveGuard(busy||uncertain,()=>lock.current||uncertain);
 // Commit the stage marker before the browser can display the new stage.
 // A following native Back must start at the stage the user is looking at.
 useLayoutEffect(()=>{
  if(receiptID||booking||!handle||step>3)return;
  const marker=window.history.state?.vaghtyBookingStep;
  if(marker?.business===handle&&marker.step===step)return;
  const state={...window.history.state,vaghtyBookingStep:{business:handle,step}};
  if(!stageHistory.current){window.history.replaceState(state,'');stageHistory.current=true}
  else window.history.pushState(state,'');
 },[handle,receiptID,booking,step]);
 useLayoutEffect(()=>{
  if(receiptID||booking)return;
  const back=(event:PopStateEvent)=>{
   const marker=event.state?.vaghtyBookingStep;
   const next=restoreBookingStep(marker,handle,Boolean(quoteRef.current),ids.length>0);
   if(next===null)return;
   if(intent.current || lock.current){
    window.history.pushState({...window.history.state,vaghtyBookingStep:{business:handle,step}},'');
    return;
   }
   // Update only public stage metadata; private quotes stay in mounted memory.
   if(next!==marker.step)window.history.replaceState({...window.history.state,vaghtyBookingStep:{business:handle,step:next}},'');
   // Complete the stage transition before the router processes the same traversal.
   flushSync(()=>{setError(null);setStep(next)});
  };
  window.addEventListener('popstate',back,true);return()=>window.removeEventListener('popstate',back,true);
 },[handle,receiptID,booking,step,ids.length]);
 const quoteRef=useRef<Quote|null>(null),privatePricing=useRef(false);quoteRef.current=quote;
 // Personalized review data has the same visibility/account lifetime as a
 // receipt. Anonymous service/time selection still needs no identity request.
 useEffect(()=>{if(step>=3)return;const invalidate=()=>{sessionEpoch.current++;if(quoteRef.current?.customer_binding||privatePricing.current){customer.dispose();intent.current=null;setQuote(null);setPrepayment('');setSelectedOffer('');setStep(1)}};const changed=(e:Event)=>{if((e as CustomEvent<{realm?:string}>).detail?.realm==='customer')invalidate()};const channel='BroadcastChannel' in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=e=>{if(e.data?.realm==='customer')invalidate()};const visibility=()=>{if(document.hidden)invalidate()};window.addEventListener('barbers-session',changed);window.addEventListener('focus',invalidate);document.addEventListener('visibilitychange',visibility);return()=>{channel?.close();window.removeEventListener('barbers-session',changed);window.removeEventListener('focus',invalidate);document.removeEventListener('visibilitychange',visibility)}},[step]);
 function beginReceiptRead(){receiptRead.current?.abort();const controller=new AbortController();receiptRead.current=controller;return controller}
 async function readCustomer<T>(path:string,controller:AbortController,epoch:number):Promise<T>{
  const read=()=>customer.call<T>(path,{signal:controller.signal});
  try{return await read()}catch(error){
   // A finishing command invalidates concurrent GETs. Retry that read once,
   // while account replacement and explicit cancellation still discard it.
   if(epoch===sessionEpoch.current&&!controller.signal.aborted&&error instanceof Error&&error.name==='AbortError'){
    try{return await read()}catch(retryError){
     if(epoch===sessionEpoch.current&&!controller.signal.aborted&&retryError instanceof Error&&retryError.name==='AbortError')throw new Error('اطلاعات حساب یا نوبت تغییر کرد؛ دوباره بررسی کن.');
     throw retryError;
    }
   }
   throw error;
  }
 }
 async function readReceipt(id:string){const epoch=sessionEpoch.current,controller=beginReceiptRead(),b=await readCustomer<Booking>('/v1/customer/bookings/'+encodeURIComponent(id),controller,epoch);if(epoch!==sessionEpoch.current||controller.signal.aborted)return;checkReceipt(b,id);setBooking(b);setQuote(b.quote);setStep(receiptStep(b));return b}
 useEffect(()=>{let live=true;const epoch=sessionEpoch.current;setLoading(true);setError(null);const a=api,c=customer;
 if(receiptID){void readReceipt(receiptID).catch(e=>{if(live&&epoch===sessionEpoch.current&&!(e instanceof Error&&e.name==='AbortError')){if(e instanceof RequestError&&e.status===401){setReceiptAuth(true);setStep(3)}else setError(e)}}).finally(()=>{if(live&&epoch===sessionEpoch.current)setLoading(false)});}
 else if(handle){void a.request<PublicWorkspace>('/v1/public/businesses/'+encodeURIComponent(handle)).then(w=>{if(!live)return;setShop(w);let saved:{ids?:unknown;date?:unknown;start?:unknown}={};
 try{const draft=JSON.parse(sessionStorage.getItem('booking-draft-v1:'+w.id)??'{}');if(draft&&typeof draft==='object')saved=draft}catch{}
 const linkedServices=search.get('services');
 const selected=linkedServices!==null?linkedServices.split(','):Array.isArray(saved.ids)?saved.ids:[];
 const available=new Set(w.document.services.filter(s=>!s.archived).map(s=>s.id));
 setIDs([...new Set(selected.filter((id):id is string=>typeof id==='string'&&available.has(id)))]);
 const requestedDate=search.get('date')??saved.date;
 const requestedStart=search.get('start')??(!search.has('date')&&linkedServices===null?saved.start:'');
 const firstDay=today();
 if(typeof requestedDate==='string'&&/^\d{4}-\d{2}-\d{2}$/.test(requestedDate)&&requestedDate>=firstDay&&requestedDate<=addDays(firstDay,60)&&Number.isFinite(Date.parse(requestedDate))&&addDays(requestedDate,0)===requestedDate){
  setDate(requestedDate);if(typeof requestedStart==='string'&&/^([01]\d|2[0-3]):[0-5]\d$/.test(requestedStart))setStart(requestedStart)
 }
 setDraftReady(true)}).catch(e=>{if(live)setError(e)}).finally(()=>{if(live)setLoading(false)});}else{setError(new Error('برای رزرو، ابتدا صفحهٔ کسب‌وکار را باز کن.'));setLoading(false)}
 return()=>{live=false;receiptRead.current?.abort();a.dispose();c.dispose()};
 },[handle,receiptID,reload]); // eslint-disable-line react-hooks/exhaustive-deps
 useEffect(()=>{if(!shop||!draftReady)return;try{sessionStorage.setItem('booking-draft-v1:'+shop.id,JSON.stringify({ids,date,start}))}catch{}},[shop,ids,date,start,draftReady]);
 useEffect(()=>{heading.current?.focus();window.scrollTo({top:0,behavior:'instant'})},[step]);
 useEffect(()=>{
  if(step!==4||booking?.payment_mode==='wallet'||!booking?.hold_expires_at)return;
  const expiresAt=Date.parse(booking.hold_expires_at);
  let timer:ReturnType<typeof setTimeout>;
  const tick=()=>{clearTimeout(timer);if(document.hidden)return;const time=Date.now();setNow(time);if(time<expiresAt)timer=setTimeout(tick,Math.min(1000,expiresAt-time))};
  tick();document.addEventListener('visibilitychange',tick);
  return()=>{clearTimeout(timer);document.removeEventListener('visibilitychange',tick)};
 },[step,booking?.payment_mode,booking?.hold_expires_at]);
 const observesSession=Boolean(receiptID)||step>=3;
 useEffect(()=>{if(!observesSession)return;let active=true;const id=receiptID||booking?.id;
 // The route keeps the receipt identity while its private display is cleared.
 // This also covers a session change before the first receipt read completes.
 const refresh=()=>{setProtectedBlocked(true);const epoch=++sessionEpoch.current,controller=beginReceiptRead();if(id){setBooking(null);setQuote(null)}if(document.visibilityState==='hidden')return;setLoading(true);void readCustomer<AuthProfile>('/v1/customer/profile',controller,epoch).then(async p=>{if(!active||epoch!==sessionEpoch.current||controller.signal.aborted)return;if(customerID.current&&customerID.current!==p.id){intent.current=null;setRequestNote('');confirmKey.current='';setReadyAccount('');if(!id&&quoteRef.current?.customer_binding){setQuote(null);setPrepayment('');setSelectedOffer('');setStep(1)}}customer.bind(p);customerID.current=p.id;if(id){const b=await readCustomer<Booking>('/v1/customer/bookings/'+encodeURIComponent(id),controller,epoch);if(!active||epoch!==sessionEpoch.current||controller.signal.aborted)return;checkReceipt(b,id);setBooking(b);setQuote(b.quote);setStep(receiptStep(b))}setProtectedBlocked(false);setError(!id&&intent.current?unresolvedCommand():null)}).catch(e=>{if(!active||epoch!==sessionEpoch.current||controller.signal.aborted)return;if(e instanceof RequestError&&(e.status===401||e.status===403)){intent.current=null;setRequestNote('');confirmKey.current='';customerID.current='';setReadyAccount('');setBooking(null);if(id)setQuote(null);setReceiptAuth(Boolean(id));setProtectedBlocked(false);if(!id&&quoteRef.current?.customer_binding){setQuote(null);setPrepayment('');setSelectedOffer('');setStep(1)}else setStep(3)}else setError(e)}).finally(()=>{if(active&&epoch===sessionEpoch.current&&!controller.signal.aborted)setLoading(false)})};revalidate.current=refresh;
 const changed=(event:Event)=>{if((event as CustomEvent<{realm?:string}>).detail?.realm==='customer')refresh()};
 const channel='BroadcastChannel' in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=e=>{if(e.data?.realm==='customer')refresh()};document.addEventListener('visibilitychange',refresh);window.addEventListener('barbers-session',changed);return()=>{active=false;receiptRead.current?.abort();channel?.close();document.removeEventListener('visibilitychange',refresh);window.removeEventListener('barbers-session',changed)}},[receiptID,observesSession]); // eslint-disable-line react-hooks/exhaustive-deps
 const idsKey=ids.join(',');
 const requestedAvailability = JSON.stringify([handle,date,idsKey,slotsRevision]);
 const availabilityBusy = step===1 && (availabilityLoading || busy || (availabilityKey!==requestedAvailability && !error));
 const liveSlots = !availabilityLoading && availabilityKey===requestedAvailability ? slots : [];
 useEffect(()=>{
  if(step!==1||!handle||!idsKey)return;
  const controller=new AbortController();
  // A read may be cancelled by Back without occupying the booking command lock.
  setAvailabilityLoading(true);setError(null);
  void api.request<{slots:{start:string;end:string}[]}>('/v1/public/businesses/'+encodeURIComponent(handle)+'/availability?date='+date+'&services='+encodeURIComponent(idsKey),{signal:controller.signal})
   .then(v=>{
    if(controller.signal.aborted)return;
    setSlots(v.slots);setAvailabilityKey(requestedAvailability);
   })
   .catch(e=>{if(!controller.signal.aborted&&e instanceof Error&&e.name!=='AbortError')setError(e)})
   .finally(()=>{if(!controller.signal.aborted)setAvailabilityLoading(false)});
  return()=>controller.abort();
 },[api,step,handle,date,idsKey,requestedAvailability]);
 async function run(action:()=>Promise<void>){if(lock.current)return;lock.current=true;setBusy(true);setError(null);try{await action()}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{lock.current=false;setBusy(false)}}
 const services=shop?.document.services.filter(s=>!s.archived)??[],chosen=services.filter(s=>ids.includes(s.id)),duration=chosen.reduce((n,s)=>n+s.duration_minutes,0),subtotal=chosen.some(s=>!s.price_rial)?'':chosen.reduce((n,s)=>n+BigInt(s.price_rial),0n).toString();
 // Forward can revisit review only while all inputs still match its quote.
 function invalidateSelection(){
  setQuote(null);
  setPrepayment('');
  setReadyAccount('');
  setSlotNotice('');
 }
 function edit(next:number){if(busy||uncertain)return;setReadyAccount('');setError(null);setQuote(null);setPrepayment('');intent.current=null;setStep(next)}
 const approvalChoice = chosen.some(service => service.approval_required);
 // The server computes the signed default when no override is supplied.
 // An explicit override is a different contract (whole Toman only).
 const prepaymentOverride=quote&&!approvalChoice&&(step===2||step===3)?bookingPrepaymentOverride(prepayment,quote):undefined;
 const input:QuoteInput={service_ids:ids,date,start,...(!approvalChoice&&selectedOffer?{offer_id:selectedOffer}:{}),...(prepaymentOverride!==undefined?{prepayment_rial:prepaymentOverride}:{})};
 async function priced(body:QuoteInput){const epoch=sessionEpoch.current;if(csrf('customer')){privatePricing.current=true;try{const q=await customer.call<Quote>('/v1/customer/businesses/'+encodeURIComponent(handle)+'/quote',{method:'POST',body});if(epoch!==sessionEpoch.current)throw new DOMException('Account changed','AbortError');return q}catch(e){if(!(e instanceof RequestError)||e.status!==401)throw e}finally{privatePricing.current=false}}const {offer_id,...publicBody}=body;void offer_id;const q=await api.request<Quote>('/v1/public/businesses/'+encodeURIComponent(handle)+'/quote',{method:'POST',body:publicBody});if(epoch!==sessionEpoch.current)throw new DOMException('Account changed','AbortError');return q}
 function review(picked?:string){const chosenStart=picked||start;if(!chosenStart)return;if(picked)setStart(picked);void run(async()=>{try{const q=await priced({...input,start:chosenStart});setQuote(q);setPrepayment(q.prepayment_rial);intent.current=null;setStep(2)}catch(e){if(e instanceof RequestError&&e.status===409){setStart('');setQuote(null);setStep(1);setSlotsRevision(value=>value+1);setSlotNotice('این زمان دیگر آزاد نیست؛ ساعت دیگری انتخاب کن.');return}throw e}})}
 function hold(){void run(async()=>{
  if(!quote||!readyAccount||customerID.current!==readyAccount||protectedBlocked)return;
  const epoch=sessionEpoch.current;
  const approval=quote.approval_required;
  if(!intent.current){
   const body={...input};
   if(quote.policy_version==='schedule-v1'||!quote.customer_binding||approval)delete body.prepayment_rial;
   if(approval)delete body.offer_id;
   const q=await customer.call<Quote>('/v1/customer/businesses/'+encodeURIComponent(handle)+'/quote',{method:'POST',body});
   if(epoch!==sessionEpoch.current)return;
   setQuote(q);setPrepayment(q.prepayment_rial);
   if(needsReview(quote,q)){
    setReadyAccount('');
    setStep(2);
    setError(new Error('جزئیات نوبت تغییر کرده است. زمان و خدمات را دوباره بررسی کن.'));
    return;
   }
   intent.current={key:commandKey(),body:{username:handle,quote:body,quote_token:q.token,...(approval&&requestNote.trim()?{note:requestNote.trim()}:{})}};
  }
  try {
  if(approval){
   const result=await customer.call<BookingRequestCommand>('/v1/customer/booking-requests',{method:'POST',body:intent.current.body,key:intent.current.key});
   if(epoch!==sessionEpoch.current)return;
   requireCommandId(result?.id);
   try{sessionStorage.removeItem('booking-draft-v1:'+quote.business_id)}catch{}
   window.location.assign('/booking/?request='+encodeURIComponent(result.id));
   return;
  }
  const b=await customer.call<Booking>('/v1/customer/bookings',{method:'POST',body:intent.current.body,key:intent.current.key});
  if(epoch!==sessionEpoch.current)return;
  requireCommandId(b?.id);
  if(!b.quote || b.quote.business_id!==quote.business_id || !Array.isArray(b.quote.services) || !b.status)throw unresolvedCommand();
  intent.current=null;setBooking(b);setQuote(b.quote);window.history.replaceState({...window.history.state,vaghtyBookingStep:undefined},'','/booking/?id='+encodeURIComponent(b.id));setNow(Date.now());
 if(b.status==='confirmed'){
 setCelebrate(true);setStep(5);
 try{sessionStorage.removeItem('booking-draft-v1:'+b.quote.business_id)}catch{}
 }else setStep(receiptStep(b))
  } catch (cause) {
   if(epoch===sessionEpoch.current){
    const failure=recoveryError(cause,uncertain);
    if(!(failure instanceof RequestError && (failure.outcomeUnknown||failure.code==='command.in_flight')))intent.current=null;
    throw failure;
   }
  }
 })}
 function confirm(){void run(async()=>{if(!booking)return;const epoch=sessionEpoch.current;if(!confirmKey.current)confirmKey.current=commandKey();const b=await customer.call<Booking>('/v1/customer/bookings/'+encodeURIComponent(booking.id)+'/confirm',{method:'POST',body:{outcome:'success'},key:confirmKey.current});if(epoch!==sessionEpoch.current)return;checkReceipt(b,booking.id);setBooking(b);setQuote(b.quote);if(b.status==='confirmed'){setCelebrate(true);setStep(5);try{sessionStorage.removeItem('booking-draft-v1:'+b.quote.business_id)}catch{}}else setError(new Error('نوبت تأیید نشد. وضعیت را دوباره بررسی کن.'))})}
 const expired=booking?.hold_expires_at?now>=Date.parse(booking.hold_expires_at):false,seconds=booking?.hold_expires_at?Math.max(0,Math.ceil((Date.parse(booking.hold_expires_at)-now)/1000)):0;
 const readyToHold = step===3&&!receiptAuth&&Boolean(readyAccount)&&readyAccount===customerID.current;
 useEffect(()=>{
  if(!readyToHold){readyFocus.current='';return}
  if(!protectedBlocked&&!loading&&readyFocus.current!==readyAccount){
   readyFocus.current=readyAccount;heading.current?.focus();
  }
 },[loading,protectedBlocked,readyAccount,readyToHold]);
 const shopUnavailable = step===0&&!shop&&!receiptID&&!loading&&(!handle||error instanceof RequestError&&error.status===404);

 const username=quote?.username??shop?.username??handle,publicURL=username?publicProfileURL(username, shop?.public_url, shop?.public_subdomain):receiptID?platformURL('/wallet/'):'/';
 const viewEpoch=sessionEpoch.current;
 const complete=booking&&['confirmed','in_progress','completed'].includes(booking.status);
 const receiptTitle=booking?.status==='completed'?'نوبت انجام شد':booking?.status==='in_progress'?'نوبت در حال انجام است':booking?.status==='cancelled'?'نوبت لغو شده است':complete?titles[5]:'وضعیت نوبت';

 const businessName = shop?.document.name ?? quote?.business_name;
 const selectedDay = quote?.date ?? (step > 0 ? date : '');
 const summaryServices = quote?.services ?? chosen;
 const summaryPlace = shop?.document.neighborhood || quote?.address;
 return <div className="client-surface booking-surface customer-checkout">
  <header className="booking-header">
   <div className="client-topbar">
    <button className="client-icon" aria-label="بازگشت" disabled={busy || uncertain} onClick={() => {
      if (step > 0 && step < 4 && !receiptID) { setError(null); setStep(step - 1); }
      else window.location.assign(publicURL);
    }}><ArrowRight size={21} aria-hidden="true"/></button>
    <span className="booking-header-title">{businessName ?? 'رزرو نوبت'}</span>
    <ThemeToggle/>
   </div>
  </header>
  <main id="main" className="booking-main">
   <div className="booking-layout">
    <section className="booking-content" aria-labelledby="booking-title">
     <div className="booking-intro">
      {step < 5 && (!receiptID || booking) ? <ol className="booking-progress" aria-label="مراحل رزرو">
        {['خدمات', 'زمان', 'مرور و تأیید'].map((label, index) => {
          const active = Math.min(step, 2);
          return <li key={label} aria-current={active === index ? 'step' : undefined} className={index < active ? 'done' : ''}>
            <span aria-hidden="true">{index < active ? <Check size={13}/> : (index + 1).toLocaleString('fa-IR')}</span>{label}
          </li>;
        })}
      </ol> : null}
      <h1 ref={heading} id="booking-title" tabIndex={-1}>{receiptID && !booking ? 'وضعیت نوبت' : step === 5 ? receiptTitle : readyToHold ? (quote?.approval_required ? 'درخواست نوبت را بفرست' : 'زمان را نگه دار') : titles[step]}</h1>
     </div>
 {shopUnavailable?<div className="client-empty"><CalendarDays size={25} aria-hidden="true"/><p role="status">{handle?'رزرو آنلاین این صفحه در دسترس نیست.':'برای رزرو، اول یک کسب‌وکار انتخاب کن.'}</p><Button asChild><a href={platformURL('/discover/')}>جست‌وجوی کسب‌وکارها</a></Button></div>:<RequestState error={error}/>}
 {error&&!shopUnavailable?<div className="booking-recovery">{protectedBlocked?<Button variant="outline" disabled={busy||loading} onClick={()=>revalidate.current()}>بررسی دوبارهٔ حساب</Button>:booking?<Button variant="outline" disabled={busy} onClick={()=>void run(async()=>{await readReceipt(booking.id)})}>بررسی وضعیت نوبت</Button>:<Button variant="outline" disabled={busy} onClick={()=>{setError(null);if(step===3&&intent.current&&uncertain){hold();return}if(step===1&&shop)setSlotsRevision(v=>v+1);else if(loading||!shop)setReload(v=>v+1);else if(step>=2)edit(1)}}>بررسی دوباره</Button>}</div>:null}{loading?<Skeleton label="در حال خواندن اطلاعات…" variant="form"/>:null}
 {step === 0 && shop ? <>
   <p className="booking-lead">یک یا چند خدمت انتخاب کن. مجموع زمان پایین صفحه به‌روز می‌شود.</p>
   <div className="booking-services">
    {services.map(service => <label className={'booking-service ' + (ids.includes(service.id) ? 'selected' : '')} key={service.id}>
      <input type="checkbox" checked={ids.includes(service.id)} onChange={() => {
        setIDs(old => old.includes(service.id) ? old.filter(id => id !== service.id) : [...old, service.id]);
        invalidateSelection();
        setStart('');
      }}/>
      <span className="booking-checkbox" aria-hidden="true"><Check size={15}/></span>
      <span className="booking-service-copy">
       <strong>{service.name}</strong>
       <small><Clock size={14} aria-hidden="true"/>{service.duration_minutes.toLocaleString('fa-IR')} دقیقه
        {service.approval_required ? ' · نیازمند تأیید' : ''}
       </small>
      </span>
      <b>{toman(service.price_rial)}</b>
    </label>)}
   </div>
   {services.length ? <div className="booking-footer">
     <div aria-live="polite" aria-atomic="true">
      <strong>{toman(subtotal)}</strong>
      <small>{ids.length ? `${duration.toLocaleString('fa-IR')} دقیقه · ${ids.length.toLocaleString('fa-IR')} خدمت` : 'هنوز خدمتی انتخاب نشده'}</small>
     </div>
     <Button disabled={!ids.length} onClick={() => setStep(1)}>انتخاب زمان</Button>
    </div> : <p className="client-empty"><Scissors size={25} aria-hidden="true"/>فعلاً خدمتی برای رزرو در دسترس نیست.</p>}
  </> : null}
 {step===1 ? <>
  {slotNotice?<p className="booking-slot-notice" role="status">{slotNotice}</p>:null}
  <TimeStep {...{duration, date, start, error, review}} setDate={value=>{setDate(value);invalidateSelection()}} setStart={value=>{if(value!==start)invalidateSelection();setStart(value)}} busy={availabilityBusy} slots={liveSlots}/>
 </> : null}
 {step===2 && quote ? <ReviewStep quote={quote} busy={busy} selectedOffer={selectedOffer} prepayment={prepayment}
   onOffer={offerID => {setSelectedOffer(offerID);void run(async()=>{const body:QuoteInput={service_ids:ids,date,start,...(offerID?{offer_id:offerID}:{})};const q=await priced(body);setQuote(q);setPrepayment(q.prepayment_rial);intent.current=null})}}
   onPrepayment={setPrepayment} onEdit={edit} onReprice={()=>review()} onContinue={()=>setStep(3)}/> : null}
 {!protectedBlocked&&step===3?<div className="booking-account-stage">
  {quote?<details className="booking-reviewed"><summary>خلاصهٔ نوبت · {persianDate(quote.date)} · <bdi>{quote.start}</bdi></summary><QuoteDetails quote={quote} tentative={quote.approval_required}/></details>:null}
  {readyToHold&&quote?<div className="booking-ready">
   <p role="status"><ShieldCheck size={18} aria-hidden="true"/>{quote.approval_required ? 'زمان رزرو نشده. پس از پاسخ، پیشنهاد را تأیید کن.' : 'شماره تأیید شد. انتخابت محفوظ است.'}</p>
   {quote.approval_required && <label>یادداشت برای کسب‌وکار (اختیاری)<textarea rows={2} maxLength={300} disabled={busy||uncertain} value={requestNote} onChange={event=>setRequestNote(event.target.value.replace(/[\r\n]/g,' '))}/></label>}
   <div className="booking-footer">
    <div><strong>{persianDate(quote.date)} · <bdi>{quote.start}</bdi></strong><small>این زمان تا تأیید نهایی رزرو نمی‌شود</small></div>
    <Button disabled={busy||loading||uncertain} onClick={hold}>{busy?'در حال بررسی…':quote.approval_required?'ارسال درخواست نوبت':quote.policy_version==='schedule-v1'?'تأیید نهایی نوبت':'نگه‌داشتن زمان'}</Button>
   </div>
  </div>:<CustomerAuth autoContinueKnownName={Boolean(quote&&!receiptAuth&&!receiptID)} onReady={p=>{
    if(customerID.current&&customerID.current!==p.id){sessionEpoch.current++;intent.current=null;setRequestNote('');confirmKey.current=''}
    customer.bind(p);customerID.current=p.id;
    if(receiptAuth){setReceiptAuth(false);void run(async()=>{await readReceipt(receiptID||new URLSearchParams(window.location.search).get('id')||'')})}
    else setReadyAccount(p.id);
  }}/>}
 </div>:null}
 {!protectedBlocked&&!loading&&step===4&&booking&&quote&&booking.payment_mode!=='wallet'?<><QuoteDetails quote={quote}/><div className="booking-mock"><ShieldCheck/><div><strong>{Number(quote.due_now_rial)>0?'پرداخت آزمایشی':'تأیید رزرو'}</strong><p>مبلغی از حسابت کم نمی‌شود. نوبت پس از تأیید در تقویم کسب‌وکار ثبت می‌شود.</p></div></div>{booking.hold_expires_at?<p className="booking-hold" data-expired={expired} role={expired?'status':'timer'} aria-live={expired?'polite':'off'}>{expired?'مهلت نگه‌داشتن این زمان تمام شد.':`زمان برایت نگه داشته شده: ${Math.floor(seconds/60).toLocaleString('fa-IR')}:${String(seconds%60).padStart(2,'0')}`}</p>:null}{expired?<Button asChild><a href={'/booking/?business='+encodeURIComponent(quote.username)+'&services='+encodeURIComponent(quote.services.map(s=>s.id).join(','))}>انتخاب زمان تازه</a></Button>:<Button className="client-book" disabled={busy} onClick={confirm}>{busy?'در حال بررسی نتیجهٔ ثبت نوبت…':Number(quote.due_now_rial)>0?'پرداخت آزمایشی و ثبت نوبت':'ثبت نهایی نوبت'}</Button>}</>:null}
 {!protectedBlocked&&!loading&&step===4&&booking&&booking.payment_mode==='wallet'?<BookingFunds api={customer} booking={booking} onUpdate={()=>{if(viewEpoch===sessionEpoch.current)void run(async()=>{const result=await readReceipt(booking.id);if(booking.status==='held'&&result?.status==='confirmed')setCelebrate(true)})}}/>:null}
 {!protectedBlocked&&!loading&&step===4&&booking?.booking_request_id?<a href={'/booking/?request='+encodeURIComponent(booking.booking_request_id)}>برگشت به درخواست نوبت</a>:null}
 {!protectedBlocked&&!loading&&step===5&&booking&&quote?<BookingReceipt {...{booking,quote,publicURL,celebrate,busy}} complete={Boolean(complete)} customer={customer} onRefresh={()=>{if(viewEpoch===sessionEpoch.current)void run(async()=>{await readReceipt(booking.id)})}}/>:null}
    </section>
    {!protectedBlocked && !loading && step < 5 && businessName ? <aside className="booking-summary" aria-labelledby="booking-summary-title">
     <div className="booking-summary-heading">
      <span className="booking-summary-symbol"><CalendarDays size={21} aria-hidden="true"/></span>
      <div><h2 id="booking-summary-title">خلاصهٔ رزرو</h2><p>{businessName}</p></div>
     </div>
     {summaryPlace ? <p><MapPin size={16} aria-hidden="true"/>{summaryPlace}</p> : null}
     {summaryServices.length ? <ul>{summaryServices.map(service => <li key={service.id}>
       <span>{service.name}</span><small>{service.duration_minutes.toLocaleString('fa-IR')} دقیقه</small>
      </li>)}</ul> : <p className="booking-summary-empty">خدمات انتخابی اینجا نمایش داده می‌شود.</p>}
     {selectedDay ? <p><CalendarDays size={15} aria-hidden="true"/>{persianDate(selectedDay)}{(quote?.start || start) ? <bdi>{quote?.start ?? start}</bdi> : null}</p> : null}
     {summaryServices.length ? <>
       <p><Clock size={15} aria-hidden="true"/>{(quote?.duration_minutes ?? duration).toLocaleString('fa-IR')} دقیقه</p>
       <div className="booking-summary-total"><small>جمع قیمت خدمات</small><strong>{toman(quote ? displayTotal(quote) : subtotal)}</strong></div>
      </> : null}
    </aside> : null}
   </div>
  </main>
 </div>;
}
