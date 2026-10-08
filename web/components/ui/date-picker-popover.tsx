"use client";
import { LoadingPanel } from "@/components/ui/loading";
import { useState } from 'react';
import dynamic from 'next/dynamic';
import * as Popover from 'radix-ui/popover';
import { CalendarDays } from 'lucide-react';
import { dateLabel, today } from '@/lib/format';
const PersianCalendar = dynamic(() => import('./persian-calendar'), { loading: () => <LoadingPanel label="در حال آماده‌کردن تقویم…" size="sm" minHeight={80}/>, ssr: false });
export default function DatePickerPopover({ label, value, onChange, min = '2020-01-01', max = '2100-12-31', disabled = false }: { label: string; value: string; onChange: (value: string) => void; min?: string; max?: string; disabled?: boolean }) {
  const [open, setOpen] = useState(true);
  return <div className="date-field"><span className="control-label">{label}</span><Popover.Root open={open} onOpenChange={setOpen}><Popover.Trigger className="date-trigger" type="button" disabled={disabled} aria-label={label}><CalendarDays size={19}/><span>{value ? dateLabel(value) : 'انتخاب از تقویم شمسی'}</span></Popover.Trigger><Popover.Portal><Popover.Content className="date-popover" dir="rtl" align="start" sideOffset={8} collisionPadding={8} aria-label={label} onOpenAutoFocus={e => e.preventDefault()}><PersianCalendar value={value} min={min} max={max} onChange={date => { onChange(date); setOpen(false); }}/><div className="date-footer"><small>تقویم شمسی · به وقت تهران</small><button type="button" className="text-action" disabled={today() < min || today() > max} onClick={() => { onChange(today()); setOpen(false); }}>امروز</button><Popover.Close className="text-action">بستن</Popover.Close></div></Popover.Content></Popover.Portal></Popover.Root></div>;
}
