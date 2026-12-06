import type { ReactNode } from 'react';

export function BookingProof({ demo }: { demo: ReactNode }) {
  return <section className="mkt-demo-section" data-landing-section="booking-proof" aria-labelledby="booking-proof-title">
    <div className="mkt-shell mkt-demo-grid">
      <div className="mkt-demo-copy">
        <p className="mkt-category">از نگاه مشتری</p>
        <h2 id="booking-proof-title">ببین مشتری چطور وقت می‌گیرد.</h2>
        <p className="mkt-lead">خدمت را انتخاب کن، وقت آزاد را پیدا کن و جزئیات را مرور کن.</p>
        <p className="mkt-caption">آراد استودیو و تصاویر آن نمایشی‌اند. این نمونه نوبت یا پرداخت واقعی ثبت نمی‌کند.</p>
      </div>
      {demo}
    </div>
  </section>;
}
