"use client";
import { LoadingPanel } from "@/components/ui/loading";
import '@/components/ui/setup-controls.css';
import { useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { Clock3 } from 'lucide-react';
export const ChoiceSelect = dynamic(() => import('./choice-select'), { loading: () => <LoadingPanel label="در حال آماده‌سازی گزینه‌ها…" size="sm" minHeight={44}/> });
const TimeClockPopover = dynamic(() => import('./time-clock-popover'), { ssr: false, loading: () => <div className="clock-loading-panel"><LoadingPanel label="در حال آماده‌کردن ساعت…" size="sm" minHeight={80}/></div> });
export type TimePickerProps = { label: string; value: string; onChange: (value: string) => void; disabled?: boolean };
export function TimePicker(props: TimePickerProps) {
 const [open, setOpen] = useState(false);
 const trigger = useRef<HTMLButtonElement>(null);
 // Keep the trigger/focus anchor mounted while the heavy dial loads. Replacing
 // a focused trigger can dismiss a nested popover, especially on a second open.
 return <div className="time-field"><span className="control-label">{props.label}</span>
  <button ref={trigger} type="button" aria-haspopup="dialog" aria-expanded={open} onClick={() => setOpen(value => !value)} className="clock-trigger" aria-label={props.label} disabled={props.disabled}><Clock3 size={18}/><bdi>{props.value || 'انتخاب ساعت'}</bdi></button>
  {open ? <TimeClockPopover {...props} triggerRef={trigger} onClose={() => setOpen(false)}/> : null}
 </div>;
}
