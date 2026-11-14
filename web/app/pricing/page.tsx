import type { Metadata } from 'next';
import '@/components/marketing/articles.css';
import { Check } from 'lucide-react';
import { MarketingFrame } from '@/components/marketing/frame';
import { PlanInterest } from '@/components/marketing/plan-interest';
import { PricingCatalogue } from '@/components/marketing/pricing-catalogue';

export const metadata: Metadata = { title: 'اشتراک پایه و تعرفه‌ها | وقتی', description: 'اشتراک پایهٔ وقتی در چهار دوره برای سالن‌ها و کسب‌وکارهای نوبتی. هزینهٔ اشتراک و پیامک اختیاری را جدا ببین؛ طرح حرفه‌ای برای آینده است.', alternates: { canonical: '/pricing/' } };
const core = ['صفحهٔ اختصاصی، نمونه‌کار و لینک رزرو','خدمات، قیمت، ساعت کاری و استراحت‌ها','رزرو آنلاین و ثبت نوبت تلفنی یا حضوری','دفتر مشتری‌ها و سابقهٔ مراجعه','گزارش نوبت‌ها و دریافتی‌های ثبت‌شده'];

export default function Pricing() {
  return <MarketingFrame active="pricing"><main id="main" className="mkt-shell">
    <div className="mkt-page-intro"><h1>یک اشتراک، برای نوبت‌های هر روز.</h1><p>پایه، طرح اشتراک وقتی برای سالن‌ها و کسب‌وکارهای نوبتی است. چهار دوره، با امکانات یکسان؛ دورهٔ مناسب کارت را انتخاب کن.</p><a className="mkt-text-link" href="/provider/subscription/">وضعیت اشتراک من</a></div>
    <section className="mkt-basic-summary" aria-labelledby="basic-title">
      <div><span className="mkt-plan-status">یک کسب‌وکار، یک تقویم، یک محل</span><h2 id="basic-title">پایه <bdi dir="ltr">Basic</bdi></h2><p>صفحهٔ اختصاصی، رزرو و مدیریت کار روزانه در یک طرح. دریافت نوبت عمومی به اشتراک پایهٔ فعال نیاز دارد.</p><p>بدون کمیسیون رزرو، هزینهٔ رزرو یا جریمهٔ مشتری.</p></div>
      <ul className="mkt-check-list">{core.map(text => <li key={text}><Check aria-hidden="true"/>{text}</li>)}</ul>
    </section>
    <PricingCatalogue/>
    <article className="mkt-plan mkt-future-plan" id="pro"><div><span className="mkt-plan-status">برای آینده؛ قابل خرید نیست</span><h2>حرفه‌ای <bdi dir="ltr">Pro</bdi></h2><p>زیردامنهٔ اختصاصی و شخصی‌سازی محدود صفحهٔ عمومی و داشبورد، برای طرح حرفه‌ای در برنامهٔ آینده‌اند. این امکانات هنوز برای خرید عرضه نشده‌اند؛ قیمت و زمان عرضه اعلام نشده است.</p><p>ثبت علاقه‌مندی فقط به شناخت نیازت کمک می‌کند؛ خرید یا رزرو اشتراک نیست.</p></div><PlanInterest plan="pro"/></article>
    <p className="mkt-caption">ثبت علاقه‌مندی به طرح آینده، اجازهٔ ارسال پیامک تبلیغاتی عمومی نیست. هر زمان می‌توانی آن را از همین صفحه لغو کنی.</p>
    <details className="mkt-legacy-interest" id="enterprise"><summary>مدیریت علاقه‌مندی پیشین به طرح سازمانی</summary><p>اگر قبلاً برای طرح سازمانی علاقه‌مندی ثبت کرده‌ای، از این بخش می‌توانی آن را لغو کنی. این بخش برای مدیریت ترجیح قبلی است و طرحی برای خرید عرضه نمی‌کند.</p><PlanInterest plan="enterprise" withdrawOnly/></details>
    <section className="mkt-pricing-note"><h2>پیامک تبلیغاتی؛ به انتخاب خودت</h2><p>هر بخش پیامک برای هر گیرنده ۱٬۰۰۰ تومان است. متن نهایی، نام کسب‌وکار و متن لغو دریافت در محاسبهٔ تعداد بخش‌ها حساب می‌شوند. پیش از ارسال، مخاطبان و هزینهٔ نهایی را می‌بینی.</p><p>فقط مشتری‌هایی که اجازه داده‌اند در مخاطبان ارسال قرار می‌گیرند. پیام پذیرفته‌شده توسط سرویس پیامک هزینه دارد، حتی اگر تحویل نشود؛ پذیرفته‌شدن و تحویل در گزارش جدا هستند. ارسال واقعی به فعال‌بودن سرویس بستگی دارد.</p></section>
    <section className="mkt-price-faq"><h2>هزینه‌ها بدون ابهام.</h2><dl><div><dt>بیعانه، هزینهٔ اضافه است؟</dt><dd>نه. پیش‌پرداخت بخشی از قیمت خدمت است و مقدارش را ارائه‌دهندهٔ خدمت مشخص می‌کند. بیعانه می‌تواند صفر باشد؛ اشتراک کسب‌وکار از پرداخت مشتری جداست.</dd></div><div><dt>برای استفاده از اشتراک باید پیامک بخرم؟</dt><dd>نه. اعتبار پیامک تبلیغاتی اختیاری و جدا از اشتراک پایه است. هزینهٔ آن پیش از خرید و ارسال نمایش داده می‌شود.</dd></div><div><dt>پایه و حرفه‌ای چه تفاوتی دارند؟</dt><dd>پایه، طرح اشتراک این عرضه است و چهار دوره دارد. حرفه‌ای برای آینده است و هنوز قابل خرید نیست.</dd></div><div><dt>ثبت علاقه‌مندی چه تعهدی دارد؟</dt><dd>هیچ خرید، رزرو اشتراک یا پرداختی ایجاد نمی‌کند. علاقه‌مندی را می‌توانی از همین صفحه لغو کنی.</dd></div></dl></section>
  </main></MarketingFrame>;
}
