"use client";
import { useId, useState } from 'react';
import { TimePicker } from '@/components/ui/time-picker';
import { timeDigits } from '@/lib/time-clock';
import { clock, minute, type Selection } from './model';

export function DurationPicker({ value, onChange, disabled = false, maxDuration = 1439, defaultDuration = 30 }: { value: Selection; onChange: (value: Selection) => void; disabled?: boolean; maxDuration?: number; defaultDuration?: number }) {
 const [partial, setPartial] = useState<string | null>(null);
 const help = useId();
 const maxFor = (start: string) => Math.min(maxDuration, 1439 - minute(start || '00:00'));
 const max = maxFor(value.start);
 const duration = value.start && value.end ? minute(value.end) - minute(value.start) : defaultDuration;
 const valid = (n: number, limit: number) => Number.isInteger(n) && n >= 5 && n % 5 === 0 && n <= limit;
 const raw = value.end || partial === null ? String(duration) : partial;
 const invalid = !!value.start && !valid(Number(raw), max);
 function allocate(raw: string, start = value.start) {
  const clean = timeDigits(raw.trim()).slice(0,4), n = /^\d+$/.test(clean) ? Number(clean) : NaN;
  if (!start) return;
  setPartial(valid(n, maxFor(start)) ? null : clean);
  // Never send a clipped appointment or leave a stale valid end in the form.
  onChange({ ...value, start, end: valid(n, maxFor(start)) ? clock(minute(start) + n) : '' });
 }
 return <div className="calendar-duration">
  <TimePicker label="ساعت شروع" value={value.start} disabled={disabled} onChange={start => allocate(raw, start)}/>
  <fieldset disabled={disabled || !value.start}><legend>مدت زمان</legend><div className="calendar-duration-options">{[15, 30, 45, 60, 90, 120].map(n => <button type="button" key={n} aria-pressed={!invalid && duration === n} disabled={n > max} onClick={() => allocate(String(n))}>{n.toLocaleString('fa-IR')} دقیقه</button>)}</div>
   <label className="calendar-custom-duration">مدت دلخواه (دقیقه)<input type="text" inputMode="numeric" dir="ltr" maxLength={4} aria-invalid={invalid || undefined} aria-describedby={help} value={raw} onChange={e => allocate(e.target.value)}/></label>
   <p className={invalid ? 'calendar-field-error' : 'field-note'} id={help}>{max < 5 ? 'برای این روز زمان کافی نمانده. ساعت زودتری انتخاب کن.' : invalid ? `مدت را بین ۵ و ${max.toLocaleString('fa-IR')} دقیقه و مضرب ۵ وارد کن.` : 'مدت را با گام‌های ۵ دقیقه‌ای وارد کن.'}</p>
  </fieldset>
  <div className="calendar-allocation" aria-live="polite"><span>{!value.start ? 'ابتدا ساعت شروع را انتخاب کن' : invalid ? 'بازه هنوز کامل نیست' : 'بازهٔ انتخاب‌شده'}</span>{value.start && value.end ? <><bdi>{value.start} — {value.end}</bdi><small>{duration.toLocaleString('fa-IR')} دقیقه</small></> : !value.start ? <small>پیش‌فرض: {defaultDuration.toLocaleString('fa-IR')} دقیقه</small> : null}</div>
 </div>;
}
