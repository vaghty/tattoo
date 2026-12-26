import type { ReactNode } from 'react';
import { BadgeCheck, CalendarDays, Check, Globe2, MessageSquare, Sparkles } from 'lucide-react';
import { money } from '@/lib/money-format';
import './plan-comparison.css';

export function PlanComparison({ priceRial, basicAction, proAction, closed }: {
  priceRial?: string; basicAction?: ReactNode; proAction?: ReactNode; closed?: boolean;
}) {
  return <div className="pro-comparison">
    <article className="pro-plan-card mkt-term">
      <div className="pro-plan-top"><span className="pro-plan-icon"><CalendarDays size={21} aria-hidden="true"/></span><h3>پایه</h3></div>
      <p className="pro-plan-price mkt-term-price">رایگان</p>
      <ul className="pro-plan-benefits">
        <li><Check aria-hidden="true"/><span>صفحهٔ رزرو در وقتی</span></li>
        <li><Check aria-hidden="true"/><span>خدمات، تقویم و مدیریت مشتری‌ها</span></li>
        <li><Check aria-hidden="true"/><span>رزرو آنلاین</span></li>
      </ul>
      {basicAction ? <div className="pro-plan-action">{basicAction}</div> : null}
    </article>
    <article className="pro-plan-card pro-plan-featured mkt-term">
      <div className="pro-plan-top"><span className="pro-plan-icon"><Sparkles size={21} aria-hidden="true"/></span><h3>پرو</h3>{!priceRial ? <span className="pro-plan-tag">اشتراک کسب‌وکار</span> : null}</div>
      {priceRial ? <p className="pro-plan-price mkt-term-price"><bdi>{money(priceRial)}</bdi> <span>در ماه</span></p> : null}
      <ul className="pro-plan-benefits">
        <li><BadgeCheck aria-hidden="true"/><span>تمام امکانات پایه</span></li>
        <li><Globe2 aria-hidden="true"/><span>زیردامنهٔ انتخابی <bdi dir="ltr">brand.vaghty.com</bdi>، پس از فعال‌سازی روی وقتی</span></li>
        <li><MessageSquare aria-hidden="true"/><span>۱۰۰ اعتبار پیامک در هر ماه فعال</span></li>
      </ul>
      {closed ? <p className="pro-plan-note">خرید آنلاین پرو فعلاً فعال نیست.</p> : null}
      {proAction ? <div className="pro-plan-action">{proAction}</div> : null}
    </article>
  </div>;
}

