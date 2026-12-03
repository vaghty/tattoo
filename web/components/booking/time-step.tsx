"use client";
import { useMemo } from 'react';
import { CalendarDays, ChevronLeft, ChevronRight, Clock } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { DatePicker } from '@/components/ui/date-picker';
import { today } from '@/lib/format';
import { addDays, bookingWeek, persianDate } from './format';

type Props = {
  duration: number;
  date: string;
  start: string;
  busy: boolean;
  error: Error | null;
  slots: { start: string; end: string }[];
  setDate: (date: string) => void;
  setStart: (start: string) => void;
  review: (firstAvailable?: string) => void;
};

const periods = [
  { name: 'صبح', min: 0, max: 12 },
  { name: 'بعدازظهر', min: 12, max: 17 },
  { name: 'عصر و شب', min: 17, max: 24 },
];

export function TimeStep({ duration, date, start, busy, error, slots, setDate, setStart, review }: Props) {
  const firstDay = today();
  const lastDay = addDays(firstDay, 60);
  const week = useMemo(() => bookingWeek(firstDay, date), [firstDay, date]);
  const weekStart = week[0]?.date ?? date;
  const previousWeek = addDays(weekStart, -7);
  const nextWeek = addDays(weekStart, 7);
  const firstSlot = slots.reduce<(typeof slots)[number] | null>((first, slot) => !first || slot.start < first.start ? slot : first, null);
  const chosen = slots.some(slot => slot.start === start);
  function selectDate(value: string) {
    if (value === date) return;
    setDate(value);
    setStart('');
  }

  return <>
    <p className="booking-lead">{duration.toLocaleString('fa-IR')} دقیقه خدمت · یک ساعت آزاد انتخاب کن.</p>
    <section className="booking-date-panel" aria-labelledby="booking-day-title">
      <div className="booking-date-heading">
        <h2 id="booking-day-title"><CalendarDays size={18} aria-hidden="true"/>انتخاب روز</h2>
        <div className="booking-week-actions">
          <Button variant="outline" size="icon" disabled={previousWeek < firstDay} aria-label="هفتهٔ قبل" onClick={() => selectDate(previousWeek)}>
            <ChevronRight aria-hidden="true"/>
          </Button>
          <Button variant="outline" size="icon" disabled={nextWeek > lastDay} aria-label="هفتهٔ بعد" onClick={() => selectDate(nextWeek)}>
            <ChevronLeft aria-hidden="true"/>
          </Button>
        </div>
      </div>
      <div className="booking-days" role="group" aria-label="روزهای این هفته">
        {week.map(day => <button key={day.date} aria-pressed={day.date === date} onClick={() => selectDate(day.date)}>
          <small>{day.weekday}</small><b>{day.number}</b><small>{day.month}</small>
        </button>)}
      </div>
      <div className="booking-date">
        <DatePicker label="انتخاب تاریخ دیگر" min={firstDay} max={lastDay} value={date} onChange={selectDate}/>
      </div>
    </section>
    <h2 className="booking-date-title"><Clock size={18} aria-hidden="true"/>{persianDate(date)}</h2>
    {busy && <p className="booking-time-status" role="status">در حال بررسی زمان‌های آزاد…</p>}
    {!busy && !slots.length && !error && <div className="client-empty">
      <CalendarDays/><p>برای این روز زمان مناسبی پیدا نشد.</p>
      <Button variant="outline" disabled={date >= lastDay} onClick={() => selectDate(addDays(date, 1))}>دیدن روز بعد</Button>
    </div>}
    {periods.map(period => {
      const rows = slots.filter(slot => {
        const hour = Number(slot.start.slice(0, 2));
        return hour >= period.min && hour < period.max;
      });
      if (!rows.length) return null;
      return <div className="booking-slot-group" key={period.name}>
        <h3>{period.name}</h3>
        <div className="booking-slots" role="group" aria-label={period.name}>{rows.map(slot =>
          <button key={slot.start} aria-pressed={start === slot.start} onClick={() => setStart(slot.start)}>
            <bdi>{slot.start}</bdi><small>تا <bdi>{slot.end}</bdi></small>
          </button>
        )}</div>
      </div>;
    })}
    <p className="field-note">دیدن جزئیات، زمان را رزرو نمی‌کند.</p>
    <div className="booking-footer">
      <div aria-live="polite" aria-atomic="true"><strong>{(chosen ? start : firstSlot?.start) || 'انتخاب ساعت'}</strong><small>{!chosen && firstSlot ? 'اولین ساعت این روز (تهران)' : 'به وقت تهران'}</small></div>
      <Button disabled={busy || !firstSlot} onClick={() => review(chosen ? undefined : firstSlot?.start)}>{!chosen && firstSlot ? 'مرور اولین ساعت' : 'دیدن جزئیات'}</Button>
    </div>
  </>;
}
