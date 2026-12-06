import './booking-walkthrough.css';
import { availableSlots, clock, demoBusiness, fa, quote, services, toman } from '@/lib/demo';

/** A read-only example from the demo fixture, useful without the interactive chunk. */
export function BookingWalkthrough() {
  const service = services[0];
  const summary = quote([service]);
  const start = availableSlots(summary.minutes, 0)[0];

  return <div className="mkt-booking-walkthrough" data-demo-walkthrough="">
    <div className="mkt-walkthrough-heading">
      <strong>{demoBusiness.name}</strong>
      <span>نوبت نمونه</span>
    </div>
    <ol className="mkt-walkthrough-steps" role="list">
      <li>
        <span aria-hidden="true">۱</span>
        <div>
          <p>انتخاب خدمت</p>
          <strong>{service.name}</strong>
          <small>{fa(summary.minutes)} دقیقه</small>
        </div>
      </li>
      <li>
        <span aria-hidden="true">۲</span>
        <div>
          <p>انتخاب زمان</p>
          {start === undefined ? <strong>در این نمونه وقتی آزاد نیست.</strong> : (
            <strong><bdi>{clock(start)}</bdi> تا <bdi>{clock(start + summary.minutes)}</bdi></strong>
          )}
          <small>به وقت تهران · زمان نمونه</small>
        </div>
      </li>
      <li>
        <span aria-hidden="true">۳</span>
        <div>
          <p>مرور نوبت</p>
          <dl>
            <div><dt>جمع خدمات</dt><dd>{toman(summary.total)} تومان</dd></div>
            <div><dt>بیعانهٔ نمونه</dt><dd>{toman(summary.deposit)} تومان</dd></div>
          </dl>
        </div>
      </li>
    </ol>
    <p className="mkt-walkthrough-note">این نمونه نوبت یا پرداخت واقعی ثبت نمی‌کند.</p>
  </div>;
}
