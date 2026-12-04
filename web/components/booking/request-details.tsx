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
export function RequestTerms({ request, realm }: { request:BookingRequest;realm:'customer'|'provider' }) {
 const q=request.proposal??request.quote;
 const custom=request.kind==='custom';
 const hasTerms=!custom||Boolean(request.proposal);
 return <div className="handshake-terms">
  <dl>
   <div><dt>نشانی</dt><dd>{q.address}</dd></div>
   <div><dt>خدمات</dt><dd>{custom?customLabel:q.services.map(s=>s.name).join('، ')}</dd></div>
   {hasTerms&&<>
    <div><dt>زمان</dt><dd>{q.date?<>{persianDate(q.date)}، <bdi>{q.start}</bdi></>:request.booking_id?'در رسید نوبت':'انتخاب از تقویم کسب‌وکار'} · {q.duration_minutes.toLocaleString('fa-IR')} دقیقه</dd></div>
    <div><dt>{request.proposal?'مبلغ نهایی':'مبلغ اولیه'}</dt><dd>{toman(q.total_rial)}</dd></div>
    <div><dt>بیعانه</dt><dd>{q.prepayment_rial==='0'?'بدون بیعانه':toman(q.prepayment_rial)}</dd></div>
    <div><dt>ماندهٔ حضوری</dt><dd>{toman(q.remaining_rial)}</dd></div>
   </>}
   <div><dt>مهلت پاسخ (تهران)</dt><dd><time dateTime={request.expires_at}>{dateTime.format(new Date(request.expires_at))}</time></dd></div>
  </dl>
  {request.proposal && request.proposal.prepayment_rial!=='0' && <p>بیعانه فقط پس از پذیرش این پیشنهاد و نگه‌داشتن زمان پرداخت می‌شود. در صورت لغو، مبالغ پرداخت‌شده طبق شرایط نوبت به کیف پول برمی‌گردد.</p>}
  {request.note && <p className="handshake-note"><strong>{custom?'توضیحات مشتری: ':'یادداشت مشتری: '}</strong>{request.note}</p>}
  {Boolean(request.attachments?.length)&&<ul className="custom-media" aria-label="پیوست‌های خصوصی">
   {request.attachments?.map((attachment,i)=>{
    const source='/v1/'+realm+'/booking-requests/'+encodeURIComponent(request.id)+'/attachments/'+encodeURIComponent(attachment.id);
    const number=(i+1).toLocaleString('fa-IR');
    const label=(attachment.mime.startsWith('image/')?'عکس':attachment.mime.startsWith('video/')?'ویدیو':'ویس')+' '+number;
    return <li key={attachment.id}><span>{label}</span>{
     attachment.mime.startsWith('image/')?<a href={source} target="_blank" rel="noreferrer"><img src={source} alt={label} loading="lazy"/></a>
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
   .then(value=>{if(!controller.signal.aborted)setData(value)})
   .catch(e=>{if(!controller.signal.aborted&&e instanceof Error)setError(e)})
   .finally(()=>{if(!controller.signal.aborted)setPending(false)});
  return()=>controller.abort();
 },[api,path,rev]);
 const refresh=useCallback(()=>setRev(v=>v+1),[]);
 return {data,error,pending,refresh};
}

export function RequestList({ api, realm }: { api:SessionAPI;realm:'customer'|'provider' }) {
 const [cursor,setCursor]=useState(''),[page,setPage]=useState<BookingRequestPage|null>(null),[error,setError]=useState<Error|null>(null),[rev,setRev]=useState(0),[pending,setPending]=useState(true);
 useEffect(()=>{
  const controller=new AbortController();
  setPending(true);setError(null);
  void api.call<BookingRequestPage>('/v1/'+realm+'/booking-requests?cursor='+encodeURIComponent(cursor),{signal:controller.signal,fresh:true})
   .then(value=>{if(!controller.signal.aborted)setPage(value)})
   .catch(e=>{if(!controller.signal.aborted&&e instanceof Error)setError(e)})
   .finally(()=>{if(!controller.signal.aborted)setPending(false)});
  return()=>controller.abort();
 },[api,realm,cursor,rev]);
 return <>
  <RequestState error={error} pending={pending} retry={()=>setRev(v=>v+1)}/>
  {!pending&&!error&&page&&(page.items.length?<ul className="handshake-list">
   {page.items.map(r=><li key={r.id}><a href={(realm==='provider'?'/provider/calendar/':'/booking/')+'?request='+encodeURIComponent(r.id)}>
    <strong>{realm==='provider'?r.customer_name:r.quote.business_name}</strong>
    <span>{requestStatus[r.state]}</span>
    <small>{r.kind==='custom'?'سرویس اختصاصی · ':''}{(r.proposal??r.quote).date?<>{persianDate((r.proposal??r.quote).date)}، <bdi>{(r.proposal??r.quote).start}</bdi></>:r.proposal?'انتخاب زمان از تقویم':'درخواست بدون زمان'}</small>
   </a></li>)}
  </ul>:<p>درخواستی در این صفحه نیست.</p>)}
  <div className="handshake-actions">
   {cursor && <Button variant="outline" type="button" disabled={pending} onClick={()=>setCursor('')}>درخواست‌های تازه</Button>}
   {page?.next_cursor && <Button variant="outline" type="button" disabled={pending} onClick={()=>setCursor(page.next_cursor)}>درخواست‌های قدیمی‌تر</Button>}
   <Button variant="outline" type="button" disabled={pending} onClick={()=>setRev(v=>v+1)}>به‌روزرسانی</Button>
  </div>
 </>;
}
