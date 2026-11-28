"use client";
import { useMemo } from 'react';
import { CalendarDays } from 'lucide-react';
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
  review: () => void;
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
  function selectDate(value: string) {
    setDate(value);
    setStart('');
  }

  return <>
    <p className="booking-lead">برای {duration.toLocaleString('fa-IR')} دقیقه خدمات، یک زمان آزاد انتخاب کن.</p>
    <div className="booking-days">
      {week.map(day => <button key={day.date} aria-pressed={day.date === date} onClick={() => selectDate(day.date)}>
        <small>{day.weekday}</small><b>{day.number}</b><small>{day.month}</small>
      </button>)}
    </div>
    <div className="booking-date">
      <DatePicker label="انتخاب تاریخ دیگر" min={firstDay} max={lastDay} value={date} onChange={selectDate}/>
    </div>
    <h2 className="booking-date-title">{persianDate(date)}</h2>
    {busy && <p role="status">در حال بررسی زمان‌های آزاد…</p>}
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
        <div className="booking-slots">{rows.map(slot =>
          <button key={slot.start} aria-pressed={start === slot.start} onClick={() => setStart(slot.start)}>
            <bdi>{slot.start}</bdi><small>تا <bdi>{slot.end}</bdi></small>
          </button>
        )}</div>
      </div>;
    })}
    <p className="field-note">این زمان تا تأیید نهایی برایت نگه داشته نمی‌شود.</p>
    <div className="booking-footer">
      <div><strong>{start || 'انتخاب ساعت'}</strong><small>به وقت تهران</small></div>
      <Button disabled={busy || !slots.some(slot => slot.start === start)} onClick={review}>دیدن جزئیات</Button>
    </div>
  </>;
}
