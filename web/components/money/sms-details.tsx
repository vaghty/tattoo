"use client";
import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { SMSContact, SMSCreditPage, SMSRecipientPage } from '@/lib/api/contract';
import { Status, useMoneyCommand, type MoneyAPI } from './shared';

const smsLabels:Record<string,string>={queued:'در صف ارسال',accepted:'پذیرفته‌شده',delivered:'رسیده',undelivered:'نرسیده',blocked:'مسدود',suppressed:'ارسال نشد',purchase:'خرید اعتبار',reserve:'رزرو اعتبار'};
function SMSStatus({value}:{value:string}){return smsLabels[value]?<span className={'money-status money-status-'+value}>{smsLabels[value]}</span>:<Status value={value}/>}

export function CampaignDetails({ api, id }: { api: MoneyAPI; id: string }) {
 const [page,setPage]=useState<SMSRecipientPage|null>(null),[error,setError]=useState<Error|null>(null),[busy,setBusy]=useState(false);
 const cursors=useRef<string[]>(['']),lock=useRef(false),refresh=useRef<()=>void>(()=>{}),generation=useRef(0);
 useEffect(()=>{
  const own=++generation.current,controller=new AbortController();cursors.current=[''];lock.current=false;setPage(null);setError(null);
  const path=(cursor:string)=>'/v1/provider/campaigns/'+encodeURIComponent(id)+'/recipients'+(cursor?'?cursor='+encodeURIComponent(cursor):'');
  async function read(){
   if(lock.current||controller.signal.aborted||document.visibilityState==='hidden')return;
   lock.current=true;setBusy(true);
   try{const pages=await Promise.all(cursors.current.map(cursor=>api.call<SMSRecipientPage>(path(cursor),{fresh:true,signal:controller.signal})));if(own===generation.current&&!controller.signal.aborted){setPage({items:[...new Map(pages.flatMap(value=>value.items).map(item=>[item.id,item])).values()],next_cursor:pages.at(-1)?.next_cursor??''});setError(null)}}
   catch(error){if(!controller.signal.aborted&&own===generation.current)setError(error as Error)}
   finally{if(own===generation.current){lock.current=false;setBusy(false)}}
  }
  refresh.current=()=>void read();void read();const timer=setInterval(()=>void read(),15000);
  return()=>{controller.abort();clearInterval(timer);generation.current++};
 },[api,id]);
 async function more(){
  if(lock.current||!page?.next_cursor)return;
  const own=generation.current,cursor=page.next_cursor;lock.current=true;setBusy(true);
  try{const next=await api.call<SMSRecipientPage>('/v1/provider/campaigns/'+encodeURIComponent(id)+'/recipients?cursor='+encodeURIComponent(cursor),{fresh:true});if(own===generation.current){if(!cursors.current.includes(cursor))cursors.current.push(cursor);setPage(previous=>({items:[...new Map([...(previous?.items??[]),...next.items].map(item=>[item.id,item])).values()],next_cursor:next.next_cursor}));setError(null)}}
  catch(error){if(own===generation.current)setError(error as Error)}finally{if(own===generation.current){lock.current=false;setBusy(false)}}
 }
 return <div><RequestState error={error} retry={()=>refresh.current()}/>{page?<><ul className="sms-recipient-list">{page.items.map(r=><li key={r.id}><span>{r.name}</span><SMSStatus value={r.error_code==='cancelled'?'cancelled':r.vendor_status===14?'blocked':r.state}/><small>{r.segments.toLocaleString('fa-IR')} بخش{r.error_code&&r.error_code!=='0'&&r.error_code!=='cancelled'?' · '+r.error_code:''}</small></li>)}</ul>{page.next_cursor?<Button variant="outline" disabled={busy} onClick={()=>void more()}>نمایش گیرنده‌های بیشتر</Button>:null}</>:!error?<p role="status">در حال خواندن وضعیت گیرنده‌ها…</p>:null}</div>;
}
export function SMSAccountDetails({api}:{api:MoneyAPI}){
 const [phone,setPhone]=useState(''),[credits,setCredits]=useState<SMSCreditPage|null>(null),[error,setError]=useState<Error|null>(null);const cmd=useMoneyCommand(api);
 useEffect(()=>{let live=true;void Promise.all([api.call<SMSContact>('/v1/provider/sms/contact',{fresh:true}),api.call<SMSCreditPage>('/v1/provider/sms/credits',{fresh:true})]).then(([c,h])=>{if(live){setPhone(c.phone);setCredits(h)}}).catch(e=>{if(live)setError(e as Error)});return()=>{live=false}},[api]);
 async function more(){try{const next=await api.call<SMSCreditPage>('/v1/provider/sms/credits?cursor='+encodeURIComponent(credits?.next_cursor??''),{fresh:true});setCredits(p=>({items:[...(p?.items??[]),...next.items],next_cursor:next.next_cursor}))}catch(e){setError(e as Error)}}
 return <section className="money-card"><h2>تماس و گردش اعتبار</h2><RequestState error={error}/><RequestState error={cmd.error}/><form onSubmit={e=>{e.preventDefault();void cmd.run('/v1/provider/sms/contact',{phone})}}><label className="money-field">شماره تماس کسب‌وکار<input inputMode="tel" value={phone} onChange={e=>setPhone(e.target.value)} disabled={cmd.busy||cmd.unknown}/></label><p className="money-help">این شماره را با اجازه صاحب شماره ثبت کن. پس از پرداخت نوبت، برای تماس مستقیم در پیام مشتری قرار می‌گیرد.</p><Button disabled={cmd.busy||!phone.trim()}>{cmd.unknown?'بررسی همان درخواست':'ثبت شماره تماس'}</Button></form><h3>گردش اعتبار خریداری‌شده</h3><ul className="sms-recipient-list">{credits?.items.map(x=><li key={x.id}><SMSStatus value={x.kind}/><span>{x.available_delta.toLocaleString('fa-IR')} اعتبار آزاد · {x.reserved_delta.toLocaleString('fa-IR')} رزرو</span><small>{new Date(x.created_at).toLocaleDateString('fa-IR',{timeZone:'Asia/Tehran'})}</small></li>)}</ul>{credits?.next_cursor?<Button variant="outline" onClick={()=>void more()}>گردش قدیمی‌تر</Button>:null}</section>;
}

