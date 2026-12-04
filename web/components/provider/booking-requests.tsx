"use client";
import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { AmountInput } from '@/components/ui/amount-input';
import { DatePicker } from '@/components/ui/date-picker';
import { TimePicker } from '@/components/ui/time-picker';
import { today } from '@/lib/format';
import type { BookingRequest, BookingRequestAction } from '@/lib/api/contract';
import type { SessionAPI } from '@/components/auth/session-provider';
import { RequestList, RequestTerms, RequestTimeline, requestStatus, useRequestRead } from '@/components/booking/request-details';
import { useCommand } from './use-command';

export function BookingRequests({ id,api }: { id:string;api:SessionAPI }) {
 return <section className="handshake-panel provider-requests" tabIndex={0} aria-labelledby="provider-requests-heading">
  <div className="handshake-heading"><h2 id="provider-requests-heading">درخواست‌های نوبت</h2><a href="/provider/calendar/">تقویم</a></div>
  <p>درخواست هنوز زمانی را در تقویم نمی‌بندد. پیشنهاد را بفرست تا مشتری خودش تأیید کند.</p>
  {id==='list'?<RequestList api={api} realm="provider"/>:<>
   <a href="/provider/calendar/?request=list">همهٔ درخواست‌ها</a><ProviderRequest key={id} id={id} api={api}/>
  </>}
 </section>;
}

function ProviderRequest({api,id}:{api:SessionAPI;id:string}) {
 const path='/v1/provider/booking-requests/'+encodeURIComponent(id);
 const {data:request,error,pending,refresh}=useRequestRead(api,path);
 return <>
  <RequestState error={error} pending={pending} retry={refresh}/>
  {!error&&request&&<ProviderRequestForm key={request.version} api={api} path={path} request={request} pending={pending} refresh={refresh}/>}
 </>;
}

function ProviderRequestForm({api,path,request,pending,refresh}:{api:SessionAPI;path:string;request:BookingRequest;pending:boolean;refresh:()=>void}) {
 const command=useCommand(api);
 const previous=request.proposal??request.quote;
 const custom=request.kind==='custom';
 const [date,setDate]=useState(previous.date),[start,setStart]=useState(previous.start),[total,setTotal]=useState(custom&&request.proposal?request.proposal.total_rial:'');
 const [duration,setDuration]=useState(custom&&request.proposal?String(request.proposal.duration_minutes):'');
 const [deposit,setDeposit]=useState(custom&&request.proposal?.deposit_rial!=='0'?request.proposal?.deposit_rial??'':'');
 const [fixed,setFixed]=useState(custom&&Boolean(request.proposal?.date));
 const customDuration=Number(duration);
 const validCustom=total!==''&&BigInt(total)<=100000000000n&&BigInt(total)%10n===0n&&Number.isInteger(customDuration)&&customDuration>=5&&customDuration<=480&&customDuration%5===0&&
  (!deposit||(BigInt(deposit)<=BigInt(total)&&BigInt(deposit)%10n===0n))&&(!fixed||(Boolean(date)&&Boolean(start)));
 const [edit,setEdit]=useState(false),[updated,setUpdated]=useState(false);
 useEffect(()=>{if(!updated)return;refresh()},[updated]); // refresh after a committed action
 const active=['requested','offered','payment_failed_retryable'].includes(request.state);
 const disabled=pending||command.busy||command.unknown||updated;
 async function respond(action:BookingRequestAction['action']){
  const body:BookingRequestAction={action,version:request.version,revision:request.revision};
  if(action==='offer'){
   if(!custom||fixed){body.date=date;body.start=start}
   if(total!=='')body.total_rial=total;
   if(custom){body.duration_minutes=customDuration;if(deposit!=='')body.deposit_rial=deposit}
  }
  if(await command.run(path+'/respond',{method:'POST',body}))setUpdated(true);
 }
 return <>
  <p role="status" className="handshake-state">{requestStatus[request.state]}{request.customer_name?' · '+request.customer_name:''}</p>
  <RequestTerms request={request} realm="provider"/>
  <RequestState error={command.error} retry={command.unknown?()=>void respond('offer'):()=>{command.clear();refresh()}}/>
  {active&&<form onSubmit={e=>{e.preventDefault();void respond('offer')}}>
   {custom?<fieldset disabled={disabled} className="custom-offer-form">
    <legend>پیشنهاد سرویس اختصاصی</legend>
    <div className="handshake-edit">
     <AmountInput label="قیمت کل (تومان)" value={total} onChange={setTotal} required/>
     <label>مدت انجام (دقیقه)<input type="number" inputMode="numeric" dir="ltr" min={5} max={480} step={5} value={duration} onChange={e=>setDuration(e.target.value)} required/></label>
     <AmountInput label="بیعانه (تومان)" value={deposit} onChange={setDeposit} description="اختیاری؛ خالی یعنی بدون بیعانه."/>
    </div>
    <label className="toggle-label"><input type="checkbox" checked={fixed} onChange={e=>setFixed(e.target.checked)}/>روز و ساعت مشخص پیشنهاد بده</label>
    {fixed?<div className="handshake-edit">
     <DatePicker label="تاریخ پیشنهادی" value={date} min={today()} onChange={setDate}/>
     <TimePicker label="ساعت پیشنهادی" value={start} onChange={setStart}/>
    </div>:<p>مشتری بعد از دیدن قیمت، وقت مناسب را از تقویم تو انتخاب می‌کند.</p>}
   </fieldset>:<>
   <button type="button" className="text-action" disabled={disabled} aria-expanded={edit} onClick={()=>setEdit(!edit)}>{edit?'پنهان‌کردن ویرایش':'تغییر زمان یا قیمت'}</button>
   {edit&&<div className="handshake-edit"><DatePicker label="تاریخ پیشنهادی" value={date} onChange={setDate} disabled={disabled}/><TimePicker label="ساعت پیشنهادی" value={start} onChange={setStart} disabled={disabled}/><AmountInput label="مبلغ پیشنهادی (تومان)" description="اختیاری؛ برای مبلغ عادی خدمت خالی بگذار." value={total} onChange={setTotal} disabled={disabled}/></div>}
   </>}
   <div className="handshake-actions"><Button type="submit" disabled={disabled||(custom?!validCustom:!date||!start)}>ارسال پیشنهاد</Button>
    <Button type="button" variant="outline" disabled={disabled} onClick={()=>void respond('decline')}>رد درخواست</Button></div>
  </form>}
  {request.booking_id && request.state==='confirmed'&&<a href={'/booking/?realm=provider&id='+encodeURIComponent(request.booking_id)}>مشاهدهٔ نوبت قطعی</a>}
  <Button type="button" variant="outline" disabled={disabled} onClick={refresh}>به‌روزرسانی وضعیت</Button>
  <RequestTimeline request={request}/>
 </>;
}
