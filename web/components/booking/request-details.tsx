"use client";
import { useCallback, useEffect, useState } from 'react';
import { RequestState } from '@/components/ui/request-state';
import { Button } from '@/components/ui/button';
import type { BookingRequest, BookingRequestPage } from '@/lib/api/contract';
import type { SessionAPI } from '@/components/auth/session-provider';
import { persianDate, toman } from './format';
import './request-experience.css';

export const requestStatus: Record<BookingRequest['state'], string> = {
 requested:'در انتظار پاسخ کسب‌وکار', offered:'پیشنهاد آمادهٔ بررسی', accepted:'پیشنهاد پذیرفته شد',
 payment_pending:'در انتظار پرداخت', payment_failed_retryable:'پرداخت کامل نشد',
 confirmed:'نوبت قطعی شد', declined:'درخواست رد شد', cancelled:'درخواست لغو شد', expired:'مهلت درخواست تمام شد',
};
const dateTime = new Intl.DateTimeFormat('fa-IR', { dateStyle:'medium',timeStyle:'short',timeZone:'Asia/Tehran' });
const actor = {customer:'مشتری',provider:'کسب‌وکار',platform:'وقتی'};
const customLabel='سرویس اختصاصی';
function PrivatePhoto({ source, label, mime, size }: { source:string; label:string; mime:string; size:number }) {
 const [url,setURL]=useState('');
 const [failed,setFailed]=useState(false);
 const [revision,setRevision]=useState(0);
 useEffect(()=>{
  const controller=new AbortController();
  let objectURL='';
  setURL('');
  setFailed(false);
  void fetch(source,{
   credentials:'same-origin',mode:'same-origin',cache:'no-store',redirect:'error',
   referrerPolicy:'no-referrer',signal:controller.signal,
  }).then(async response=>{
   if(response.status!==200)throw new Error();
   const blob=await response.blob();
   if(controller.signal.aborted)return;
   if(!blob.size||blob.size!==size||blob.type!==mime)throw new Error();
   objectURL=URL.createObjectURL(blob);
   setURL(objectURL);
  }).catch(()=>{if(!controller.signal.aborted)setFailed(true)});
  return ()=>{
   controller.abort();
   if(objectURL)URL.revokeObjectURL(objectURL);
  };
 },[source,revision,mime,size]);
 if(failed)return <div role="status">نمایش تصویر ممکن نشد.
  <Button type="button" variant="outline" onClick={()=>setRevision(n=>n+1)}>تلاش دوباره برای {label}</Button>
 </div>;
 if(!url)return <span role="status">در حال دریافت تصویر…</span>;
 return <a href={url} target="_blank" rel="noreferrer"><img src={url} alt={label} onError={()=>setFailed(true)}/></a>;
}

