"use client";
import './setup-controls.css';
import { useEffect, useId, useRef, useState, type RefObject } from 'react';
import { CalendarDays } from 'lucide-react';
import { dateLabel } from '@/lib/format';
import { isDateKey } from '@/lib/persian-date';
import { preparePicker, useDeferredPicker } from './deferred-picker';

type Props = { label: string; value: string; onChange: (value: string) => void; min?: string; max?: string; disabled?: boolean };
export type DatePopoverProps = Omit<Props, 'min' | 'max'> & { min: string; max: string; id: string; triggerRef: RefObject<HTMLButtonElement | null>; onClose: (focus?: boolean) => void };
const prepareDate = preparePicker<DatePopoverProps>(() => import('./date-picker-popover'));

export function DatePicker({ label, value, onChange, min = '2020-01-01', max = '2100-12-31', disabled = false }: Props) {
 const [open, setOpen] = useState(false);
 const triggerRef = useRef<HTMLButtonElement>(null), id = useId();
 const display = isDateKey(value) ? dateLabel(value) : 'انتخاب تاریخ شمسی';
 const blocked = disabled || !isDateKey(min) || !isDateKey(max) || min > max;
 const { Body, failed, warm } = useDeferredPicker(prepareDate, open && !blocked);
 function close(restore = false) { setOpen(false); if (restore) triggerRef.current?.focus({ preventScroll:true }); }
 useEffect(() => {
  if (!open || Body) return;
  const closeFromKey = (event: KeyboardEvent) => {if(event.key==='Escape'){event.preventDefault();event.stopPropagation();close(true);}};
  const closeFromPointer = (event: PointerEvent) => {if(!triggerRef.current?.contains(event.target as Node))close();};
  document.addEventListener('keydown',closeFromKey,true);document.addEventListener('pointerdown',closeFromPointer,true);
  return () => {document.removeEventListener('keydown',closeFromKey,true);document.removeEventListener('pointerdown',closeFromPointer,true);};
 }, [open,Body]);
 return <div className="date-field">
  <span className="control-label">{label}</span>
  <button ref={triggerRef} className="date-trigger" type="button" disabled={blocked} aria-label={label+' '+display} aria-haspopup="dialog"
   aria-expanded={open && !blocked} aria-controls={open && Body ? id : undefined} aria-busy={open && !Body && !failed || undefined}
   onFocus={warm} onPointerEnter={warm} onClick={() => setOpen(v => !v)}>
    <CalendarDays size={19} aria-hidden="true"/><span>{display}</span>
  </button>
  {!blocked && open && Body ? <Body id={id} label={label} value={value} min={min} max={max} onChange={onChange} triggerRef={triggerRef} onClose={close}/> : null}
  {open && !blocked && !Body ? <span className="picker-feedback" role={failed ? 'alert' : 'status'}>{failed ? 'تقویم باز نشد. دوباره روی تاریخ بزن.' : 'در حال آماده‌کردن تقویم…'}</span> : null}
 </div>;
}
