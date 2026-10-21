import type { Metadata } from 'next';
import '@/components/marketing/articles.css';
import { Check } from 'lucide-react';
import { MarketingFrame, StartLink } from '@/components/marketing/frame';
import { PlanInterest } from '@/components/marketing/plan-interest';
import { SubdomainBenefit } from '@/components/marketing/subdomain-benefit';

export const metadata: Metadata = { title: 'امکانات رایگان و هزینه‌ها | وقتی', description: 'ابزارهای پایهٔ وقتی رایگان‌اند. هزینهٔ پیامک اختیاری را شفاف ببین و برای طرح‌های آینده علاقه‌مندی ثبت کن.', alternates: { canonical: '/pricing/' } };
const core = ['صفحهٔ اختصاصی، نمونه‌کار و لینک رزرو','خدمات، قیمت، ساعت کاری و استراحت‌ها','رزرو آنلاین و ثبت نوبت تلفنی یا حضوری','دفتر مشتری‌ها و سابقهٔ مراجعه','گزارش نوبت‌ها و دریافتی‌های ثبت‌شده'];

export default function Pricing() {
  return <MarketingFrame active="pricing"><main id="main" className="mkt-shell">
    <div className="mkt-page-intro"><h1>برای کارهای هر روز، رایگان.</h1><p>از صفحه و تقویمت شروع کن. ابزارهای رشد را وقتی نیاز داشتی انتخاب کن؛ هزینه‌ها پیش از خرید روشن‌اند.</p></div>
    <div className="mkt-pricing-grid">
      <article className="mkt-plan mkt-plan-free"><span className="mkt-plan-status">برای یک آرایشگر و یک تقویم</span><h2>پایه</h2><span className="mkt-plan-price">رایگان</span><p>بدون کمیسیون رزرو، هزینهٔ رزرو یا جریمهٔ مشتری.</p><ul className="mkt-check-list">{core.map(text => <li key={text}><Check aria-hidden="true"/>{text}</li>)}</ul><SubdomainBenefit/><StartLink/></article>
      <article className="mkt-plan" id="pro"><span className="mkt-plan-status">در برنامهٔ آینده</span><h2>حرفه‌ای <bdi dir="ltr">Pro</bdi></h2><p>برای ابزارهای بیشتر در رشد و ارتباط با مشتری. امکانات نهایی و قیمت هنوز اعلام نشده‌اند.</p><p>با ثبت علاقه‌مندی، به ما کمک می‌کنی نیاز به این طرح را بهتر بشناسیم.</p><PlanInterest plan="pro"/></article>
      <article className="mkt-plan" id="enterprise"><span className="mkt-plan-status">در برنامهٔ آینده</span><h2>سازمانی <bdi dir="ltr">Enterprise</bdi></h2><p>برای نیازهای تیمی و کسب‌وکارهای بزرگ‌تر. مدیریت چند آرایشگر یا چند شعبه در نسخهٔ فعلی ارائه نمی‌شود.</p><p>قیمت، امکانات و زمان عرضه هنوز مشخص نیست.</p><PlanInterest plan="enterprise"/></article>
    </div>
    <p className="mkt-caption">ثبت علاقه‌مندی به طرح آینده، اجازهٔ ارسال پیامک تبلیغاتی عمومی نیست. هر زمان می‌توانی آن را از همین صفحه لغو کنی.</p>
    <section className="mkt-pricing-note"><h2>پیامک تبلیغاتی؛ به انتخاب خودت</h2><p>هر بخش پیامک برای هر گیرنده ۱٬۰۰۰ تومان است. متن نهایی، نام کسب‌وکار و متن لغو دریافت در محاسبهٔ تعداد بخش‌ها حساب می‌شوند. پیش از ارسال، مخاطبان و هزینهٔ نهایی را می‌بینی.</p><p>فقط مشتری‌هایی که اجازه داده‌اند در مخاطبان ارسال قرار می‌گیرند. پیام پذیرفته‌شده توسط سرویس پیامک هزینه دارد، حتی اگر تحویل نشود؛ پذیرفته‌شدن و تحویل در گزارش جدا هستند. ارسال واقعی به فعال‌بودن سرویس بستگی دارد.</p></section>
    <section className="mkt-price-faq"><h2>هزینه‌ها بدون ابهام.</h2><dl><div><dt>بیعانه، هزینهٔ اضافه است؟</dt><dd>نه. پیش‌پرداخت بخشی از قیمت خدمت است و مقدارش را آرایشگر مشخص می‌کند. بیعانه می‌تواند صفر باشد.</dd></div><div><dt>برای شروع باید پیامک بخرم؟</dt><dd>نه. استفاده از صفحه، تقویم و ابزارهای پایه به خرید اعتبار پیامک وابسته نیست.</dd></div><div><dt>رایگان یعنی دورهٔ آزمایشی؟</dt><dd>طرح پایهٔ فعلی رایگان است؛ برای استفاده از آن اشتراک حرفه‌ای لازم نیست.</dd></div><div><dt>ثبت علاقه‌مندی چه تعهدی دارد؟</dt><dd>هیچ خرید، رزرو اشتراک یا پرداختی ایجاد نمی‌کند. طرح‌های آینده هنوز برای خرید عرضه نشده‌اند.</dd></div></dl></section>
  </main></MarketingFrame>;
}
