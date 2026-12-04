"use client";
import { LoadingPanel } from '@/components/ui/loading';
import './setup-controls.css';
import { useEffect, useId, useRef, useState, type RefObject } from 'react';
import dynamic from 'next/dynamic';
import { Clock3 } from 'lucide-react';
import { preparePicker, useDeferredPicker } from './deferred-picker';

export const ChoiceSelect = dynamic(() => import('./choice-select'), { loading: () => <LoadingPanel label="در حال آماده‌سازی گزینه‌ها…" size="sm" minHeight={44}/> });
export type TimePickerProps = { label: string; value: string; onChange: (value: string) => void; disabled?: boolean };
export type TimePopoverProps = TimePickerProps & { id: string; triggerRef: RefObject<HTMLButtonElement | null>; onClose:(focus?:boolean) => void };
const prepareClock = preparePicker<TimePopoverProps>(() => import('./time-clock-popover'));

export function TimePicker(props: TimePickerProps) {
 const [open, setOpen] = useState(false);
 const triggerRef = useRef<HTMLButtonElement>(null), id = useId();
 const { Body, failed, warm } = useDeferredPicker(prepareClock, open && !props.disabled);
 function close(restore = false) {setOpen(false);if(restore)triggerRef.current?.focus({preventScroll:true});}
 useEffect(() => {
  if(!open||Body)return;
  const key=(event:KeyboardEvent)=>{if(event.key==='Escape'){event.preventDefault();event.stopPropagation();close(true);}};
  const pointer=(event:PointerEvent)=>{if(!triggerRef.current?.contains(event.target as Node))close();};
  document.addEventListener('keydown',key,true);document.addEventListener('pointerdown',pointer,true);
  return()=>{document.removeEventListener('keydown',key,true);document.removeEventListener('pointerdown',pointer,true);};
 },[open,Body]);
 return <div className="time-field"><span className="control-label">{props.label}</span>
  <button ref={triggerRef} type="button" className="clock-trigger" aria-label={props.label} disabled={props.disabled} aria-haspopup="dialog"
   aria-expanded={open && !props.disabled} aria-controls={open && Body ? id : undefined} aria-busy={open && !Body && !failed || undefined}
   onFocus={warm} onPointerEnter={warm} onClick={() => setOpen(v=>!v)}><Clock3 size={18} aria-hidden="true"/><bdi>{props.value || 'انتخاب ساعت'}</bdi></button>
  {!props.disabled && open && Body ? <Body {...props} triggerRef={triggerRef} id={id} onClose={close}/> : null}
  {open && !props.disabled && !Body ? <span className="picker-feedback" role={failed ? 'alert' : 'status'}>{failed ? 'ساعت باز نشد. دوباره روی ساعت بزن.' : 'در حال آماده‌کردن ساعت…'}</span> : null}
 </div>;
}