export function RequestTerms({ request, realm }: { request:BookingRequest;realm:'customer'|'provider' }) {
 const q=request.proposal??request.quote;
 const custom=request.kind==='custom';
 const hasTerms=!custom||Boolean(request.proposal);
 return <div className="handshake-terms">
  <dl>
   <div><dt>نشانی</dt><dd>{q.address}</dd></div>
   <div><dt>خدمات</dt><dd>{custom?customLabel:q.services.map(s=>s.name).join('، ')}</dd></div>
   {hasTerms&&<>
    <div><dt>{request.state==='confirmed'?'زمان نوبت':request.proposal?'زمان پیشنهادی':'زمان درخواستی'}</dt><dd>{q.date?<>{persianDate(q.date)}، <bdi>{q.start}</bdi></>:request.booking_id?'در رسید نوبت':'انتخاب از تقویم کسب‌وکار'} · {q.duration_minutes.toLocaleString('fa-IR')} دقیقه</dd></div>
    <div><dt>قیمت</dt><dd>{q.total_rial?toman(q.total_rial):'قیمت با هماهنگی'}</dd></div>
   </>}
   {['requested','offered'].includes(request.state)&&<div><dt>مهلت پاسخ (تهران)</dt><dd>{Number.isFinite(Date.parse(request.expires_at)) ? <time dateTime={request.expires_at}>{dateTime.format(new Date(request.expires_at))}</time> : 'نامشخص'}</dd></div>}
  </dl>
  {request.note && <p className="handshake-note"><strong>{custom?'توضیحات مشتری: ':'یادداشت مشتری: '}</strong><bdi>{request.note}</bdi></p>}
  {Boolean(request.attachments?.length)&&<ul className="custom-media" aria-label="پیوست‌های خصوصی">
   {request.attachments?.map((attachment,i)=>{
    if(!/^[a-zA-Z0-9_-]+$/.test(attachment?.id??'')||!['image/png','image/jpeg','video/mp4','audio/mp4'].includes(attachment.mime)||!Number.isSafeInteger(attachment.size_bytes)||attachment.size_bytes<1){
     return <li key={i}>این پیوست قابل نمایش نیست.</li>;
    }
    const source='/v1/'+realm+'/booking-requests/'+encodeURIComponent(request.id)+'/attachments/'+encodeURIComponent(attachment.id);
    const number=(i+1).toLocaleString('fa-IR');
    const label=(attachment.mime.startsWith('image/')?'عکس':attachment.mime.startsWith('video/')?'ویدیو':'ویس')+' '+number;
    return <li key={attachment.id}><span>{label}</span>{
     attachment.mime.startsWith('image/')?<PrivatePhoto key={source+attachment.mime+attachment.size_bytes} source={source} label={label} mime={attachment.mime} size={attachment.size_bytes}/>
     :attachment.mime.startsWith('video/')?<video src={source} aria-label={label} controls playsInline preload="none"/>
     :<audio src={source} aria-label={label} controls preload="none"/>
    }</li>
   })}
  </ul>}
 </div>;
}

export function RequestTimeline({ request }: { request:BookingRequest }) {
 if (!request.timeline.length) return null;
 return <details className="handshake-timeline"><summary>تاریخچهٔ درخواست</summary><ol>
  {request.timeline.map(e=><li key={e.version}><span>{requestStatus[e.state]} · {actor[e.actor]}{e.revision>0? ' · پیشنهاد '+e.revision.toLocaleString('fa-IR'):''}</span><time dateTime={e.created_at}>{dateTime.format(new Date(e.created_at))}</time></li>)}
 </ol></details>;
}

export function useRequestRead(api:SessionAPI, path:string) {
 const [data,setData]=useState<BookingRequest|null>(null),[error,setError]=useState<Error|null>(null),[pending,setPending]=useState(true),[rev,setRev]=useState(0);
 useEffect(()=>{
  const controller=new AbortController();
  setPending(true);setError(null);
  void api.call<BookingRequest>(path,{signal:controller.signal,fresh:true})
   .then(value=>{
    if(controller.signal.aborted)return;
    if(!value?.id||!path.endsWith('/'+encodeURIComponent(value.id)))throw new Error('اطلاعات این درخواست در دسترس نیست.');
    setData(value);
   })
   .catch(e=>{if(!controller.signal.aborted&&e instanceof Error)setError(e)})
   .finally(()=>{if(!controller.signal.aborted)setPending(false)});
  return()=>controller.abort();
 },[api,path,rev]);
 const refresh=useCallback(()=>setRev(v=>v+1),[]);
 return {data:!error&&data&&path.endsWith('/'+encodeURIComponent(data.id))?data:null,error,pending,refresh};
}

export function offerNeedsRefresh(request: BookingRequest, now: number) {
 return request.state === 'offered' && !(Date.parse(request.expires_at) > now);
}