export function AppointmentSMSHistory({api,id}:{api:MoneyAPI;id:string}){
 const [items,setItems]=useState<import('@/lib/api/contract').SMSAppointmentNotice[]|null>(null),[error,setError]=useState<Error|null>(null),[open,setOpen]=useState(false);
 useEffect(()=>{if(!open)return;let live=true;async function read(){try{const value=await api.call<import('@/lib/api/contract').SMSAppointmentNotice[]>('/v1/provider/appointments/'+id+'/sms',{fresh:true});if(live){setItems(value);setError(null)}}catch(e){if(live)setError(e as Error)}}void read();const timer=setInterval(()=>{if(document.visibilityState==='visible')void read()},15000);return()=>{live=false;clearInterval(timer)}},[api,id,open]);
 const kinds:Record<string,string>={confirmed:'ثبت نوبت',payment:'پرداخت',cancelled:'لغو',rescheduled:'تغییر زمان',completed:'انجام خدمت',in_progress:'آغاز خدمت'};
 return <details onToggle={e=>setOpen(e.currentTarget.open)}><summary>وضعیت پیامک‌های نوبت</summary><RequestState error={error}/>{items?.length===0?<p className="money-help">هنوز پیامکی برای این نوبت در صف ثبت نشده است.</p>:null}<ul className="sms-recipient-list">{items?.map(x=><li key={x.id}><span>{kinds[x.kind]??'اطلاع‌رسانی'} · {x.role==='provider'?'شما':x.role==='customer'?'مشتری':'هر دو'}</span><SMSStatus value={x.state}/></li>)}</ul></details>
}
