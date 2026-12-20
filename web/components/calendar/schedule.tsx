"use client";

import { useEffect, useMemo, useRef, useState, useSyncExternalStore, type CSSProperties, type PointerEvent } from 'react';
import { ChevronLeft, ChevronRight, Circle, LockKeyhole, CalendarCheck, Moon, RefreshCw, GripVertical } from 'lucide-react';
import type { Appointment, CalendarDay, CalendarRange } from '@/lib/api/contract';
import { dateLabel, today } from '@/lib/format';
import { DatePicker } from '@/components/ui/date-picker';
import { RequestState } from '@/components/ui/request-state';
import { addDays, canSelect, clock, dateObject, minute, nextMonth, visibleDates, type CalendarView, type Selection } from './model';
import './schedule.css';
import { useAppointmentDrag } from './use-appointment-drag';
import { Agenda } from './agenda';

export const stateLabels = { free: 'آزاد', closed: 'بسته', locked: 'قفل موقت', booked: 'رزروشده' };
const stateIcons = { free: Circle, closed: Moon, locked: LockKeyhole, booked: CalendarCheck };
const dayNumber = new Intl.DateTimeFormat('fa-IR', { day: 'numeric', timeZone: 'UTC' });
const weekday = new Intl.DateTimeFormat('fa-IR', { weekday: 'short', timeZone: 'UTC' });
const monthLabel = new Intl.DateTimeFormat('fa-IR', { month: 'long', year: 'numeric', timeZone: 'UTC' });
const standardViews = ['day', 'week', 'month'] as const;
const providerViews = ['day', 'agenda', 'week', 'month'] as const;
const compactQuery = '(max-width: 760px)';
const compactSnapshot = () => window.matchMedia(compactQuery).matches;
const desktopSnapshot = () => false;
function subscribeCompact(change: () => void) {
 const media = window.matchMedia(compactQuery);
 media.addEventListener('change', change);
 return () => media.removeEventListener('change', change);
}
const shortDays = ['ش', 'ی', 'د', 'س', 'چ', 'پ', 'ج'];
const viewLabels = { day: 'روز', agenda: 'فهرست', week: 'هفته', month: 'ماه' };
const localClock = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Tehran' });
type Props = {
 date: string; onDateChange: (date: string) => void;
 load: (from: string, to: string, signal: AbortSignal) => Promise<CalendarRange>;
 revision?: number; onSelect?: (selection: Selection, state: 'free' | 'closed') => void;
 onAppointment?: (appointment: Appointment, date: string) => void;
 initialView?: CalendarView; management?: boolean; disabled?: boolean;
 onReschedule?: (appointment: Appointment, destination: Selection) => Promise<boolean>;
};

