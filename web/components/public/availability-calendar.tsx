"use client";
import { useEffect, useRef, useState } from 'react';
import type { BookingAvailability, ShopService } from '@/lib/api/contract';
import { createClient } from '@/lib/api/client';
import { today, dateLabel } from '@/lib/format';
import { availabilityWindow, futureSlots, loadAvailabilityWindow, type AvailableSlot } from '@/lib/availability';
import './availability-calendar.css';
export type BookingSelection = { serviceIds: string[]; date: string; start: string };
type Props = { username: string; services: ShopService[]; selectedServiceIds: string[]; onSelectServices(ids: string[]): void; onContinue(selection: BookingSelection): void };
export function PublicAvailability({username,services,selectedServiceIds,onSelectServices,onContinue}:Props) {
 const api=useRef(createClient()), cache=useRef(new Map<string,{at:number;slots:AvailableSlot[]}>());
 const ids=services.filter(s=>!s.archived&&selectedServiceIds.includes(s.id)).map(s=>s.id).sort(), key=ids.join(',');
 const [windowState,setWindowState]=useState({key:'',offset:0}),[revision,setRevision]=useState(0),[days,setDays]=useState<{date:string;slots:AvailableSlot[]}[]>([]),[date,setDate]=useState(''),[start,setStart]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState(''),[clock,setClock]=useState(Date.now());
 const generation=useRef(0), confirming=useRef<AbortController|null>(null), identity=useRef('');
 const identityKey=username+'|'+key;
 const offset=windowState.key===identityKey?windowState.offset:0;
 const setOffset=(update:(value:number)=>number)=>setWindowState({key:identityKey,offset:update(offset)});
 // Hide old selections synchronously while the effect cancels their requests.
 const current=identity.current===identityKey;
 const base=today();
 useEffect(()=>{const client=api.current;return()=>{client.dispose();confirming.current?.abort()}},[]);
 useEffect(()=>{const refresh=()=>{cache.current.clear();setStart('');setRevision(v=>v+1);setClock(Date.now())};window.addEventListener('focus',refresh);const timer=setInterval(()=>setClock(Date.now()),30000);return()=>{window.removeEventListener('focus',refresh);clearInterval(timer)}},[]);
 useEffect(()=>{setDate('');setStart('');cache.current.clear()},[identityKey]);
 useEffect(()=>{
  const controller=new AbortController(),epoch=++generation.current;confirming.current?.abort();identity.current=identityKey;
  setDays([]);setStart('');setError('');setBusy(Boolean(key));
  if(!key)return()=>controller.abort();
  const dates=availabilityWindow(base,offset);
  void loadAvailabilityWindow(dates,async d=>{
   const cached=cache.current.get(identityKey+'|'+d);
   const cacheHit=cached&&Date.now()-cached.at<30000;
   const slots=cacheHit?cached.slots:(await api.current.request<BookingAvailability>(`/v1/public/businesses/${encodeURIComponent(username)}/availability?date=${d}&services=${encodeURIComponent(key)}`,{signal:controller.signal})).slots;
   if(!cacheHit)cache.current.set(identityKey+'|'+d,{at:Date.now(),slots});return {date:d,slots:futureSlots(d,slots)};
  },controller.signal).then(rows=>{if(epoch!==generation.current||controller.signal.aborted)return;const available=rows.filter(row=>row.slots.length);setDays(available);setDate(available[0]?.date??'')}).catch(()=>{if(!controller.signal.aborted){controller.abort();setBusy(false);setError('دریافت وقت‌ها انجام نشد؛ دوباره تلاش کن.')}}).finally(()=>{if(!controller.signal.aborted)setBusy(false)});
  return()=>controller.abort();
 },[identityKey,base,offset,revision,key,username]);
 const visible=current?days.map(d=>({...d,slots:futureSlots(d.date,d.slots,clock)})).filter(d=>d.slots.length):[];
 const chosen=visible.find(d=>d.date===date),duration=services.filter(s=>ids.includes(s.id)).reduce((n,s)=>n+s.duration_minutes,0);
 async function proceed(){
  if(!chosen||!start||busy)return;const controller=new AbortController();confirming.current?.abort();confirming.current=controller;const epoch=generation.current;setBusy(true);setError('');
  try{const response=await api.current.request<BookingAvailability>(`/v1/public/businesses/${encodeURIComponent(username)}/availability?date=${date}&services=${encodeURIComponent(key)}`,{signal:controller.signal});if(epoch!==generation.current||controller.signal.aborted)return;const slots=futureSlots(date,response.slots);setDays(rows=>rows.map(row=>row.date===date?{date,slots}:row));if(!slots.some(s=>s.start===start)){setStart('');setError('این زمان دیگر آزاد نیست؛ زمان دیگری انتخاب کن');return}onContinue({serviceIds:ids,date,start})}catch{if(!controller.signal.aborted)setError('بررسی دوبارهٔ زمان انجام نشد؛ دوباره تلاش کن.')}finally{if(!controller.signal.aborted)setBusy(false)}
 }
 return <section className="public-availability" aria-label="وقت‌های آزاد" dir="rtl">
  <details open={!key}><summary>{key?'تغییر خدمات':'ابتدا خدمات را انتخاب کن'}</summary><fieldset><legend className="sr-only">خدمات موردنظر</legend>{services.filter(s=>!s.archived).map(s=><label key={s.id}><input type="checkbox" checked={ids.includes(s.id)} onChange={()=>onSelectServices(ids.includes(s.id)?ids.filter(id=>id!==s.id):[...ids,s.id])}/><span>{s.name}<small>{s.duration_minutes.toLocaleString('fa-IR')} دقیقه</small></span></label>)}</fieldset></details>
  {key?<><p>{ids.length.toLocaleString('fa-IR')} خدمت · {duration.toLocaleString('fa-IR')} دقیقه · به وقت تهران</p>{busy?<p role="status">در حال بررسی وقت‌های آزاد…</p>:null}{error?<p role="alert">{error} <button onClick={()=>{cache.current.clear();setRevision(v=>v+1)}}>تلاش دوباره</button></p>:null}
  {!busy&&!error&&!visible.length?<p role="status">{offset+7>60?'در این بازه تا پایان مهلت رزرو وقت آزادی پیدا نشد.':'در این بازه وقت آزادی پیدا نشد.'}</p>:null}
  <div className="availability-dates" aria-label="روزهای دارای وقت آزاد">{visible.map(day=><button key={day.date} aria-pressed={date===day.date} onClick={()=>{setDate(day.date);setStart('')}}>{dateLabel(day.date)}</button>)}</div>
  {chosen?<><h3>{dateLabel(date)}</h3><div className="availability-slots" aria-label="ساعت‌های آزاد">{chosen.slots.map(slot=><button key={slot.start} aria-pressed={start===slot.start} onClick={()=>setStart(slot.start)}><bdi>{slot.start}</bdi></button>)}</div></>:null}
  <nav aria-label="بازهٔ جستجوی وقت‌ها">{offset>0?<button disabled={busy} onClick={()=>setOffset(v=>Math.max(0,v-7))}>روزهای قبل</button>:null}{offset+7<=60?<button disabled={busy} onClick={()=>setOffset(v=>v+7)}>روزهای بیشتر</button>:null}</nav>
  {chosen&&start&&chosen.slots.some(s=>s.start===start)?<div className="availability-continue"><span>{duration.toLocaleString('fa-IR')} دقیقه · <bdi>{start}</bdi></span><button disabled={busy} onClick={()=>void proceed()}>ادامه رزرو</button></div>:null}<small>زمان تا تأیید نهایی نگه داشته نمی‌شود.</small></>:null}
 </section>;
}
