import { ArrowLeft, Check, Clock3, Scissors } from 'lucide-react';
import { appointmentSummary, clock, demoAppointments, demoBusiness, services, toman } from '@/lib/demo';

const agenda = demoAppointments.slice(0, 2);
const completed = agenda.find(item => item.completed);
const next = agenda.find(item => !item.completed);
const freeStart = next ? next.start + appointmentSummary(next.serviceIds).minutes : undefined;
const freeEnd = demoAppointments[2]?.start;

function TodayPreview() {
  return <div className="mkt-day">
    <div className="mkt-day-heading">
      <div><span>برنامهٔ امروز</span><strong>{demoBusiness.name}</strong></div>
      <span className="mkt-sample">اطلاعات نمونه</span>
    </div>
    <ol aria-label="نوبت‌های نمونه">
      {agenda.map(appointment => {
        const { minutes } = appointmentSummary(appointment.serviceIds);
        return <li className={'mkt-day-row' + (appointment.completed ? '' : ' mkt-day-next')} key={appointment.id}>
          <div className="mkt-agenda-time"><bdi>{clock(appointment.start)}</bdi><small>تا <bdi>{clock(appointment.start + minutes)}</bdi></small></div>
          <div>
            <span className={appointment.completed ? 'mkt-status-done' : undefined}>{appointment.completed ? 'انجام‌شده' : 'نوبت بعدی'}</span>
            <strong>{appointment.client}</strong>
            <p>{services.filter(service => appointment.serviceIds.includes(service.id)).map(service => service.name).join(' و ')}</p>
          </div>
          {appointment.completed ? <Check aria-hidden="true" size={18}/> : <Scissors aria-hidden="true" size={18}/>}
        </li>;
      })}
    </ol>
    {freeStart !== undefined && freeEnd !== undefined && freeStart < freeEnd ? <div className="mkt-day-gap">
      <Clock3 size={18} aria-hidden="true"/><span><bdi>{clock(freeStart)}</bdi> تا <bdi>{clock(freeEnd)}</bdi></span><strong>وقت آزاد</strong>
    </div> : null}
    {completed ? <div className="mkt-day-receipt">
      <span>قیمت خدمت در نمونه</span>
      <strong><bdi>{toman(appointmentSummary(completed.serviceIds).total)}</bdi> <small>تومان</small></strong>
    </div> : null}
  </div>;
}

export function DailyWorkflow() {
  return <section className="mkt-shell mkt-daily" id="workspace" data-landing-section="daily" aria-labelledby="daily-title">
    <div className="mkt-daily-copy">
      <p className="mkt-category">از نگاه آرایشگر</p>
      <h2 id="daily-title">نوبت بعدی و برنامهٔ امروز، یک‌جا.</h2>
      <p className="mkt-lead">نام مشتری، خدمت و زمان نوبت بعدی را ببین. نوبت تلفنی یا حضوری را دستی ثبت کن و بعد از خدمت، فقط مبلغی را که واقعاً گرفتی بنویس.</p>
      <a className="mkt-text-link" href="/help/#daily">یک روز کاری با وقتی<ArrowLeft size={18} aria-hidden="true"/></a>
    </div>
    <TodayPreview/>
  </section>;
}