// Re-evaluate the closest deadline on foregrounding, even if background timers were paused.
export function useOfferClock(items: BookingRequest[]) {
 const [, tick] = useState(0);
 const now = Date.now();
 const next = items.reduce((min, item) => {
  const end = Date.parse(item.expires_at);
  return item.state === 'offered' && end > now ? Math.min(min, end) : min;
 }, Infinity);
 useEffect(() => {
  if (!Number.isFinite(next)) return;
  const update = () => tick(n => n + 1);
  const timer = window.setTimeout(update, Math.max(0, Math.min(next - Date.now(), 2147483647)));
  document.addEventListener('visibilitychange', update);
  window.addEventListener('pageshow', update);
  return () => {
   clearTimeout(timer);
   document.removeEventListener('visibilitychange', update);
   window.removeEventListener('pageshow', update);
  };
 }, [next, now]);
 return now;
}

export function RequestList({ api, realm }: { api:Pick<SessionAPI,'call'>;realm:'customer'|'provider' }) {
 const [cursors,setCursors]=useState(['']);
 const cursor=cursors[cursors.length-1];
 const [page,setPage]=useState<BookingRequestPage|null>(null),[error,setError]=useState<Error|null>(null),[rev,setRev]=useState(0),[pending,setPending]=useState(true);
 useEffect(()=>{
  const controller=new AbortController();
  setPending(true);setError(null);setPage(null);
  void api.call<BookingRequestPage>('/v1/'+realm+'/booking-requests?cursor='+encodeURIComponent(cursor),{signal:controller.signal,fresh:true})
   .then(value=>{if(!controller.signal.aborted)setPage(value)})
   .catch(e=>{if(!controller.signal.aborted&&e instanceof Error)setError(e)})
   .finally(()=>{if(!controller.signal.aborted)setPending(false)});
  return()=>controller.abort();
 },[api,realm,cursor,rev]);
 const now=useOfferClock(realm==='customer' ? page?.items ?? [] : []);
 const actionable=(r:BookingRequest)=>r.state==='offered'&&!offerNeedsRefresh(r,now);
 return <>
  <RequestState error={error} pending={pending} retry={()=>setRev(v=>v+1)}/>
  {!pending&&!error&&page&&(page.items.length?<ul className="handshake-list">
   {(realm === 'customer' ? [...page.items].sort((a,b) => Number(actionable(b)) - Number(actionable(a))) : page.items).map(r=><li key={r.id}><a href={(realm==='provider'?'/provider/calendar/':'/booking/')+'?request='+encodeURIComponent(r.id)}>
    <strong>{realm==='provider'?r.customer_name:r.quote.business_name}</strong>
    <span>{realm==='customer' && offerNeedsRefresh(r,now) ? 'نیاز به بررسی مهلت پیشنهاد' : requestStatus[r.state]}</span>
    <small>{r.kind==='custom'?'سرویس اختصاصی · ':''}{(r.proposal??r.quote).date?<>{persianDate((r.proposal??r.quote).date)}، <bdi>{(r.proposal??r.quote).start}</bdi></>:r.proposal?'انتخاب زمان از تقویم':'درخواست بدون زمان'}</small>
   </a></li>)}
  </ul>:<p>درخواستی در این صفحه نیست.</p>)}
  <div className="handshake-actions">
   {cursors.length>2 && <Button variant="outline" type="button" disabled={pending} onClick={()=>setCursors(stack=>stack.slice(0,-1))}>صفحهٔ قبلی</Button>}
   {cursor && <Button variant="outline" type="button" disabled={pending} onClick={()=>setCursors([''])}>درخواست‌های تازه</Button>}
   {page?.next_cursor && !cursors.includes(page.next_cursor) && <Button variant="outline" type="button" disabled={pending} onClick={()=>setCursors(stack=>[...stack,page.next_cursor])}>درخواست‌های قدیمی‌تر</Button>}
   <Button variant="outline" type="button" disabled={pending} onClick={()=>setRev(v=>v+1)}>به‌روزرسانی</Button>
  </div>
 </>;
}
