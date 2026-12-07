import { CalendarDays, Link2, SlidersHorizontal } from 'lucide-react';

const outcomes = [
  [Link2, 'لینک رزرو مخصوص تو', 'نمونه‌کارها و خدماتت را با یک لینک در بیو یا پیام بفرست.'],
  [CalendarDays, 'یک تقویم برای همهٔ نوبت‌ها', 'نوبت‌های آنلاین و نوبت‌هایی که دستی وارد می‌کنی، کنار هم‌اند.'],
  [SlidersHorizontal, 'ساعت و قیمت دست خودت', 'قیمت، مدت خدمات، ساعت کاری و زمان استراحت را خودت تعیین کن.'],
] as const;

export function OutcomeStrip() {
  return <section className="mkt-shell" id="features" data-landing-section="outcomes" aria-labelledby="outcomes-title">
    <h2 className="sr-only" id="outcomes-title">امکانات وقتی</h2>
    <ul className="mkt-outcomes">
      {outcomes.map(([Icon, title, detail]) => <li key={title}>
        <span className="mkt-outcome-icon"><Icon size={20} aria-hidden="true"/></span>
        <div><h3>{title}</h3><p>{detail}</p></div>
      </li>)}
    </ul>
  </section>;
}
