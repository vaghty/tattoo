import { useId } from 'react';
import { CalendarDays, ChevronLeft } from 'lucide-react';
import type { Appointment, CalendarDay } from '@/lib/api/contract';
import { dateLabel, timeLabel } from '@/lib/format';

import { appointmentStatusLabels } from './model';

/** An alternative reading order for the same day already loaded by Schedule. */
export function Agenda({ date, day, onAppointment, onShowDay, disabled }: {
  date: string;
  day?: CalendarDay;
  onAppointment?: (appointment: Appointment, date: string) => void;
  onShowDay: () => void;
  disabled: boolean;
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
      <span>{appointments.length.toLocaleString('fa-IR')} نوبت</span>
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
  </section>;
}
