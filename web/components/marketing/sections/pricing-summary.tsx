import { ArrowLeft, Check } from 'lucide-react';
import { CurrentPricesLoader } from './current-prices-loader';
import '@/components/subscription/plan-comparison.css';

const basicTools = [
  'صفحهٔ عمومی و نمونه‌کارها',
  'مدیریت خدمات، قیمت و ساعت کاری',
  'رزرو آنلاین و تقویم',
  'دفتر مشتری‌ها',
];

/** Static Basic summary; only the live catalogue describes current paid offers. */
export function PricingSummary() {
  return (
    <section className="mkt-shell mkt-free" id="pricing" data-landing-section="pricing" aria-labelledby="landing-pricing-title">
      <div>
        <p className="mkt-category">طرح پایه (<bdi dir="ltr">Basic</bdi>)</p>
        <h2 id="landing-pricing-title">با طرح پایهٔ رایگان شروع کن.</h2>
        <p>نمونه‌کارها و خدماتت را معرفی کن، نوبت آنلاین بگیر و دفتر مشتری‌هایت را مرتب نگه دار. خرید پیامک برای استفاده از این ابزارها لازم نیست.</p>
        <a className="mkt-text-link" href="/pricing/">
          دیدن طرح‌ها و تعرفه‌ها<ArrowLeft size={18} aria-hidden="true"/>
        </a>
      </div>
      <div className="mkt-free-detail">
        <span className="mkt-free-word">رایگان</span>
        <ul className="mkt-check-list">
          {basicTools.map(tool => <li key={tool}><Check aria-hidden="true"/>{tool}</li>)}
        </ul>
        <p className="mkt-caption">پیامک تبلیغاتی اختیاری و دارای هزینهٔ جداگانه است و فقط برای مشتری‌هایی فرستاده می‌شود که اجازه داده‌اند.</p>
      </div>
      <div className="mkt-current-prices"><CurrentPricesLoader/></div>
    </section>
  );
}
