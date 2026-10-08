"use client";
import { LoadingPanel } from "@/components/ui/loading";
import "@/components/ui/setup-controls.css";
import { useState } from 'react';
import dynamic from 'next/dynamic';
import { CalendarDays } from 'lucide-react';
import { dateLabel } from '@/lib/format';
const DatePickerPopover = dynamic(() => import('./date-picker-popover'), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌کردن تقویم…" size="sm" minHeight={80}/> });
export function DatePicker(props: { label: string; value: string; onChange: (value: string) => void; min?: string; max?: string; disabled?: boolean }) {
  const [activated, setActivated] = useState(false);
  if (activated) return <DatePickerPopover {...props}/>;
  return <div className="date-field"><span className="control-label">{props.label}</span><button className="date-trigger" type="button" disabled={props.disabled} aria-label={props.label} aria-haspopup="dialog" aria-expanded={false} onClick={() => setActivated(true)}><CalendarDays size={19}/><span>{props.value ? dateLabel(props.value) : 'انتخاب از تقویم شمسی'}</span></button></div>;
}
