"use client";
import { useEffect, useRef, useState, type PointerEvent, type RefObject } from 'react';
import type { Appointment, CalendarDay } from '@/lib/api/contract';
import { clock, canMoveAppointment, type Selection } from './model';

const localTime = new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Tehran', hour: '2-digit', minute: '2-digit' });

type Drag = Selection & { appointment: Appointment; valid: boolean; saving: boolean };
type Gesture = { appointment: Appointment; sourceDate: string; x: number; y: number; offset: number; pointerID: number; active: boolean; element: HTMLElement };
export function useAppointmentDrag({ days, scroll, disabled, onDrop, onClick }: {
 days: Map<string, CalendarDay>; scroll: RefObject<HTMLDivElement | null>; disabled: boolean;
 onDrop?: (appointment: Appointment, destination: Selection) => Promise<boolean>;
 onClick?: (appointment: Appointment, date: string) => void;
}) {
 const [drag, setDrag] = useState<Drag | null>(null), [notice, setNotice] = useState('');
 const gesture = useRef<Gesture | null>(null), liveDrag = useRef<Drag | null>(null), timer = useRef<ReturnType<typeof setTimeout> | null>(null), suppressClick = useRef(false), mounted = useRef(true);
 const pointer = useRef({ x: 0, y: 0 }), frame = useRef(0);
 const data = useRef({ days, onDrop, onClick }); data.current = { days, onDrop, onClick };
 function update(value: Drag | null) { liveDrag.current = value; if (mounted.current) setDrag(value); }
 function stopTimer() { if (timer.current) clearTimeout(timer.current); timer.current = null; }
 function target() {
  const g = gesture.current; if (!g?.active) return;
  const column = document.elementFromPoint(pointer.current.x, pointer.current.y)?.closest<HTMLElement>('.schedule-column');
  const day = column?.dataset.date ? data.current.days.get(column.dataset.date) : null;
  if (!column || !day) { if (liveDrag.current?.valid) update({ ...liveDrag.current, valid: false }); return; }
  const duration = Math.round((Date.parse(g.appointment.ends_at) - Date.parse(g.appointment.starts_at)) / 60000);
  const start = Math.max(0, Math.min(1439 - duration, Math.round((pointer.current.y - column.getBoundingClientRect().top - g.offset) / 5) * 5)), end = start + duration;
  const next = { appointment: g.appointment, date: day.date, start: clock(start), end: clock(end), valid: canMoveAppointment(day, g.appointment, g.sourceDate, start, end), saving: false };
  if (next.date !== liveDrag.current?.date || next.start !== liveDrag.current?.start || next.valid !== liveDrag.current?.valid) update(next);
 }
 function autoScroll() {
  const current = gesture.current;
  if (!current?.active) return;
  const el = scroll.current;
  if (el && Math.hypot(pointer.current.x - current.x, pointer.current.y - current.y) >= 6) {
   const bounds = el.getBoundingClientRect(), { x, y } = pointer.current;
   if (x >= bounds.left && x <= bounds.right && y >= bounds.top && y <= bounds.bottom) {
    const vertical = y < bounds.top + 100 ? -7 : y > bounds.bottom - 40 ? 7 : 0;
    const horizontal = x < bounds.left + 28 ? -7 : x > bounds.right - 28 ? 7 : 0;
    if (vertical || horizontal) { el.scrollBy(horizontal, vertical); target(); }
   }
  }
  frame.current = requestAnimationFrame(autoScroll);
 }
 function activate() { const g = gesture.current; if (!g) return; g.active = true; suppressClick.current = true; setNotice('نوبت را روی یک زمان آزاد رها کن.'); target(); frame.current = requestAnimationFrame(autoScroll); }
 function cancel() { stopTimer(); cancelAnimationFrame(frame.current); gesture.current = null; update(null); }
 useEffect(() => { mounted.current = true; liveDrag.current = null; setDrag(null); const escape = (e: KeyboardEvent) => { if (e.key === 'Escape' && gesture.current) { cancel(); setNotice('جابجایی انجام نشد.'); } }; window.addEventListener('keydown', escape); return () => { mounted.current = false; stopTimer(); cancelAnimationFrame(frame.current); gesture.current = null; window.removeEventListener('keydown', escape); }; }, []);
 function handlers(appointment: Appointment, sourceDate: string) {
  return {
   onPointerDown(e: PointerEvent<HTMLButtonElement>) {
    if (disabled || liveDrag.current?.saving || e.button !== 0 || !onDrop || appointment.status !== 'confirmed') return;
    if (e.pointerType === 'touch' && !(e.target instanceof Element && e.target.closest('.schedule-drag-handle'))) return;
    suppressClick.current = false; pointer.current = { x: e.clientX, y: e.clientY };
    gesture.current = { appointment, sourceDate, x: e.clientX, y: e.clientY, offset: e.clientY - e.currentTarget.getBoundingClientRect().top, pointerID: e.pointerId, active: false, element: e.currentTarget };
    e.currentTarget.setPointerCapture(e.pointerId);
    if (e.pointerType === 'touch') timer.current = setTimeout(activate, 350);
   },
   onPointerMove(e: PointerEvent<HTMLButtonElement>) {
    const g = gesture.current; if (!g) return; pointer.current = { x: e.clientX, y: e.clientY };
    const distance = Math.hypot(e.clientX - g.x, e.clientY - g.y);
    if (!g.active && distance >= 6) { if (e.pointerType === 'touch') { stopTimer(); return; } activate(); }
    if (g.active) { e.preventDefault(); target(); }
   },
   async onPointerUp() {
    stopTimer(); cancelAnimationFrame(frame.current); const g = gesture.current, destination = liveDrag.current; gesture.current = null;
    if (!g?.active) return;
    if (!destination?.valid) { update(null); setNotice('این زمان آزاد نیست؛ نوبت در جای قبلی ماند.'); return; }
    if (destination.date === g.sourceDate && destination.start === localTime.format(new Date(appointment.starts_at))) { update(null); setNotice('زمان نوبت تغییر نکرد.'); return; }
    update({ ...destination, saving: true }); setNotice('در حال ذخیرهٔ زمان تازه…');
    try { const ok = await data.current.onDrop?.(appointment, destination); if (mounted.current) setNotice(ok ? 'زمان تازه ذخیره شد.' : 'جابجایی تأیید نشد؛ پیام بالای تقویم را بررسی کن.'); }
    catch { if (mounted.current) setNotice('نتیجهٔ جابجایی روشن نیست؛ تقویم را دوباره بررسی کن.'); }
    finally { update(null); }
   },
   onPointerCancel() { if (!liveDrag.current?.saving) cancel(); },
   onClick() { if (suppressClick.current) { suppressClick.current = false; return; } if (!disabled) data.current.onClick?.(appointment, sourceDate); },
   onContextMenu(e: React.MouseEvent<HTMLButtonElement>) { e.preventDefault(); if (!gesture.current?.active && !disabled) data.current.onClick?.(appointment, sourceDate); },
  };
 }
 return { drag, notice, handlers, interacting: gesture };
}
