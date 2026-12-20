import { useId, useState } from 'react';
import { CalendarDays, ChevronLeft } from 'lucide-react';
import type { Appointment, CalendarDay } from '@/lib/api/contract';
import { dateLabel, timeLabel, today } from '@/lib/format';

import { appointmentStatusLabels, minute, clock, addDays, type Selection } from './model';

/** An alternative reading order for the same day already loaded by Schedule. */
export function Agenda({ date, day, onAppointment, onShowDay, disabled, onSelect, now }: {
  date: string;
  day?: CalendarDay;
  onAppointment?: (appointment: Appointment, date: string) => void;
  onShowDay: () => void;
  disabled: boolean;
  now: Date;
  onSelect?: (selection: Selection, state: 'free' | 'closed') => void;
}) {
  const title = useId();
  const appointments = (day?.appointments ?? [])
    .filter(appointment => appointment.status !== 'cancelled')
    .sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at) || a.id.localeCompare(b.id));
  return <section className="calendar-agenda" aria-labelledby={title} tabIndex={0}>
    <header className="calendar-agenda-heading">
      <div>
        <h2 id={title}>برنامهٔ روز</h2>
        <p>{dateLabel(date)}</p>
      </div>
      <span role="status">{appointments.length.toLocaleString('fa-IR')} نوبت</span>
    </header>
    {appointments.length ? <ol className="calendar-agenda-list">
      {appointments.map(appointment => <li key={appointment.id}>
        <button type="button" className="calendar-agenda-row" disabled={disabled || !onAppointment} onClick={() => onAppointment?.(appointment, date)}>
          <span className="calendar-agenda-time">
            <time dateTime={appointment.starts_at}>{timeLabel(appointment.starts_at)}</time>
            <time dateTime={appointment.ends_at}>{timeLabel(appointment.ends_at)}</time>
          </span>
          <span className="calendar-agenda-person">
            <strong>{appointment.client_name}</strong>
            <span>{appointment.service_name}</span>
          </span>
          <span className="calendar-agenda-state" data-state={appointment.status}>{appointmentStatusLabels[appointment.status]}</span>
          <ChevronLeft size={17} aria-hidden="true"/>
        </button>
      </li>)}
    </ol> : <div className="calendar-agenda-empty">
      <CalendarDays size={28} aria-hidden="true"/>
      <p>برای این روز نوبتی ثبت نشده.</p>
      <button type="button" onClick={onShowDay}>دیدن جدول ساعت‌ها</button>
    </div>}
    {day && onSelect && date >= today() && date <= addDays(today(), 180) && <div className="agenda-times">
      <h3>مدیریت ساعت‌های روز</h3>
      {day.spans.map(span => {
        const {state, start, end} = span;
        if (state !== 'free' && state !== 'closed') return null;
        const first = date === today() ? Math.max(minute(start), Math.floor((now.getTime() - Date.parse(date+'T00:00:00+03:30')) / 300000 + 1) * 5) : minute(start);
        const limit = Math.min(minute(end), 1439);
        if (limit - first < 5) return null;
        return <AgendaTime key={[date,state,first,end].join('/')} {...{date,first,limit,state,disabled,onSelect}}/>;
      })}
    </div>}
  </section>;
}

function AgendaTime({date, first, limit, state, disabled, onSelect}: {
  date: string;
  first: number;
  limit: number;
  state: 'free' | 'closed';
  disabled: boolean;
  onSelect: (selection: Selection, state: 'free' | 'closed') => void;
}) {
  const [start, setStart] = useState(first);
  const title = state === 'free' ? 'آزاد' : 'بسته';
  const range = clock(first) + ' تا ' + clock(limit);
  return <fieldset disabled={disabled}>
    <legend>{title} · <bdi>{range}</bdi></legend>
    <div>
      <label>شروع
        <select aria-label={'ساعت شروع بازهٔ ' + title + ' ' + range} value={start}
          onChange={event => setStart(Number(event.target.value))}>
          {Array.from({ length: Math.floor((limit-first)/5) }, (_, index) => {
            const value = first + index * 5;
            return <option key={value} value={value}>{clock(value)}</option>;
          })}
        </select>
      </label>
      <button type="button" onClick={() => onSelect({
        date, start:clock(start), end:clock(Math.min(limit, start+30)),
      }, state)}>انتخاب بازهٔ {title}</button>
    </div>
  </fieldset>;
}
