"use client";
import { PROVIDER_REQUESTS_HREF, PROVIDER_SETUP_HREF } from '@/lib/provider/links';
import { AmountInput } from '@/components/ui/amount-input';
import { RequestError } from '@/lib/api/client';
import { isDateKey, shiftDate } from '@/lib/persian-date';
import { parseClock, timeDigits } from '@/lib/time-clock';
import { useLeaveGuard } from './use-leave-guard';
import { LoadingPanel } from "@/components/ui/loading";

import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { Plus, Clock3, History, Settings2 } from 'lucide-react';
import { today, dateLabel, timeLabel, money, type ProviderContext } from './shell';
import type { Appointment, CalendarRange, ManualBooking, Workspace } from '@/lib/api/contract';
import { DatePicker } from '@/components/ui/date-picker';
import { TimePicker } from '@/components/ui/time-picker';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import dynamic from 'next/dynamic';
const BookingRequests=dynamic(()=>import('./booking-requests').then(m=>m.BookingRequests),{ssr:false,loading:()=> <LoadingPanel label="در حال آماده‌کردن درخواست‌ها…" size="sm"/>});
const SlotOfferLink=dynamic(()=>import('@/components/offers/calendar-link').then(m=>m.SlotOfferLink),{ssr:false});
const AppointmentSMSHistory=dynamic(()=>import('../money/sms-details').then(m=>m.AppointmentSMSHistory));
const Schedule = dynamic(() => import('@/components/calendar/schedule').then(m => m.Schedule), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌کردن تقویم…" size="sm" minHeight={80}/> });
const ClientPicker = dynamic(() => import('./client-picker').then(m => m.ClientPicker), { ssr: false, loading: () => <LoadingPanel label="در حال خواندن مشتری‌ها…" size="sm"/> });
import { appointmentStatusLabels, closeRange, openRange, minute, clock, type Selection } from '@/components/calendar/model';
import { useCommand } from './use-command';
import { useCalendarLive } from './use-calendar-live';
import { DurationPicker } from '@/components/calendar/duration-picker';

import './calendar-workspace.css';

function validIranianMobile(value: string) {
 const clean = timeDigits(value.trim()).replace(/[ ()-]/g, '');
 return /^(09|\+989|00989)[0-9]{9}$/.test(clean);
}
function appointmentEnd(start: string, duration: number) {
 const end = minute(start) + duration;
 return duration >= 5 && duration <= 480 && duration % 5 === 0 && end <= 1439 ? clock(end) : '';
}

type RangeReader = (from: string, to: string, signal: AbortSignal) => Promise<CalendarRange>;

// An appointment URL and the initial day grid can need the exact same read.
// Share only that in-flight read. Refreshes always start a fresh read, and a
// canceled editor or grid never affects its sibling's result.
function linkedDayRead(date: string, load: RangeReader) {
 let pending: { controller: AbortController; result: Promise<CalendarRange> } | null = null;
 let started = false, firstGrid = true, shared = false;
 function read() {
  if (pending) return pending.result;
  started = true;
  const controller = new AbortController();
  const result = load(date, date, controller.signal).finally(() => {
   if (pending?.controller === controller) pending = null;
  });
  pending = { controller, result };
  return result;
 }
 return {
  read,
  initialGrid(from: string, to: string) {
   if (!firstGrid) return null;
   firstGrid = false;
   if (from !== date || to !== date || (started && !pending)) return null;
   shared = true;
   return read();
  },
  isShared: () => shared,
  reset() { pending?.controller.abort(); pending = null; started = false; firstGrid = true; shared = false; },
 };
}

type Editor = 'select' | 'book' | 'close' | 'open' | 'detail' | 'move' | 'cancel' | 'progress';
export function Calendar({ ctx }: { ctx: ProviderContext }) {
 const query = useSearchParams().toString();
 const target = useMemo(() => {
  const params = new URLSearchParams(query), d = params.get('date');
  const start = params.get('start') ?? '';
  return { date: d && isDateKey(d) ? d : today(), appointment: params.get('appointment'), request: params.get('request'),
   booking: params.get('book') === '1', start: /^([01]\d|2[0-3]):[0-5]\d$/.test(start) ? start : '', client: params.get('client') };
 }, [query]);
 const [dateChoice, setDateChoice] = useState<{ target: typeof target; date: string } | null>(null);
 const date = dateChoice?.target === target ? dateChoice.date : target.date;
 const [revision, setRevision] = useState(0), [editor, setEditor] = useState<Editor | null>(null);
 const pendingLink = useRef<AbortController | null>(null);
 const disregardLink = () => { pendingLink.current?.abort(); pendingLink.current = null; };
 function chooseDate(next: string) {
  if (next === date) return;
  disregardLink(); setDateChoice({ target, date: next });
 }
 const [selectedState, setSelectedState] = useState<'free' | 'closed'>('free');
 const [selection, setSelection] = useState<Selection>({ date: today(), start: '', end: '' });
 const [appointment, setAppointment] = useState<Appointment | null>(null), [service, setService] = useState('');
 const [clientID, setClientID] = useState('');
 const [newClient, setNewClient] = useState(false), [name, setName] = useState(''), [phone, setPhone] = useState('');
 const [collected, setCollected] = useState('0'), [saved, setSaved] = useState(''), [error, setError] = useState<Error | null>(null);
 const [edited, setEdited] = useState(false);
 const [invalidField, setInvalidField] = useState<'name' | 'phone' | null>(null);
 const form = useRef<HTMLFormElement>(null), fieldErrorId = useId();
 const opener = useRef<HTMLElement | null>(null);
 const heading = useRef<HTMLHeadingElement>(null);
 const rememberOpener = () => { opener.current = document.activeElement instanceof HTMLElement ? document.activeElement : null; };
 const dragCommand = useCommand(ctx.api);
 const [pendingMove, setPendingMove] = useState<{ appointment: Appointment; destination: Selection } | null>(null);
 const live = useCalendarLive(() => setRevision(n => n + 1));
 const cmd = useCommand(ctx.api);
 const active = ctx.workspace.document.services.filter(s => !s.archived);
 const studio = ctx.workspace.business_type === 'tattoo';
 const ready = !studio && Boolean(ctx.workspace.id && active.length && ctx.workspace.document.week.some(d => d.intervals.length));
 const load = useCallback((from: string, to: string, signal: AbortSignal) => ctx.api.call<CalendarRange>(`/v1/provider/calendar/range?from=${from}&to=${to}`, { signal, fresh: true }), [ctx.api]);
 const linkedDay = useMemo(() => target.appointment && !target.request ? linkedDayRead(target.date, load) : null, [target, load]);
 // Cancellation history resolves notice links but must not cover a free slot.
 const loadSchedule = useCallback(async (from: string, to: string, signal: AbortSignal) => {
  const range = await (linkedDay?.initialGrid(from, to) ?? load(from, to, signal));
  return { ...range, days: range.days.map(day => ({ ...day, appointments: day.appointments?.filter(a => a.status !== 'cancelled') })) };
 }, [load, linkedDay]);
 async function reschedule(appointment: Appointment, destination: Selection) {
  setPendingMove({ appointment, destination }); setSaved('');
  const ok = await dragCommand.run(`/v1/provider/appointments/${appointment.id}/time`, { method: 'PATCH', version: appointment.version, body: { date: destination.date, start: destination.start } });
  if (ok) { setPendingMove(null); setSaved(`نوبت ${appointment.client_name} به ${dateLabel(destination.date)}، ساعت ${destination.start} جابجا شد.`); }
  return ok;
 }
 function begin(s: Selection, mode: Editor = 'select', state: 'free' | 'closed' = 'free') {
  disregardLink(); rememberOpener(); cmd.clear(); setError(null); setSaved(''); setSelectedState(state); setSelection(s.start && !s.end ? { ...s, end: appointmentEnd(s.start, active[0]?.duration_minutes??30) } : s); setService(active[0]?.id ?? ''); setClientID(''); setEdited(false); setNewClient(false); setName(''); setPhone(''); setInvalidField(null); setEditor(mode);
 }
 useEffect(() => {
  if (target.request) return;
  if (target.booking && !studio) {
   begin({ date: target.date, start: target.start, end: '' }, 'book');
   if (target.client) setClientID(target.client);
  }
  if (!linkedDay || !target.appointment) return;
  const controller = new AbortController();
  pendingLink.current = controller;
  setAppointment(null); setEditor(null); setError(null); setSaved('');
  void linkedDay.read().then(range => {
   if (controller.signal.aborted) return;
   const found = range.days.find(day => day.date === target.date)?.appointments?.find(a => a.id === target.appointment);
   if (found) { setAppointment(found); setSelection({ date: target.date, start: '', end: '' }); setEditor('detail'); }
   else setSaved('این نوبت در این روز پیدا نشد؛ ممکن است زمانش تغییر کرده باشد.');
  }).catch(reason => {
   // The range's own retry handles a shared read failure; show just one error.
   if (!controller.signal.aborted && !linkedDay.isShared()) setError(reason);
  });
  return () => {
   controller.abort();
   if (pendingLink.current === controller) pendingLink.current = null;
   linkedDay.reset();
  };
 }, [target, linkedDay, studio]); // eslint-disable-line react-hooks/exhaustive-deps
 async function done(message: string, workspaceChanged = false) {
  setEditor(null); setEdited(false); setSaved(message); setRevision(n => n + 1); chooseDate(selection.date);
  if (workspaceChanged) try { ctx.setWorkspace(await ctx.api.call<Workspace>('/v1/provider/workspace', { fresh: true })); } catch (e) { if (e instanceof Error) setError(e); }
 }
 function invalid(message: string, selector: string, field: 'name' | 'phone' | null = null) {
  setInvalidField(field);
  setError(new Error(message));
  form.current?.querySelector<HTMLElement>(selector)?.focus();
 }
 async function submit() {
  if (cmd.busy) return;
  setError(null); setInvalidField(null);
  if (!cmd.unknown && (editor === 'book' || editor === 'move' || editor === 'close' || editor === 'open')) {
   const d = today();
   if (!isDateKey(selection.date) || selection.date < d || ((editor === 'book' || editor === 'move') && selection.date > shiftDate(d,180))) {
    return invalid(editor === 'book' || editor === 'move' ? 'تاریخ نوبت باید بین امروز و ۱۸۰ روز آینده باشد.' : 'تاریخ امروز یا روزی بعد از آن را انتخاب کن.', '.date-trigger');
   }
   if (!parseClock(selection.start)) return invalid('ساعت شروع را انتخاب کن.', '.clock-trigger');
   if ((editor === 'book' || editor === 'move' || editor === 'open') && Date.parse(selection.date + 'T' + selection.start + ':00+03:30') <= Date.now()) {
    return invalid('این ساعت گذشته است. ساعت یا تاریخ تازه‌ای انتخاب کن.', '.clock-trigger');
   }
   if (editor !== 'move' && (!parseClock(selection.end) || (minute(selection.end) - minute(selection.start)) < 5)) {
    return invalid('مدت معتبر انتخاب کن؛ پایان باید بعد از شروع و در همین روز باشد.', '.calendar-custom-duration input');
   }
  }
  if (editor === 'book') {
   if (!ready || !active.some(item => item.id === service)) return;
   if (!cmd.unknown) {
    if (!active.some(item => item.id === service)) return invalid('خدمت فعال را انتخاب کن.', '[name="appointment-service"]');
    if (!newClient && !clientID) return invalid('یک مشتری انتخاب کن یا «مشتری تازه» را بزن.', '.calendar-client-fields select');
    if (newClient && !name.trim()) return invalid('نام مشتری تازه را بنویس.', '[name="appointment-name"]', 'name');
    if (newClient && !validIranianMobile(phone)) return invalid('شمارهٔ موبایل ایران را کامل بنویس؛ مثلاً ۰۹۱۲۳۴۵۶۷۸۹.', '[name="appointment-phone"]', 'phone');
   }
   const body: ManualBooking = { service_id: service, date: selection.date, start: selection.start, ...(selection.end ? { end: selection.end } : {}), ...(newClient ? { new_client: { name: name.trim(), phone: timeDigits(phone.trim()) } } : { client_id: clientID }) };
   if (await cmd.run('/v1/provider/appointments', { method: 'POST', body })) await done('نوبت ثبت شد.');
  } else if (editor === 'close' || editor === 'open') {
   try { const document = (editor === 'open' ? openRange : closeRange)(ctx.workspace.document, selection); if (await cmd.run('/v1/provider/workspace', { method: 'POST', version: ctx.workspace.version, body: { document, published: ctx.workspace.published } })) await done(editor === 'open' ? 'این بازه برای رزرو باز شد.' : 'این بازه برای رزرو بسته شد.', true); }
   catch (e) { if (e instanceof Error) setError(e); }
  } else if (appointment) {
   const path = `/v1/provider/appointments/${appointment.id}`;
   if (editor === 'move' && await cmd.run(path + '/time', { method: 'PATCH', version: appointment.version, body: { date: selection.date, start: selection.start } })) await done('نوبت جابجا شد.');
   if (editor === 'cancel' && await cmd.run(path + '/cancel', { method: 'POST', version: appointment.version })) await done('نوبت لغو و زمان آن آزاد شد.');
   if (editor === 'progress' && await cmd.run(path, { method: 'PATCH', version: appointment.version, body: { status: appointment.status === 'confirmed' ? 'in_progress' : 'completed', collected_rial: appointment.status === 'confirmed' ? '0' : collected } })) await done('وضعیت نوبت ذخیره شد.');
  }
 }
 const frozen = cmd.busy || cmd.unknown;
 const commandError = cmd.error instanceof RequestError && cmd.error.code === 'shop.schedule_conflict' && (editor === 'book' || editor === 'move')
  ? new RequestError(cmd.error.status, { code: cmd.error.code, message: 'این بازه دیگر آزاد نیست یا با ساعت کاری تداخل دارد. زمان دیگری انتخاب کن.', request_id: cmd.error.requestID })
  : cmd.error;
 const canReadFresh = cmd.error instanceof RequestError && (cmd.error.status === 412 || cmd.error.code === 'shop.schedule_conflict');

 useLeaveGuard(frozen||edited);
 const titles: Record<Editor, string> = { select: 'زمان انتخاب‌شده', book: 'نوبت دستی تازه', close: 'بستن زمان برای رزرو', open: 'بازکردن زمان برای رزرو', detail: 'جزئیات نوبت', move: 'جابجایی نوبت', cancel: 'لغو نوبت', progress: appointment?.status === 'confirmed' ? 'شروع خدمت' : 'پایان خدمت و ثبت دریافت' };
 const requestID = target.request;
 if (requestID) return <BookingRequests key={requestID} id={requestID} api={ctx.api}/>;
 return <div className="calendar-workspace">
  <div className="calendar-workspace-heading">
    <div><h1 ref={heading} tabIndex={-1}>تقویم نوبت‌ها</h1><div className={'calendar-connection ' + (live ? 'is-live' : '')}><i/>{live ? 'متصل' : 'تازه‌سازی هر ۳۰ ثانیه'}<span> · تهران</span></div></div>
    <div className="calendar-workspace-actions">
      <Link href="/provider/calendar/history/" className="calendar-hours-link" aria-label="تاریخچهٔ نوبت‌ها" title="تاریخچهٔ نوبت‌ها"><History size={18} aria-hidden="true"/><span>تاریخچه</span></Link>
      <Link href={studio ? PROVIDER_SETUP_HREF : '/provider/hours/'} className="calendar-hours-link" aria-label="ویرایش ساعت کاری" title="ویرایش ساعت کاری"><Settings2 size={18} aria-hidden="true"/><span>ساعت کاری</span></Link>
      {studio ? <Button asChild><Link href={PROVIDER_REQUESTS_HREF}>درخواست‌ها</Link></Button> : <Button disabled={!ready || dragCommand.busy || dragCommand.unknown} onClick={() => begin({ date, start: '', end: '' }, 'book')}><Plus size={18} aria-hidden="true"/>نوبت دستی</Button>}
    </div>
  </div>
  {!studio && !ready ? <div className="setup-nudge"><Clock3/><p>برای نوبت‌گذاری، یک خدمت و ساعت کاری ذخیره کن.</p><Link href="/provider/setup/">تکمیل پروفایل</Link></div> : null}
  {saved ? <p role="status" className="saved-banner">{saved}</p> : null}
  {!editor ? <RequestState error={error}/> : null}
  <RequestState error={dragCommand.error}/>
  {dragCommand.unknown && pendingMove ? <Button disabled={dragCommand.busy} onClick={async () => { if (await reschedule(pendingMove.appointment, pendingMove.destination)) setRevision(n => n + 1); }}>بررسی نتیجهٔ جابجایی</Button> : null}
  {dragCommand.error && !dragCommand.unknown ? <Button variant="outline" onClick={() => { dragCommand.clear(); setPendingMove(null); setRevision(n => n + 1); }}>خواندن تقویم تازه</Button> : null}
  {ctx.workspace.id ? <Schedule date={date} onDateChange={chooseDate} load={loadSchedule} revision={revision} management disabled={dragCommand.busy || dragCommand.unknown || cmd.busy || cmd.unknown} onReschedule={reschedule} onSelect={(s, state) => begin(s, 'select', state)} onAppointment={(a, d) => { disregardLink(); rememberOpener(); cmd.clear(); setError(null); setAppointment(a); setCollected('0'); setEdited(false); setSelection({ date: d, start: '', end: '' }); setEditor('detail'); }}/>:null}
  <Dialog open={editor !== null} onOpenChange={open => { if (!open && !frozen && (!edited||window.confirm('تغییرات نوبت ذخیره نشده است. پنجره بسته شود؟'))) {setEditor(null);setEdited(false);} }}><DialogContent className="workspace-dialog" onCloseAutoFocus={event => {
   event.preventDefault();
   const target = opener.current;
   opener.current = null;
   if (target?.isConnected && target !== document.body && !target.matches(':disabled')) target.focus({ preventScroll: true });
   else heading.current?.focus({ preventScroll: true });
  }}><DialogTitle className="dialog-title">{editor ? titles[editor] : ''}</DialogTitle><DialogDescription>{dateLabel(selection.date)}؛ ساعت‌ها به وقت تهران هستند.</DialogDescription>
   <RequestState error={(invalidField ? null : error) ?? commandError}/>
   {editor === 'select' ? <><p className="calendar-selection-question">{selectedState === 'closed' ? 'چه مقدار از این زمان بسته را برای رزرو باز کنیم؟' : studio ? 'مدت بسته بودن این بازه را انتخاب کن.' : 'مدت دلخواهت را انتخاب کن، بعد نوبت ثبت کن یا این زمان را ببند.'}</p><DurationPicker value={selection} onChange={setSelection}/><div className="calendar-choice">{selectedState === 'closed' ? <Button onClick={() => setEditor('open')}>بازکردن بازه</Button> : <>{!studio && <Button disabled={!ready || minute(selection.end) - minute(selection.start) > 480} onClick={() => setEditor('book')}>ثبت نوبت</Button>}<Button variant="outline" onClick={() => setEditor('close')}>بستن بازه</Button>{!studio&&selection.start&&selection.end?<SlotOfferLink selection={selection}/>:null}</>}</div></> : null}
   {editor === 'detail' && appointment ? <><div className="calendar-editor-summary"><strong>{appointment.client_name}</strong><span>{appointment.service_name}</span><span>{timeLabel(appointment.starts_at)} — {timeLabel(appointment.ends_at)}</span><span>{money(appointment.price_rial)}</span>{appointment.online_rial?<span>آنلاین: {money(appointment.online_rial)} · حضوری: {money(appointment.offline_rial??'0')}</span>:null}<span>{appointment.status === 'cancelled' ? 'لغو شده؛ زمان نوبت آزاد است' : appointmentStatusLabels[appointment.status]}</span></div><AppointmentSMSHistory key={appointment.id} api={ctx.api} id={appointment.id}/><div className="calendar-editor-actions">{appointment.customer_booking&&appointment.payment_mode!=='mock'&&['confirmed','in_progress','completed'].includes(appointment.status)?<Button variant="outline" disabled={cmd.busy} onClick={()=>{void cmd.run('/v1/provider/appointments/'+appointment.id+'/settlement-request',{method:'POST',body:{}}).then(ok=>{if(ok)setSaved('درخواست پرداخت ثبت شد؛ مشتری می‌تواند از بخش نوبت‌های خود پرداخت کند.')})}}>درخواست پرداخت مانده</Button>:null}{appointment.status === 'confirmed' ? <><Button variant="outline" onClick={() => { setSelection({ date: selection.date, start: '', end: '' }); setEditor('move'); }}>جابجایی</Button><Button variant="outline" onClick={() => setEditor('cancel')}>لغو نوبت</Button></> : null}{appointment.status==='completed'&&appointment.payment_mode!=='mock'?<div><AmountInput label="دریافت حضوری مانده (تومان)" value={collected} onChange={value=>{setEdited(true);setCollected(value)}} disabled={frozen}/><Button variant="outline" disabled={cmd.busy||!Number(collected)} onClick={()=>{void cmd.run('/v1/provider/appointments/'+appointment.id+'/cash',{method:'POST',body:{amount_rial:collected}}).then(ok=>{if(ok){setEditor(null);setEdited(false);setRevision(v=>v+1);setSaved('دریافت حضوری ثبت شد.')}})}}>ثبت دریافت حضوری</Button></div>:null}{['confirmed', 'in_progress'].includes(appointment.status) && selection.date <= today() ? <Button onClick={() => { setCollected('0'); setEditor('progress'); }}>{appointment.status === 'confirmed' ? 'شروع خدمت' : 'پایان خدمت'}</Button> : null}</div></> : null}
   {editor && !['select', 'detail'].includes(editor) ? <form ref={form} noValidate={editor === 'book'} onChange={() => {setEdited(true);setError(null);setInvalidField(null);if(!cmd.unknown)cmd.clear();}} onSubmit={e => { e.preventDefault(); void submit(); }}><fieldset disabled={frozen}>
    {['book', 'close', 'open', 'move'].includes(editor) ? <><DatePicker label={editor === 'move' ? 'تاریخ تازه' : 'تاریخ نوبت'} value={selection.date} min={today()} max={editor === 'book' || editor === 'move' ? shiftDate(today(),180) : undefined} onChange={date => {setEdited(true);setError(null);cmd.clear();setSelection(s => ({ ...s, date }))}} disabled={frozen}/>{editor === 'move' ? <TimePicker label="ساعت شروع" value={selection.start} onChange={start => {setEdited(true);setError(null);cmd.clear();setSelection(s => ({ ...s, start }))}} disabled={frozen}/> : <DurationPicker value={selection} onChange={value=>{setEdited(true);setError(null);cmd.clear();setSelection(value)}} disabled={frozen} defaultDuration={editor==='book'?active.find(item=>item.id===service)?.duration_minutes??30:30} maxDuration={editor === 'book' ? 480 : 1439}/>}</> : null}
    {editor === 'book' ? <><label>خدمت<select name="appointment-service" required value={service} onChange={e => {setService(e.target.value);const duration=active.find(s=>s.id===e.target.value)?.duration_minutes??30;if(selection.start)setSelection(s=>({...s,end:appointmentEnd(s.start,duration)}));}}>{active.map(s => <option key={s.id} value={s.id}>{s.name} — {s.duration_minutes} دقیقه</option>)}</select></label><small className="field-note">مدت انتخاب‌شده برای این نوبت ثبت می‌شود. تخفیف‌های واجد شرایط به‌صورت خودکار از قیمت خدمت کسر می‌شوند.</small><div className="calendar-contact-choice"><label><input type="radio" name="client-mode" checked={!newClient} onChange={() => setNewClient(false)}/>مشتری قبلی</label><label><input type="radio" name="client-mode" checked={newClient} onChange={() => setNewClient(true)}/>مشتری تازه</label></div>{newClient ? <><label>نام مشتری<input name="appointment-name" aria-invalid={invalidField === 'name' || undefined} aria-describedby={invalidField === 'name' ? fieldErrorId : undefined} required maxLength={100} autoComplete="off" value={name} onChange={e => setName(e.target.value)}/></label>{invalidField === 'name' && error ? <p id={fieldErrorId} className="calendar-field-error" role="alert">{error.message}</p> : null}<label>شمارهٔ موبایل مشتری<input name="appointment-phone" aria-invalid={invalidField === 'phone' || undefined} aria-describedby={invalidField === 'phone' ? fieldErrorId : undefined} required type="tel" inputMode="tel" dir="ltr" maxLength={22} autoComplete="off" placeholder="09xxxxxxxxx" value={phone} onChange={e => setPhone(timeDigits(e.target.value))}/></label>{invalidField === 'phone' && error ? <p id={fieldErrorId} className="calendar-field-error" role="alert">{error.message}</p> : null}<p className="field-note">فقط به دفتر مشتری‌های تو اضافه می‌شود؛ نیازی به حساب کاربری ندارد.</p></> : <div className="calendar-client-fields"><ClientPicker api={ctx.api} value={clientID} onChange={setClientID}/></div>}<p className="field-note">با فعال‌بودن اطلاع‌رسانی، جزئیات نوبت برای شما و مشتری پیامک می‌شود.</p></> : null}
    {editor === 'open' ? <p>فقط همین بازه در این تاریخ برای رزرو باز می‌شود. برنامهٔ هفتگی و سایر روزها تغییر نمی‌کنند.</p> : null}
    {editor === 'close' ? <p>فقط همین تاریخ تغییر می‌کند. اگر نوبتی در این بازه باشد، زمان بسته نمی‌شود.</p> : null}
    {editor === 'cancel' ? <p>نوبت {appointment?.client_name} لغو و زمان آن آزاد می‌شود. وضعیت مبلغ پرداخت‌شده در جزئیات نوبت مشخص می‌شود.</p> : null}
    {editor === 'progress' && appointment?.status === 'in_progress' ? <><AmountInput label="مبلغ دریافت‌شده (تومان)" value={collected} onChange={value=>{setEdited(true);setCollected(value)}} required description="فقط مبلغی که واقعاً حضوری دریافت کرده‌ای."/><div className="preset-row"><button type="button" onClick={()=>{setEdited(true);const remaining=BigInt(appointment.price_rial)-BigInt(appointment.online_rial??'0')-BigInt(appointment.offline_rial??'0');setCollected(String(remaining>0n?remaining:0n))}}>تمام مانده</button><button type="button" onClick={()=>{setEdited(true);setCollected('0')}}>دریافت نکردم</button></div></> : null}
   </fieldset><Button type="submit" loading={cmd.busy} disabled={cmd.busy || (!cmd.unknown && (editor === 'book' || editor === 'close' || editor === 'open') && Boolean(selection.start && !selection.end))}>{cmd.busy ? 'در حال ذخیره…' : cmd.unknown ? 'بررسی نتیجهٔ همان درخواست' : editor === 'book' ? 'ثبت نوبت' : editor === 'open' ? 'تأیید بازکردن بازه' : editor === 'close' ? 'تأیید بستن بازه' : editor === 'move' ? 'ذخیرهٔ زمان تازه' : editor === 'cancel' ? 'تأیید لغو نوبت' : 'تأیید و ذخیره'}</Button>
   {canReadFresh && !cmd.unknown ? <Button type="button" variant="outline" onClick={async () => {
    if (edited && !window.confirm('برای دیدن تقویم، فرم بسته می‌شود. تغییرات ذخیره نشده را کنار بگذارم؟')) return;
    setEditor(null); setEdited(false); cmd.clear(); setRevision(n => n + 1);
    try { ctx.setWorkspace(await ctx.api.call<Workspace>('/v1/provider/workspace', { fresh: true })); } catch (e) { if (e instanceof Error) setError(e); }
   }}>دیدن تقویم تازه و بستن فرم</Button> : null}
   </form> : null}
  </DialogContent></Dialog>
 </div>;
}
