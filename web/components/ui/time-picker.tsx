"use client";
import '@/components/ui/setup-controls.css';
import { useState } from 'react';
import dynamic from 'next/dynamic';
import { Clock3 } from 'lucide-react';
export const ChoiceSelect = dynamic(() => import('./choice-select'), { loading: () => <span className="choice-trigger" role="status">…</span> });
const TimeClockPopover = dynamic(() => import('./time-clock-popover'), { ssr: false, loading: () => <p role="status">در حال آماده‌کردن ساعت…</p> });
export type TimePickerProps = { label: string; value: string; onChange: (value: string) => void; disabled?: boolean };
export function TimePicker(props: TimePickerProps) {
 const [activated, setActivated] = useState(false);
 if (activated) return <TimeClockPopover {...props}/>;
 return <div className="time-field"><span className="control-label">{props.label}</span><button type="button" className="clock-trigger" aria-label={props.label} aria-haspopup="dialog" aria-expanded={false} disabled={props.disabled} onClick={() => setActivated(true)}><Clock3 size={18}/><bdi>{props.value || 'انتخاب ساعت'}</bdi></button></div>;
}