/** Presentation and selection are shared; callers own fetching and all mutations. */
export function Schedule({ date, onDateChange, load, revision = 0, onSelect, onAppointment, initialView = 'day', management = false, disabled = false, onReschedule }: Props) {
 const [view, setView] = useState<CalendarView | 'agenda'>(initialView);
 const [snapshot, setSnapshot] = useState<{ key: string; data: CalendarRange } | null>(null);
 const [read, setRead] = useState<{ key: string; pending: boolean; error?: Error }>({ key: '', pending: true });
 const [refresh, setRefresh] = useState(0);
 const [selection, setSelection] = useState<Selection | null>(null);
 const [hover, setHover] = useState<(Selection & { state: 'free' | 'closed' }) | null>(null);
 const hoverRef = useRef<typeof hover>(null);
 const scrolledRange = useRef(''), readEpoch = useRef(0);
 const [now, setNow] = useState(() => new Date());
 const scroll = useRef<HTMLDivElement>(null), drag = useRef<{ date: string; anchor: number; moved: boolean; state: 'free' | 'closed' } | null>(null), suppressClick = useRef(false);
 const dates = useMemo(() => visibleDates(date, view === 'agenda' ? 'day' : view), [date, view]);
 const from = dates[0], to = dates[dates.length - 1], rangeKey = from + ':' + to;
 // Only an exact-range response belongs under the currently selected date.
 // Keep a same-range snapshot during refresh, never expose old dates as new.
 const data = snapshot?.key === rangeKey ? snapshot.data : null;
 const loading = read.key !== rangeKey || read.pending;
 const error = read.key === rangeKey ? read.error : undefined;
 const inactive = disabled || !data || loading || Boolean(error);
 const narrow = useSyncExternalStore(subscribeCompact, compactSnapshot, desktopSnapshot);
 const compactWeek = management && view === 'week' && narrow;
 // Keep the entire week loaded: choosing a day is instant and does not refetch.
 const timelineDates = useMemo(() => compactWeek ? [date] : dates, [compactWeek, date, dates]);
 const scrollDay = compactWeek ? date : '';
 useEffect(() => {
  if (!scrollDay) return;
  setSelection(null);
  setHover(null);
  hoverRef.current = null;
  drag.current = null;
 }, [scrollDay]);
 useEffect(() => {
  const controller = new AbortController(); readEpoch.current += 1;
  setRead({ key: rangeKey, pending: true });
  setSelection(null); setHover(null); hoverRef.current = null;
  void load(from, to, controller.signal).then(result => {
   if (controller.signal.aborted) return;
   setSnapshot({ key: rangeKey, data: result }); setRead({ key: rangeKey, pending: false });
  }).catch(reason => {
   if (controller.signal.aborted) return;
   const error = reason instanceof Error && reason.name !== 'AbortError' ? reason : new Error('تقویم خوانده نشد. دوباره تلاش کن.');
   setRead({ key: rangeKey, pending: false, error });
  });
  return () => { controller.abort(); readEpoch.current += 1; };
 }, [from, to, rangeKey, load, revision, refresh]);
 useEffect(() => { const update = () => { if (!document.hidden && !drag.current && !appointmentDrag.interacting.current) { setRefresh(n => n + 1); setNow(new Date()); } }; const timer = setInterval(update, 30000); document.addEventListener('visibilitychange', update); return () => { clearInterval(timer); document.removeEventListener('visibilitychange', update); }; }, []);
 useEffect(() => {
  if (view === 'agenda' || view === 'month') { scrolledRange.current = ''; return; }
  const key = from + to + view + scrollDay;
  if (!scroll.current || !data || loading || scrolledRange.current === key) return;
  scrolledRange.current = key;
  const first = data.days.filter(d => !scrollDay || d.date === scrollDay).flatMap(d => d.spans.filter(s => s.state !== 'closed').map(s => minute(s.start)));
  scroll.current.scrollTop = Math.max(0, (first.length ? Math.min(...first) : 480) - 45);
 }, [data, loading, view, from, to, scrollDay]);
 const byDate = useMemo(() => new Map(data?.days.map(d => [d.date, d]) ?? []), [data]);
 const appointmentDrag = useAppointmentDrag({ days: byDate, scroll, disabled: inactive, onClick: onAppointment, onDrop: onReschedule ? async (appointment, destination) => {
  const epoch = readEpoch.current;
  const ok = await onReschedule(appointment, destination);
  if (ok) {
   try { const updated = await load(from, to, new AbortController().signal); if (epoch === readEpoch.current) {setSnapshot({ key: rangeKey, data: updated });setRead({ key: rangeKey, pending: false });} }
   catch (e) { if (epoch === readEpoch.current) setRead({ key: rangeKey, pending: false, error: e instanceof Error && e.name !== 'AbortError' ? e : new Error('تقویم را دوباره بخوان.') }); }
  }
  return ok;
 } : undefined });
 const navigate = (direction: number) => onDateChange(view === 'month' ? nextMonth(date, direction) : addDays(date, direction * (view === 'week' ? 7 : 1)));
 function point(e: { currentTarget: HTMLElement; clientY: number }) { const column = e.currentTarget.closest('.schedule-column')!; return Math.max(0, Math.min(1435, Math.floor((e.clientY - column.getBoundingClientRect().top) / 5) * 5)); }
 function preview(day: CalendarDay, start: number, state: 'free' | 'closed') {
  const span = day.spans.find(s => s.state === state && minute(s.start) <= start && minute(s.end) > start);
  if (!span) return null;
  const end = Math.min(1439, minute(span.end), start + 30);
  if (end <= start || (state === 'closed' && new Date(day.date + 'T' + clock(start) + ':00+03:30').getTime() <= Date.now())) return null;
  return { date: day.date, start: clock(start), end: clock(end), state };
 }
 function highlight(value: typeof hover) {
  if (value?.date === hoverRef.current?.date && value?.start === hoverRef.current?.start && value?.end === hoverRef.current?.end && value?.state === hoverRef.current?.state) return;
  hoverRef.current = value; setHover(value);
 }
 function begin(e: PointerEvent<HTMLButtonElement>, day: CalendarDay, state: 'free' | 'closed') {
  if (inactive || appointmentDrag.drag || !onSelect || e.button !== 0 || e.pointerType === 'touch') return;
  const anchor = point(e); if (!canSelect(day, anchor, anchor + 5, state) || !preview(day, anchor, state)) return;
  drag.current = { date: day.date, anchor, moved: false, state }; e.currentTarget.setPointerCapture(e.pointerId);
 }
 function move(e: PointerEvent<HTMLButtonElement>, day: CalendarDay, state: 'free' | 'closed') {
  if (e.pointerType === 'touch') return;
  if (inactive || appointmentDrag.drag) { highlight(null); return; }
  const current = point(e), d = drag.current;
  if (!d) { highlight(preview(day, current, state)); return; }
  if (Math.abs(current - d.anchor) < 5) return;
  const start = Math.min(current, d.anchor), end = Math.max(current, d.anchor) + 5;
  if (canSelect(day, start, end, state) && preview(day, start, state)) { d.moved = true; highlight(null); setSelection({ date: day.date, start: clock(start), end: clock(Math.min(end, 1439)) }); }
 }
 function finish() { const d = drag.current; drag.current = null; if (d?.moved && selection) { suppressClick.current = true; onSelect?.(selection, d.state); setSelection(null); highlight(null); } }
 return <section className={'schedule schedule-view-' + view} aria-label={management ? 'تقویم مدیریت نوبت‌ها' : 'تقویم زمان‌های آزاد'}>
  <div className="schedule-toolbar"><div className="schedule-navigation"><button type="button" aria-label="بازهٔ قبلی" onClick={() => navigate(-1)}><ChevronRight size={18}/></button><button type="button" className="schedule-today" onClick={() => onDateChange(today())}>امروز</button><button type="button" aria-label="بازهٔ بعدی" onClick={() => navigate(1)}><ChevronLeft size={18}/></button><strong aria-live="polite">{monthLabel.format(dateObject(date))}</strong></div><div className="schedule-views" role="group" aria-label="نمای تقویم">{(management ? providerViews : standardViews).map(v => <button type="button" key={v} aria-pressed={view === v} onClick={() => setView(v)}>{viewLabels[v]}</button>)}</div></div>
  <div className="schedule-subbar"><DatePicker label="انتخاب تاریخ تقویم" value={date} onChange={onDateChange}/><button type="button" className="schedule-refresh" aria-label="به‌روزرسانی تقویم" disabled={loading} onClick={() => setRefresh(n => n + 1)}><RefreshCw size={16}/></button><span>به وقت تهران</span></div>
  {view !== 'agenda' ? <div className="schedule-legend">{(Object.keys(stateLabels) as Array<keyof typeof stateLabels>).map(state => { const Icon = stateIcons[state]; return <span key={state} className={'schedule-key ' + state}><Icon size={13}/>{stateLabels[state]}</span>; })}</div> : null}
  {compactWeek ? <div className="schedule-week-strip" role="group" aria-label="روزهای هفته">
   {dates.map((d, index) => {
    const count = byDate.get(d)?.appointments?.length ?? 0;
    const isToday = d === today();
    return <button key={d} type="button" className="schedule-week-day" aria-label={dateLabel(d) + (count ? '، ' + count.toLocaleString('fa-IR') + ' نوبت' : '')} aria-current={isToday ? 'date' : undefined}
     aria-pressed={d === date} aria-controls={data ? 'schedule-week-timeline' : undefined} onClick={() => onDateChange(d)}
     onKeyDown={event => {
      const next = event.key === 'ArrowLeft' ? index + 1 : event.key === 'ArrowRight' ? index - 1 : event.key === 'Home' ? 0 : event.key === 'End' ? dates.length - 1 : -1;
      if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return;
      event.preventDefault();
      if (!dates[next]) return;
      event.currentTarget.parentElement?.querySelectorAll<HTMLButtonElement>('button')[next]?.focus();
      onDateChange(dates[next]);
     }}>
     <span aria-hidden="true">{shortDays[index]}</span><b aria-hidden="true">{dayNumber.format(dateObject(d))}</b>{count ? <i aria-hidden="true"/> : null}
    </button>;
   })}
  </div> : null}
  <RequestState error={error} retry={() => setRefresh(n => n + 1)}/>
  {error && data ? <span className="sr-only">تقویم نمایش داده شده از آخرین خواندن است؛ برای ویرایش ابتدا دوباره تلاش کن.</span> : null}
  {loading && !data ? <div className="schedule-loading" role="status">در حال خواندن تقویم…<div/><div/><div/></div> : data ? view === 'agenda' ? <Agenda now={now} onSelect={management ? onSelect : undefined} date={date} day={byDate.get(date)} disabled={inactive} onAppointment={onAppointment} onShowDay={() => setView('day')}/> : view === 'month' ? <div className="schedule-month" role="group" aria-label="نمای ماه" aria-busy={loading || undefined}>{['ش', 'ی', 'د', 'س', 'چ', 'پ', 'ج'].map((d, i) => <b key={i} className="schedule-weekday">{d}</b>)}{dates.map(d => { const day = byDate.get(d); const free = day?.spans.filter(s => s.state === 'free').reduce((n, s) => n + minute(s.end) - minute(s.start), 0) ?? 0; return <button type="button" key={d} className={'schedule-month-day ' + (d === today() ? 'is-today ' : '') + (monthLabel.format(dateObject(d)) !== monthLabel.format(dateObject(date)) ? 'outside' : '')} onClick={() => { onDateChange(d); setView('day'); }} aria-label={`${dateLabel(d)}، ${free ? `${Math.floor(free / 60)} ساعت و ${free % 60} دقیقه آزاد` : 'بدون وقت آزاد'}`}><b>{dayNumber.format(dateObject(d))}</b><span className="schedule-month-bars">{(['free', 'booked', 'locked'] as const).map(state => day?.spans.some(s => s.state === state) ? <i key={state} className={state}/> : null)}</span><small>{free ? `${Math.floor(free / 60).toLocaleString('fa-IR')}:${String(free % 60).padStart(2, '0')} آزاد` : day?.spans.some(s => s.state === 'booked' || s.state === 'locked') ? 'تکمیل' : 'بسته'}</small></button>; })}</div> : <div className="schedule-scroll" aria-busy={loading || undefined} ref={scroll} id={compactWeek ? "schedule-week-timeline" : undefined} tabIndex={0} aria-label={compactWeek ? 'جدول ساعت‌های ' + dateLabel(date) : "جدول ساعت‌ها؛ برای دیدن همهٔ ساعت‌ها پیمایش کن"}><div className="schedule-grid" style={{ '--days': timelineDates.length } as CSSProperties}>
   <div className="schedule-corner"/>{compactWeek ? <div className="schedule-column-heading schedule-selected-heading">{dateLabel(date)}</div> : timelineDates.map(d => <button type="button" key={d} className={'schedule-column-heading ' + (d === today() ? 'is-today' : '')} onClick={() => { onDateChange(d); setView('day'); }}><span>{weekday.format(dateObject(d))}</span><b>{dayNumber.format(dateObject(d))}</b></button>)}
   <div className="schedule-hours">{Array.from({ length: 24 }, (_, h) => <span key={h} style={{ top: h * 60 }}>{clock(h * 60)}</span>)}</div>
   {timelineDates.map(d => { const day = byDate.get(d); return <div key={d} className="schedule-column" data-date={d} aria-label={dateLabel(d)}>
    {day?.spans.map(s => {
     const start = minute(s.start), end = minute(s.end), Icon = stateIcons[s.state];
     const earliest = d === today() && s.state === 'closed' ? Math.max(start, (Math.floor(minute(localClock.format(now)) / 5) + 1) * 5) : start;
     const editable = s.state === 'free' || (management && s.state === 'closed' && d >= today() && d <= addDays(today(), 180) && earliest < end);
     if (!editable || !onSelect || (s.state !== 'free' && s.state !== 'closed')) return <div key={s.start} className={'schedule-span ' + s.state} style={{ top: start, height: end - start }} title={`${stateLabels[s.state]} ${s.start}–${s.end}`}><span>{end - start >= 25 ? <><Icon size={12}/>{stateLabels[s.state]}</> : null}</span></div>;
     const state = s.state;
     return <button type="button" key={s.start} disabled={inactive || Boolean(appointmentDrag.drag)} className={'schedule-span schedule-selectable ' + state} style={{ top: start, height: end - start }} aria-label={`${dateLabel(d)}، ${stateLabels[state]} ${s.start} تا ${s.end}${state === 'closed' ? '؛ انتخاب برای بازکردن' : ''}`}
      onPointerDown={e => begin(e, day, state)} onPointerMove={e => move(e, day, state)} onPointerUp={finish} onPointerLeave={() => { if (!drag.current) highlight(null); }}
      onPointerCancel={() => { drag.current = null; setSelection(null); highlight(null); }}
      onFocus={() => highlight(preview(day, earliest, state))} onBlur={() => { if (!drag.current) highlight(null); }}
      onKeyDown={e => { if (['ArrowUp', 'ArrowDown'].includes(e.key)) { e.preventDefault(); const at = minute(hoverRef.current?.date === d ? hoverRef.current.start : s.start) + (e.key === 'ArrowDown' ? 5 : -5); highlight(preview(day, Math.max(earliest, Math.min(end - 5, at)), state)); } }}
      onClick={e => { if (suppressClick.current) { suppressClick.current = false; return; } const at = e.detail ? Math.min(end - 5, Math.max(earliest, point(e))) : hoverRef.current?.date === d && hoverRef.current.state === state ? minute(hoverRef.current.start) : earliest; const value = preview(day, at, state); if (value) { onSelect(value, state); highlight(null); } }}><span>{end - start >= 25 ? <><Icon size={12}/>{stateLabels[state]}</> : null}</span></button>;
    })}

    {day?.appointments?.map(a => { const start = minute(localClock.format(new Date(a.starts_at))), end = minute(localClock.format(new Date(a.ends_at))), dragging = appointmentDrag.drag?.appointment.id === a.id; return <button type="button" key={a.id} id={'appointment-' + a.id} className={'schedule-appointment ' + (onReschedule && a.status === 'confirmed' ? 'is-draggable ' : '') + (dragging ? 'is-dragging' : '')} style={{ top: start, height: Math.max(20, end - start) }} aria-disabled={inactive} {...appointmentDrag.handlers(a, d)} aria-label={`${a.client_name}، ${a.service_name}، ${clock(start)}`}>{onReschedule && a.status === 'confirmed' ? <span className="schedule-drag-handle" aria-hidden="true"><GripVertical size={16}/></span> : null}<strong>{a.client_name}</strong>{end - start >= 45 ? <small>{a.service_name}</small> : null}{end - start >= 60 ? <bdi>{clock(start)} – {clock(end)}</bdi> : null}</button>; })}
    {appointmentDrag.drag?.date === d ? <div className={'schedule-drag-preview ' + (appointmentDrag.drag.valid ? 'valid' : 'invalid')} style={{ top: minute(appointmentDrag.drag.start), height: minute(appointmentDrag.drag.end) - minute(appointmentDrag.drag.start) }}><strong>{appointmentDrag.drag.appointment.client_name}</strong><bdi>{appointmentDrag.drag.start} – {appointmentDrag.drag.end}</bdi><small>{appointmentDrag.drag.saving ? 'در حال ذخیره…' : appointmentDrag.drag.valid ? 'رها کن تا جابجا شود' : 'این زمان آزاد نیست'}</small></div> : null}

    {hover?.date === d && !selection && !appointmentDrag.drag ? <div className={'schedule-preview ' + hover.state} data-start={hover.start} data-end={hover.end} style={{ top: minute(hover.start), height: minute(hover.end) - minute(hover.start) }}><span className="schedule-preview-label"><bdi>{hover.start} – {hover.end}</bdi><small>{hover.state === 'closed' ? 'بازکردن' : `${(minute(hover.end) - minute(hover.start)).toLocaleString('fa-IR')} دقیقه`}</small></span></div> : null}
    {selection?.date === d ? <div className="schedule-selection" style={{ top: minute(selection.start), height: minute(selection.end) - minute(selection.start) }}><span className="schedule-preview-label"><bdi>{selection.start} – {selection.end}</bdi><small>{(minute(selection.end) - minute(selection.start)).toLocaleString('fa-IR')} دقیقه</small></span></div> : null}

    {d === today() ? <div className="schedule-now" style={{ top: minute(localClock.format(now)) }}><i/></div> : null}
   </div>; })}
  </div></div> : null}
  <p className="sr-only" role="status">{appointmentDrag.notice}</p>
  <details className="schedule-guide"><summary>راهنمای تقویم</summary><p className="schedule-help">{view === 'month' ? 'برای دیدن ساعت‌ها، یک روز را انتخاب کن.' : view === 'agenda' ? 'روی هر نوبت بزن تا جزئیات باز شود؛ برای انتخاب زمان آزاد به نمای روز برو.' : management ? 'زمان آزاد یا بسته را انتخاب کن؛ مدت پیش‌فرض ۳۰ دقیقه است و قبل از ثبت قابل تغییر است.' : 'روی زمان آزاد بزن و خدمات دلخواهت را انتخاب کن.'} {management && (view === 'day' || view === 'week') ? <span>برای جابه‌جایی، نوبت را روی زمان آزاد بکش؛ در موبایل دستگیرهٔ کنار نوبت را نگه دار. با زدن روی نوبت هم می‌توانی زمان را ویرایش کنی.</span> : null}<span>قفل موقت: در انتظار تأیید رزرو</span></p></details>
 </section>;
}
