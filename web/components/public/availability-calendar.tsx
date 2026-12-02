"use client";
import { useEffect, useRef, useState } from 'react';
import { CalendarDays, ChevronDown, ChevronLeft, ChevronRight, Clock, Scissors } from 'lucide-react';
import { Button } from '@/components/ui/button';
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
 const [servicePickerOpen, setServicePickerOpen] = useState(!key);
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
  if (!chosen || !start || busy || (confirming.current && !confirming.current.signal.aborted)) return;
  const controller = new AbortController();
  const epoch = generation.current;
  confirming.current = controller;
  setBusy(true);
  setError('');
  try {
    const response = await api.current.request<BookingAvailability>(`/v1/public/businesses/${encodeURIComponent(username)}/availability?date=${date}&services=${encodeURIComponent(key)}`, { signal: controller.signal });
    if (epoch !== generation.current || controller.signal.aborted) return;
    const slots = futureSlots(date, response.slots);
    setDays(rows => rows.map(row => row.date === date ? { date, slots } : row));
    if (!slots.some(slot => slot.start === start)) {
      setStart('');
      setError('این زمان دیگر آزاد نیست. زمان دیگری انتخاب کن.');
      return;
    }
    onContinue({ serviceIds: ids, date, start });
  } catch {
    if (!controller.signal.aborted) setError('بررسی دوبارهٔ زمان انجام نشد. دوباره تلاش کن.');
  } finally {
    if (confirming.current === controller) confirming.current = null;
    if (!controller.signal.aborted) setBusy(false);
  }
 }
 return <section className="public-availability" aria-label="وقت‌های آزاد" dir="rtl">
  <details className="availability-services" open={servicePickerOpen} onToggle={event => setServicePickerOpen(event.currentTarget.open)}>
    <summary>
      <span><Scissors size={17} aria-hidden="true"/>{key ? 'تغییر خدمات' : 'ابتدا خدمات را انتخاب کن'}</span>
      {key ? <small>{ids.length.toLocaleString('fa-IR')} خدمت · {duration.toLocaleString('fa-IR')} دقیقه</small> : null}
      <ChevronDown className="availability-disclosure" size={18} aria-hidden="true"/>
    </summary>
    <fieldset>
      <legend className="sr-only">خدمات موردنظر</legend>
      {services.filter(service => !service.archived).map(service => <label key={service.id}>
        <input type="checkbox" checked={ids.includes(service.id)}
          onChange={() => onSelectServices(ids.includes(service.id) ? ids.filter(id => id !== service.id) : [...ids, service.id])}/>
        <span>{service.name}<small>{service.duration_minutes.toLocaleString('fa-IR')} دقیقه</small></span>
      </label>)}
    </fieldset>
  </details>
  {key ? <div className="availability-calendar">
    <div className="availability-heading">
      <h3><CalendarDays size={18} aria-hidden="true"/>روز و ساعت</h3>
      <nav aria-label="بازهٔ جستجوی وقت‌ها">
        {offset > 0 ? <Button size="sm" variant="outline" disabled={busy} onClick={() => setOffset(value => Math.max(0, value - 7))}>
          <ChevronRight aria-hidden="true"/>روزهای قبل
        </Button> : null}
        {offset + 7 <= 60 ? <Button size="sm" variant="outline" disabled={busy} onClick={() => setOffset(value => value + 7)}>
          روزهای بیشتر<ChevronLeft aria-hidden="true"/>
        </Button> : null}
      </nav>
    </div>
    {busy ? <p className="availability-message" role="status">در حال بررسی وقت‌های آزاد…</p> : null}
    {error ? <div className="availability-message availability-alert" role="alert">
      <p>{error}</p>
      <Button size="sm" variant="outline" onClick={() => { cache.current.clear(); setRevision(value => value + 1); }}>تلاش دوباره</Button>
    </div> : null}
    {!busy && !error && !visible.length ? <p className="availability-message" role="status">
      {offset + 7 > 60 ? 'در این بازه تا پایان مهلت رزرو وقت آزادی پیدا نشد.' : 'در این بازه وقت آزادی پیدا نشد.'}
    </p> : null}
    {visible.length ? <div className="availability-dates" role="group" aria-label="روزهای دارای وقت آزاد">
      {visible.map(day => <button key={day.date} aria-pressed={date === day.date} disabled={busy} onClick={() => { setDate(day.date); setStart(''); }}>{dateLabel(day.date)}</button>)}
    </div> : null}
    {chosen ? <>
      <h4><Clock size={16} aria-hidden="true"/>{dateLabel(date)}</h4>
      <div className="availability-slots" role="group" aria-label="ساعت‌های آزاد">
        {chosen.slots.map(slot => <button key={slot.start} aria-pressed={start === slot.start} disabled={busy} onClick={() => setStart(slot.start)}><bdi>{slot.start}</bdi></button>)}
      </div>
    </> : null}
    {chosen && start && chosen.slots.some(slot => slot.start === start) ? <div className="availability-continue">
      <span>{duration.toLocaleString('fa-IR')} دقیقه · <bdi>{start}</bdi> به وقت تهران</span>
      <Button disabled={busy} onClick={() => void proceed()}>ادامه رزرو<ChevronLeft aria-hidden="true"/></Button>
    </div> : null}
    <small>زمان تا تأیید نهایی نگه داشته نمی‌شود.</small>
  </div> : null}
 </section>;
}
