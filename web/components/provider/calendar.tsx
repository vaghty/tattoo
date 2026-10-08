"use client";
import { LoadingPanel } from "@/components/ui/loading";

import { useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Plus, Clock3 } from 'lucide-react';
import { ProviderGate, today, dateLabel, timeLabel, money, type ProviderContext } from './shell';
import type { Appointment, CalendarRange, ManualBooking, ShopClients, Workspace } from '@/lib/api/contract';
import { DatePicker } from '@/components/ui/date-picker';
import { TimePicker } from '@/components/ui/time-picker';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import dynamic from 'next/dynamic';
const Schedule = dynamic(() => import('@/components/calendar/schedule').then(m => m.Schedule), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌کردن تقویم…" size="sm" minHeight={80}/> });
import { closeRange, openRange, minute, clock, type Selection } from '@/components/calendar/model';
import { useCommand } from './use-command';
import { useCalendarLive } from './use-calendar-live';
import { DurationPicker } from '@/components/calendar/duration-picker';

type Editor = 'select' | 'book' | 'close' | 'open' | 'detail' | 'move' | 'cancel' | 'progress';
export function CalendarScreen({ guest }: { dashboard?: boolean; guest?: React.ReactNode }) {
 return <ProviderGate title="تقویم نوبت‌ها" guest={guest} active="/provider/calendar/">{ctx => <Calendar ctx={ctx}/>}</ProviderGate>;
}
function Calendar({ ctx }: { ctx: ProviderContext }) {
 const [date, setDate] = useState(today), [revision, setRevision] = useState(0), [editor, setEditor] = useState<Editor | null>(null);
 const [selectedState, setSelectedState] = useState<'free' | 'closed'>('free');
 const [selection, setSelection] = useState<Selection>({ date: today(), start: '', end: '' });
 const [appointment, setAppointment] = useState<Appointment | null>(null), [service, setService] = useState('');
 const [clients, setClients] = useState<ShopClients>({ items: [], next_cursor: '' }), [clientID, setClientID] = useState('');
 const [newClient, setNewClient] = useState(false), [name, setName] = useState(''), [phone, setPhone] = useState('');
 const [collected, setCollected] = useState('0'), [saved, setSaved] = useState(''), [error, setError] = useState<Error | null>(null);
 const [clientsLoading, setClientsLoading] = useState(false);
 const dragCommand = useCommand(ctx.api);
 const [pendingMove, setPendingMove] = useState<{ appointment: Appointment; destination: Selection } | null>(null);
 const live = useCalendarLive(() => setRevision(n => n + 1));
 const cmd = useCommand(ctx.api), deepLink = useRef(false);
 const active = ctx.workspace.document.services.filter(s => !s.archived);
 const ready = Boolean(ctx.workspace.id && active.length && ctx.workspace.document.week.some(d => d.intervals.length));
 const load = useCallback((from: string, to: string, signal: AbortSignal) => ctx.api.call<CalendarRange>(`/v1/provider/calendar/range?from=${from}&to=${to}`, { signal, fresh: true }), [ctx.api]);
 async function reschedule(appointment: Appointment, destination: Selection) {
  setPendingMove({ appointment, destination }); setSaved('');
  const ok = await dragCommand.run(`/v1/provider/appointments/${appointment.id}/time`, { method: 'PATCH', version: appointment.version, body: { date: destination.date, start: destination.start } });
  if (ok) { setPendingMove(null); setSaved(`نوبت ${appointment.client_name} به ${dateLabel(destination.date)}، ساعت ${destination.start} جابجا شد.`); }
  return ok;
 }
 async function loadClients(cursor = '') {
  setClientsLoading(true); setError(null);
  try { const list = await ctx.api.call<ShopClients>('/v1/provider/clients?cursor=' + encodeURIComponent(cursor), { fresh: true }); setClients(old => ({ ...list, items: cursor ? [...old.items, ...list.items] : list.items })); }
  catch (e) { if (e instanceof Error) setError(e); } finally { setClientsLoading(false); }
 }
 function begin(s: Selection, mode: Editor = 'select', state: 'free' | 'closed' = 'free') {
  cmd.clear(); setError(null); setSaved(''); setSelectedState(state); setSelection(s.start && !s.end ? { ...s, end: clock(Math.min(1439, minute(s.start) + 30)) } : s); setService(active[0]?.id ?? ''); setClientID(''); setNewClient(false); setName(''); setPhone(''); setEditor(mode);
  if (mode === 'book') void loadClients();
 }
 useEffect(() => {
  if (deepLink.current) return; deepLink.current = true;
  const q = new URLSearchParams(window.location.search), requested = q.get('date');
  const d = requested && /^\d{4}-\d{2}-\d{2}$/.test(requested) && !Number.isNaN(Date.parse(requested)) ? requested : today(); setDate(d);
  if (q.get('book') === '1') { const start = q.get('start') ?? ''; begin({ date: d, start: /^([01]\d|2[0-3]):[0-5]\d$/.test(start) ? start : '', end: '' }, 'book'); }
  const id = q.get('appointment');
  if (id) void load(d, d, new AbortController().signal).then(r => { const a = r.days[0]?.appointments?.find(a => a.id === id); if (a) { setAppointment(a); setEditor('detail'); } else setSaved('این نوبت در این روز پیدا نشد؛ ممکن است زمانش تغییر کرده باشد.'); }).catch(e => setError(e));
 }, []); // eslint-disable-line react-hooks/exhaustive-deps
 async function done(message: string, workspaceChanged = false) {
  setEditor(null); setSaved(message); setRevision(n => n + 1); setDate(selection.date);
  if (workspaceChanged) try { ctx.setWorkspace(await ctx.api.call<Workspace>('/v1/provider/workspace', { fresh: true })); } catch (e) { if (e instanceof Error) setError(e); }
 }
 async function submit() {
  setError(null);
  if (editor === 'book') {
   const body: ManualBooking = { service_id: service, date: selection.date, start: selection.start, ...(selection.end ? { end: selection.end } : {}), ...(newClient ? { new_client: { name, phone } } : { client_id: clientID }) };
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
 const titles: Record<Editor, string> = { select: 'زمان انتخاب‌شده', book: 'نوبت دستی تازه', close: 'بستن زمان برای رزرو', open: 'بازکردن زمان برای رزرو', detail: 'جزئیات نوبت', move: 'جابجایی نوبت', cancel: 'لغو نوبت', progress: appointment?.status === 'confirmed' ? 'شروع خدمت' : 'پایان خدمت و ثبت دریافت' };
 return <>
  <div className="calendar-toolbar"><p>برنامه‌ات را ببین و با یک انتخاب، نوبت ثبت کن.</p><Button disabled={!ready || dragCommand.busy || dragCommand.unknown} onClick={() => begin({ date, start: '', end: '' }, 'book')}><Plus size={18}/>نوبت دستی</Button></div>
  {!ready ? <div className="setup-nudge"><Clock3/><p>برای نوبت‌گذاری، یک خدمت و ساعت کاری ذخیره کن.</p><Link href="/provider/setup/">تکمیل پروفایل</Link></div> : null}
  {saved ? <p role="status" className="saved-banner">{saved}</p> : null}
  {!editor ? <RequestState error={error}/> : null}
  <div className={'calendar-live ' + (live ? 'is-live' : '')}><i/>{live ? 'متصل؛ تغییرات نوبت‌ها خودکار نمایش داده می‌شوند' : 'تقویم هر ۳۰ ثانیه تازه می‌شود'}</div>
  <RequestState error={dragCommand.error}/>
  {dragCommand.unknown && pendingMove ? <Button disabled={dragCommand.busy} onClick={async () => { if (await reschedule(pendingMove.appointment, pendingMove.destination)) setRevision(n => n + 1); }}>بررسی نتیجهٔ جابجایی</Button> : null}
  {dragCommand.error && !dragCommand.unknown ? <Button variant="outline" onClick={() => { dragCommand.clear(); setPendingMove(null); setRevision(n => n + 1); }}>خواندن تقویم تازه</Button> : null}
  {ctx.workspace.id ? <Schedule date={date} onDateChange={setDate} load={load} revision={revision} management disabled={dragCommand.busy || dragCommand.unknown || cmd.busy || cmd.unknown} onReschedule={reschedule} onSelect={(s, state) => begin(s, 'select', state)} onAppointment={(a, d) => { cmd.clear(); setError(null); setAppointment(a); setSelection({ date: d, start: '', end: '' }); setEditor('detail'); }}/>:null}
  <p className="field-note"><Link className="text-action" href="/provider/hours/">ویرایش ساعت کاری و بازکردن روزهای بسته</Link></p>
  <Dialog open={editor !== null} onOpenChange={open => { if (!open && !frozen) setEditor(null); }}><DialogContent className="workspace-dialog"><DialogTitle className="dialog-title">{editor ? titles[editor] : ''}</DialogTitle><DialogDescription>{dateLabel(selection.date)}؛ ساعت‌ها به وقت تهران هستند.</DialogDescription>
   <RequestState error={cmd.error ?? error}/>
   {editor === 'select' ? <><p className="calendar-selection-question">{selectedState === 'closed' ? 'چه مقدار از این زمان بسته را برای رزرو باز کنیم؟' : 'مدت دلخواهت را انتخاب کن، بعد نوبت ثبت کن یا این زمان را ببند.'}</p><DurationPicker value={selection} onChange={setSelection}/><div className="calendar-choice">{selectedState === 'closed' ? <Button onClick={() => setEditor('open')}>بازکردن بازه</Button> : <><Button disabled={!ready || minute(selection.end) - minute(selection.start) > 480} onClick={() => { setEditor('book'); void loadClients(); }}>ثبت نوبت</Button><Button variant="outline" onClick={() => setEditor('close')}>بستن بازه</Button></>}</div></> : null}
   {editor === 'detail' && appointment ? <><div className="calendar-editor-summary"><strong>{appointment.client_name}</strong><span>{appointment.service_name}</span><span>{timeLabel(appointment.starts_at)} — {timeLabel(appointment.ends_at)}</span><span>{money(appointment.price_rial)}</span><span>{appointment.status === 'completed' ? 'انجام شده' : appointment.status === 'in_progress' ? 'در حال انجام' : 'پیش رو'}</span></div><div className="calendar-editor-actions">{appointment.status === 'confirmed' ? <><Button variant="outline" onClick={() => { setSelection({ date: selection.date, start: '', end: '' }); setEditor('move'); }}>جابجایی</Button><Button variant="outline" onClick={() => setEditor('cancel')}>لغو نوبت</Button></> : null}{['confirmed', 'in_progress'].includes(appointment.status) && selection.date <= today() ? <Button onClick={() => { setCollected('0'); setEditor('progress'); }}>{appointment.status === 'confirmed' ? 'شروع خدمت' : 'پایان خدمت'}</Button> : null}</div></> : null}
   {editor && !['select', 'detail'].includes(editor) ? <form onSubmit={e => { e.preventDefault(); void submit(); }}><fieldset disabled={frozen}>
    {['book', 'close', 'open', 'move'].includes(editor) ? <><DatePicker label={editor === 'move' ? 'تاریخ تازه' : 'تاریخ نوبت'} value={selection.date} min={today()} onChange={date => setSelection(s => ({ ...s, date }))} disabled={frozen}/>{editor === 'move' ? <TimePicker label="ساعت شروع" value={selection.start} onChange={start => setSelection(s => ({ ...s, start }))} disabled={frozen}/> : <DurationPicker value={selection} onChange={setSelection} disabled={frozen} maxDuration={editor === 'book' ? 480 : 1439}/>}</> : null}
    {editor === 'book' ? <><label>خدمت<select required value={service} onChange={e => setService(e.target.value)}>{active.map(s => <option key={s.id} value={s.id}>{s.name} — {s.duration_minutes} دقیقه</option>)}</select></label><small className="field-note">مدت انتخاب‌شده برای این نوبت ثبت می‌شود. قیمت همان قیمت خدمت است.</small><div className="calendar-contact-choice"><label><input type="radio" name="client-mode" checked={!newClient} onChange={() => setNewClient(false)}/>مشتری قبلی</label><label><input type="radio" name="client-mode" checked={newClient} onChange={() => setNewClient(true)}/>مشتری تازه</label></div>{newClient ? <><label>نام مشتری<input required maxLength={100} autoComplete="off" value={name} onChange={e => setName(e.target.value)}/></label><label>شمارهٔ موبایل مشتری<input required type="tel" dir="ltr" maxLength={16} autoComplete="off" placeholder="09xxxxxxxxx" value={phone} onChange={e => setPhone(e.target.value)}/></label><p className="field-note">فقط به دفتر مشتری‌های تو اضافه می‌شود؛ نیازی به حساب کاربری ندارد.</p></> : <><label>مشتری<select required value={clientID} onChange={e => setClientID(e.target.value)}><option value="">{clientsLoading ? 'در حال خواندن مشتری‌ها…' : 'انتخاب مشتری'}</option>{clients.items.filter(c => !c.archived).map(c => <option key={c.id} value={c.id}>{c.name} — {c.phone}</option>)}</select></label>{clients.next_cursor ? <button type="button" className="text-action" onClick={() => void loadClients(clients.next_cursor)}>بارگذاری مشتری‌های بیشتر</button> : null}{error ? <button type="button" className="text-action" onClick={() => void loadClients()}>خواندن دوبارهٔ مشتری‌ها</button> : null}</>}<p className="field-note">نوبت دستی پیامک یا پرداخت آنلاین ایجاد نمی‌کند.</p></> : null}
    {editor === 'open' ? <p>فقط همین بازه در این تاریخ برای رزرو باز می‌شود. برنامهٔ هفتگی و سایر روزها تغییر نمی‌کنند.</p> : null}
    {editor === 'close' ? <p>فقط همین تاریخ تغییر می‌کند. اگر نوبتی در این بازه باشد، زمان بسته نمی‌شود.</p> : null}
    {editor === 'cancel' ? <p>نوبت {appointment?.client_name} لغو و زمان آن آزاد می‌شود. این کار بازپرداخت بانکی انجام نمی‌دهد.</p> : null}
    {editor === 'progress' && appointment?.status === 'in_progress' ? <label>مبلغ دریافت‌شده (ریال)<input required inputMode="numeric" pattern="[0-9]+" maxLength={12} value={collected} onChange={e => setCollected(e.target.value)}/><small>فقط مبلغی که واقعاً خارج از برنامه دریافت کردی.</small></label> : null}
   </fieldset><Button type="submit" loading={cmd.busy} disabled={cmd.busy || (!cmd.unknown && ((['book', 'close', 'open', 'move'].includes(editor) && !selection.start) || (['book', 'close', 'open'].includes(editor) && !selection.end)))}>{cmd.busy ? 'در حال ذخیره…' : cmd.unknown ? 'بررسی نتیجهٔ همان درخواست' : editor === 'book' ? 'ثبت نوبت' : editor === 'open' ? 'تأیید بازکردن بازه' : editor === 'close' ? 'تأیید بستن بازه' : editor === 'move' ? 'ذخیرهٔ زمان تازه' : editor === 'cancel' ? 'تأیید لغو نوبت' : 'تأیید و ذخیره'}</Button>
   {cmd.error && !cmd.unknown ? <Button type="button" variant="outline" onClick={async () => { setEditor(null); setRevision(n => n + 1); try { ctx.setWorkspace(await ctx.api.call<Workspace>('/v1/provider/workspace', { fresh: true })); } catch (e) { if (e instanceof Error) setError(e); } }}>خواندن تقویم تازه</Button> : null}
   </form> : null}
  </DialogContent></Dialog>
 </>;
}
