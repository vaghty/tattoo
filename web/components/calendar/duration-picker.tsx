"use client";
import { TimePicker } from '@/components/ui/time-picker';
import { clock, minute, type Selection } from './model';

export function DurationPicker({ value, onChange, disabled = false, maxDuration = 1439, defaultDuration = 30 }: { value: Selection; onChange: (value: Selection) => void; disabled?: boolean; maxDuration?: number; defaultDuration?: number }) {
 const duration = value.start && value.end ? minute(value.end) - minute(value.start) : defaultDuration;
 const max = Math.min(maxDuration, 1439 - minute(value.start || '00:00'));
 function allocate(n: number) { if (Number.isFinite(n) && n > 0 && value.start) onChange({ ...value, end: clock(Math.min(1439, minute(value.start) + n)) }); }
 return <div className="calendar-duration">
  <TimePicker label="ساعت شروع" value={value.start} disabled={disabled} onChange={start => onChange({ ...value, start, end: clock(Math.min(1439, minute(start) + duration)) })}/>
  <fieldset disabled={disabled}><legend>چه مدت زمان اختصاص بدهیم؟</legend><div className="calendar-duration-options">{[15, 30, 45, 60, 90, 120].map(n => <button type="button" key={n} aria-pressed={duration === n} disabled={!value.start || n > max} onClick={() => allocate(n)}>{n.toLocaleString('fa-IR')} دقیقه</button>)}</div>
   <label className="calendar-custom-duration">مدت دلخواه (دقیقه)<input type="number" inputMode="numeric" min={5} max={max} step={5} required value={duration} disabled={disabled || !value.start} onChange={e => allocate(e.target.valueAsNumber)}/></label>
  </fieldset>
  <div className="calendar-allocation" aria-live="polite"><span>{value.start ? 'بازهٔ انتخاب‌شده' : 'ابتدا ساعت شروع را انتخاب کن'}</span>{value.start ? <><bdi>{value.start} — {value.end}</bdi><small>{duration.toLocaleString('fa-IR')} دقیقه</small></> : <small>پیش‌فرض: {defaultDuration.toLocaleString('fa-IR')} دقیقه</small>}</div>
 </div>;
}
