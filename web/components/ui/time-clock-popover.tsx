"use client";
import { useId, useRef, useState, type CSSProperties, type PointerEvent } from 'react';
import * as Popover from 'radix-ui/popover';
import { Clock3, Keyboard, X } from 'lucide-react';
import type { TimePopoverProps } from './time-picker';
import { dialValue, parseClock } from '@/lib/time-clock';
import './time-clock.css';
const pad = (value: number) => String(value).padStart(2, '0');

export default function TimeClockPopover({ label, value, onChange, disabled = false, id, triggerRef, onClose }: TimePopoverProps) {
 const [draft, setDraft] = useState(value || '09:00'), [view, setView] = useState<'hours' | 'minutes'>('hours'), [typing, setTyping] = useState(false), [text, setText] = useState(value || '09:00');
 const [touched, setTouched] = useState(false);
 const help = useId();
 const hour = Number(draft.slice(0, 2)), minute = Number(draft.slice(3)), selected = view === 'hours' ? hour : minute;
 const dial = useRef<HTMLDivElement>(null), outside = useRef(false), typed = parseClock(text);
 const invalid = !typed && (touched || text.trim().length >= 4);
 function change(n: number) { const next = view === 'hours' ? pad(n) + ':' + pad(minute) : pad(hour) + ':' + pad(n); setDraft(next); setText(next); return next; }
 function choose(n: number) { const next = change(n); if (view === 'hours') setView('minutes'); else { onChange(next); onClose(true); } }
 function at(e: PointerEvent<HTMLDivElement>) { const rect = e.currentTarget.getBoundingClientRect(); return dialValue((e.clientX - rect.left - rect.width / 2) * 256 / rect.width, (e.clientY - rect.top - rect.height / 2) * 256 / rect.height, view); }
 const radius = view === 'hours' && (hour === 0 || hour > 12) ? 64 : 101, angle = (view === 'hours' ? hour % 12 * 30 : minute * 6) - 90;
 const numbers = view === 'hours' ? Array.from({ length: 24 }, (_, i) => i) : Array.from({ length: 12 }, (_, i) => i * 5);
 return <Popover.Root open onOpenChange={next=>{if(!next)onClose(!outside.current);}}><Popover.Anchor virtualRef={triggerRef}/><Popover.Portal><Popover.Content id={id} className="clock-popover" dir="rtl" aria-label={'انتخاب ' + label} sideOffset={8} collisionPadding={8} align="center" onInteractOutside={event=>{if(triggerRef.current?.contains(event.target as Node))event.preventDefault();else outside.current=true;}} onCloseAutoFocus={event=>event.preventDefault()} onOpenAutoFocus={e => { if (dial.current) { e.preventDefault(); dial.current.focus({ preventScroll: true }); } }}>
  <div className="clock-popover-heading"><span>{label}</span><small>۲۴ ساعته</small><Popover.Close aria-label="بستن ساعت"><X size={17}/></Popover.Close></div>
  <div className="clock-digital" dir="ltr"><button type="button" aria-label="انتخاب ساعت" aria-pressed={view === 'hours' && !typing} onClick={() => { setView('hours'); setTyping(false); }}>{pad(hour)}</button><span>:</span><button type="button" aria-label="انتخاب دقیقه" aria-pressed={view === 'minutes' && !typing} onClick={() => { setView('minutes'); setTyping(false); }}>{pad(minute)}</button></div>
  {typing ? <div className="clock-direct"><label>ساعت و دقیقه<input autoFocus aria-label="ورود مستقیم ساعت" aria-describedby={help} aria-invalid={invalid || undefined} inputMode="numeric" dir="ltr" placeholder="۱۴۳۰" maxLength={7} value={text}
   onChange={e => { e.stopPropagation(); setText(e.target.value); }} onBlur={() => setTouched(true)} onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); if (typed) { onChange(typed); onClose(true); } else setTouched(true); } }}/></label>
   <small id={help} className={invalid ? 'clock-input-error' : ''}>{invalid ? 'ساعت معتبر از ۰۰:۰۰ تا ۲۳:۵۹ است؛ مثلاً ۱۴۳۰.' : 'چهار رقم وارد کن؛ مثلاً ۱۴۳۰ برای ۱۴:۳۰.'}</small></div> : <><p className="clock-instruction">{view === 'hours' ? 'ساعت را انتخاب کن' : 'دقیقه را انتخاب کن'}</p><div className="clock-dial" ref={dial} role="radiogroup" tabIndex={0} aria-label={view === 'hours' ? 'ساعت از ۰۰ تا ۲۳' : 'دقیقه از ۰۰ تا ۵۹'} onPointerDown={e => { if (e.button !== 0 || e.pointerType === 'touch' || (e.target as HTMLElement).closest('button')) return; e.preventDefault(); e.currentTarget.setPointerCapture(e.pointerId); change(at(e)); }} onPointerMove={e => { if (e.currentTarget.hasPointerCapture(e.pointerId)) change(at(e)); }} onPointerUp={e => { if (e.currentTarget.hasPointerCapture(e.pointerId)) { e.currentTarget.releasePointerCapture(e.pointerId); choose(at(e)); } }} onKeyDown={e => { if (['ArrowUp', 'ArrowRight', 'ArrowDown', 'ArrowLeft'].includes(e.key)) { e.preventDefault(); const max = view === 'hours' ? 24 : 60; change((selected + (e.key === 'ArrowUp' || e.key === 'ArrowRight' ? 1 : -1) + max) % max); } else if ((e.key === 'Enter' || e.key === ' ') && e.target === e.currentTarget) { e.preventDefault(); choose(selected); } }}>
   <div className="clock-hand" style={{ width: radius / 2.56 + '%', transform: `rotate(${angle}deg)` }}/><i className="clock-center"/>
   {numbers.map(n => { const r = view === 'hours' && (n === 0 || n > 12) ? 64 : 101, a = (view === 'hours' ? n % 12 / 12 : n / 60) * 2 * Math.PI; return <button type="button" role="radio" aria-checked={n === selected} aria-label={(view === 'hours' ? 'ساعت ' : 'دقیقه ') + pad(n)} tabIndex={n === (view === 'minutes' ? Math.floor(selected / 5) * 5 : selected) ? 0 : -1} key={n} className={'clock-number ' + (r === 64 ? 'inner' : '')} style={{ left: 50 + Math.sin(a) * r / 2.56 + '%', top: 50 - Math.cos(a) * r / 2.56 + '%' } as CSSProperties} onClick={() => choose(n)}>{pad(n)}</button>; })}
   {view === 'minutes' && minute % 5 !== 0 ? <i className="clock-minute-dot" style={{ left: 50 + Math.sin(minute / 60 * Math.PI * 2) * 101 / 2.56 + '%', top: 50 - Math.cos(minute / 60 * Math.PI * 2) * 101 / 2.56 + '%' }}/> : null}
  </div></>}
  <div className="clock-footer"><button type="button" className="clock-keyboard" aria-label={typing ? 'انتخاب با صفحهٔ ساعت' : 'ورود مستقیم ساعت'} onClick={() => { setTyping(!typing); setText(typing ? draft : ''); setTouched(false); }}>{typing ? <Clock3 size={17} aria-hidden="true"/> : <Keyboard size={17} aria-hidden="true"/>}{typing ? 'صفحهٔ ساعت' : 'تایپ ساعت'}</button><span aria-live="polite">{typing ? null : view === 'hours' ? '۱ از ۲' : '۲ از ۲'}</span><button type="button" className="clock-confirm" disabled={disabled || (typing && !typed)} onClick={() => { onChange(typing ? typed! : draft); onClose(true); }}>تأیید ساعت</button></div>
 </Popover.Content></Popover.Portal></Popover.Root>;
}
