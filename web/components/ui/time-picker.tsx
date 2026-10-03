"use client";
import "@/components/ui/setup-controls.css";
import { useId } from 'react';
import dynamic from 'next/dynamic';

export const ChoiceSelect = dynamic(() => import('./choice-select'), { loading: () => <span className="choice-trigger" role="status">…</span> });

const hours = Array.from({ length: 24 }, (_, i) => ({ value: String(i).padStart(2, '0'), label: String(i).padStart(2, '0') }));
const minutes = Array.from({ length: 60 }, (_, i) => ({ value: String(i).padStart(2, '0'), label: String(i).padStart(2, '0') }));
export function TimePicker({ label, value, onChange, disabled = false }: { label: string; value: string; onChange: (value: string) => void; disabled?: boolean }) {
  const id = useId(), [hour, minute] = value.split(':');
  return <div className="time-field"><span id={id} className="control-label">{label}</span><div className="time-picker" role="group" aria-labelledby={id} dir="ltr"><ChoiceSelect label={`ساعت ${label}`} value={hour || '09'} onChange={h => onChange(h + ':' + (minute || '00'))} options={hours} disabled={disabled}/><span aria-hidden="true">:</span><ChoiceSelect label={`دقیقه ${label}`} value={minute || '00'} onChange={m => onChange((hour || '09') + ':' + m)} options={minutes} disabled={disabled}/></div></div>;
}
