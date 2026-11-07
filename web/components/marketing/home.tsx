import './marketing-home.css';
import { ArrowLeft, CalendarDays, Check, ChevronDown, Clock3, Scissors, SlidersHorizontal, Users } from 'lucide-react';
import { DeferredProductDemo } from '@/components/deferred-product-demo';
import { appointmentSummary, clock, demoAppointments, demoBusiness, services, toman } from '@/lib/demo';
import { MarketingFrame, MarketingClose } from './frame';
import { MarketingHeroCopy, MarketingStart } from './session-actions';
import { ProductPoster } from './product-poster';

const faqs = [
  ['وقتی جای صفحهٔ اینستاگرام من را می‌گیرد؟','صفحهٔ اینستاگرامت را نگه دار. لینک وقتی را در بیو یا پاسخ پیام‌ها بگذار تا مشتری بعد از دیدن کارت، خدمات و زمان آزاد را انتخاب کند.'],
  ['نوبت‌های تلفنی و حضوری چه می‌شوند؟','آن‌ها را خودت در تقویم ثبت کن. نوبت‌های دستی و آنلاین کنار هم قرار می‌گیرند و زمان اشغال‌شده دوباره برای رزرو نمایش داده نمی‌شود.'],
  ['رایگان دقیقاً شامل چه چیزهایی است؟','صفحهٔ اختصاصی، نمونه‌کار، خدمات و ساعت کاری، رزرو آنلاین، تقویم و ابزارهای پایهٔ مدیریت مشتری‌ها رایگان‌اند. پیامک تبلیغاتی اعتبار جداگانه دارد و هزینه پیش از ارسال نمایش داده می‌شود.'],
  ['مشتری باید برنامه نصب کند؟','نه. لینک صفحه را در مرورگر باز می‌کند، خدمت و زمان را می‌بیند و در ادامهٔ رزرو شماره‌اش را تأیید می‌کند. استفاده از وقتی به اینترنت نیاز دارد.'],
  ['قیمت، ساعت کاری و بیعانه دست چه کسی است؟','خودت خدمات، قیمت و مدت، ساعت کاری و استراحت‌ها را مشخص می‌کنی. بیعانه می‌تواند صفر باشد؛ هر مبلغ پیش‌پرداخت، بخشی از قیمت خدمت است. پرداخت آنلاین به فعال‌بودن امکان پرداخت بستگی دارد.'],
  ['برای آرایشگاه چندنفره هم مناسب است؟','نسخهٔ فعلی برای یک آرایشگر و یک تقویم کاری در هر کسب‌وکار است. مدیریت تیم و چند شعبه جزو برنامه‌های آینده است؛ می‌توانی در صفحهٔ طرح‌ها علاقه‌مندی‌ات را ثبت کنی.'],
];

export function MarketingHome() {
  return <MarketingFrame><main id="main">
    <section className="mkt-shell mkt-hero hero">
      <div className="mkt-hero-copy"><MarketingHeroCopy/></div>
      <div className="mkt-hero-preview"><ProductPoster eager/><div className="mkt-open-note"><Clock3 size={19} aria-hidden="true"/><p>رزرو، حتی وقتی مشغولی.<span>فقط در زمان‌هایی که خودت باز کرده‌ای.</span></p></div></div>
    </section>

    <section className="mkt-control" id="features"><div className="mkt-shell">
      <div className="mkt-section-heading"><h2>کمتر هماهنگ کن.<br/>بیشتر به کارت برس.</h2><p>لینک صفحه‌ات در بیو، پیام‌ها و کنار آینه؛ مشتری کارت را می‌بیند و وقت مناسب را خودش پیدا می‌کند.</p></div>
      <div className="mkt-benefits">
        <article><span className="mkt-feature-icon"><Scissors aria-hidden="true"/></span><h3>سبک کارت، پیش چشم مشتری</h3><p>نمونه‌کار، معرفی و خدمات در یک صفحه؛ آشنایی با کارت از قبلِ نوبت شروع می‌شود.</p></article>
        <article><span className="mkt-feature-icon"><SlidersHorizontal aria-hidden="true"/></span><h3>وقت‌ها، طبق برنامهٔ تو</h3><p>مدت خدمات، ساعت کاری و استراحت را تو مشخص می‌کنی. مشتری از وقت‌های آزاد انتخاب می‌کند.</p></article>
        <article><span className="mkt-feature-icon"><CalendarDays aria-hidden="true"/></span><h3>همهٔ نوبت‌ها، یک تقویم</h3><p>آنلاین، تلفنی یا حضوری؛ برنامهٔ روزت یک‌جا مرتب می‌ماند و زمان اشغال‌شده دوباره رزرو نمی‌شود.</p></article>
      </div>
    </div></section>

    <section className="mkt-demo-section"><div className="mkt-shell mkt-demo-grid">
      <div className="mkt-demo-copy"><p className="mkt-category">از نگاه مشتری</p><h2>ببین. انتخاب کن.<br/>رزرو را امتحان کن.</h2><p className="mkt-lead">این صفحه را لمس کن. نمونه‌کارها را باز کن، خدمت دلخواهت را انتخاب کن و یک زمان آزاد پیدا کن.</p><ol className="mkt-demo-steps"><li><span>۱</span>نمونه‌کار و خدمات را ببین</li><li><span>۲</span>زمان مناسب را انتخاب کن</li><li><span>۳</span>جزئیات نوبت را مرور کن</li></ol><p className="mkt-caption">این کسب‌وکار و تصاویرش نمایشی‌اند. تجربهٔ نمونه، نوبت یا پرداخت واقعی ثبت نمی‌کند.</p></div>
      <DeferredProductDemo><ProductPoster/></DeferredProductDemo>
    </div></section>

    <section className="mkt-shell mkt-daily" id="workspace">
      <div className="mkt-daily-copy"><p className="mkt-category">از نگاه آرایشگر</p><h2>بین دو مشتری،<br/>همه‌چیز دم دست.</h2><p className="mkt-lead">با نوبت بعدی شروع کن. نام مشتری، خدمت و زمان را ببین؛ بعد از کار هم دریافتی را ثبت کن.</p><ul className="mkt-check-list"><li><Check aria-hidden="true"/>برنامهٔ امروز و زمان‌های خالی</li><li><Check aria-hidden="true"/>نوبت بعدی و سابقهٔ مشتری‌ها</li><li><Check aria-hidden="true"/>مرور خدمات انجام‌شده و دریافتی‌ها</li></ul><a className="mkt-text-link" href="/help/#daily">یک روز کاری با وقتی<ArrowLeft size={18} aria-hidden="true"/></a></div>
      <div className="mkt-day"><div className="mkt-day-heading"><div><span>برنامهٔ امروز</span><strong>{demoBusiness.name}</strong></div><span className="mkt-sample">اطلاعات نمونه</span></div>
        {demoAppointments.slice(0, 2).map(appointment => <div className={'mkt-day-row' + (appointment.completed ? '' : ' mkt-day-next')} key={appointment.id}><time>{clock(appointment.start)}<small>تا {clock(appointment.start + appointmentSummary(appointment.serviceIds).minutes)}</small></time><div><span className={appointment.completed ? 'mkt-status-done' : undefined}>{appointment.completed ? 'انجام‌شده' : 'نوبت بعدی'}</span><strong>{appointment.client}</strong><p>{services.filter(service => appointment.serviceIds.includes(service.id)).map(service => service.name).join(' و ')}</p></div>{appointment.completed ? <Check aria-hidden="true" size={18}/> : <Scissors aria-hidden="true" size={20}/>}</div>)}
        <div className="mkt-day-gap"><Clock3 aria-hidden="true" size={18}/><span>{clock(720)} تا {clock(780)}</span><strong>وقت آزاد</strong></div>
        <div className="mkt-day-receipt"><span>دریافتی ثبت‌شدهٔ نمونه</span><strong>{toman(appointmentSummary(demoAppointments[0].serviceIds).total)} <small>تومان</small></strong></div>
      </div>
    </section>

    <section className="mkt-growth"><div className="mkt-shell mkt-growth-inner"><div><Users size={30} aria-hidden="true"/><h2>مشتری آشنا،<br/>مراجعهٔ بعدی.</h2></div><div><p>سابقهٔ مراجعه و یادداشت‌های هر مشتری را کنار هم داشته باش. برای نوبت بعدی هماهنگ کن و اگر اجازهٔ دریافت پیام دارد، خبر پیشنهادها و وقت‌های تازه را با پیامک به او برسان.</p><a className="mkt-text-link" href="/help/#share">معرفی صفحه به مشتری‌ها<ArrowLeft size={18} aria-hidden="true"/></a><p className="mkt-caption">پیامک تبلیغاتی اختیاری است و اعتبار جداگانه دارد.</p></div></div></section>

    <section className="mkt-shell mkt-start" id="how-it-works"><MarketingStart/></section>

    <section className="mkt-shell mkt-free" id="pricing"><div><p className="mkt-category">برای کارهای هر روز</p><h2>صفحه و تقویمت،<br/>رایگان.</h2><p>از معرفی کارت تا مدیریت نوبت‌ها، ابزارهای پایه رایگان‌اند. خرید پیامک برای استفاده از آن‌ها لازم نیست.</p><a className="mkt-text-link" href="/pricing/">جزئیات رایگان و هزینه‌ها<ArrowLeft size={18} aria-hidden="true"/></a></div><div className="mkt-free-detail"><span className="mkt-free-word">رایگان</span><ul className="mkt-check-list"><li><Check aria-hidden="true"/>صفحهٔ اختصاصی و نمونه‌کارها</li><li><Check aria-hidden="true"/>خدمات، قیمت و ساعت کاری</li><li><Check aria-hidden="true"/>رزرو آنلاین و تقویم نوبت‌ها</li><li><Check aria-hidden="true"/>دفتر مشتری‌ها و مرور روز کاری</li></ul><p className="mkt-caption">هزینهٔ پیامک اختیاری، پیش از خرید و ارسال مشخص می‌شود.</p></div></section>

    <section className="mkt-shell mkt-faq" id="faq"><div><h2>قبل از شروع،<br/>جواب روشن بگیر.</h2><a className="mkt-text-link" href="/help/">راهنمای وقتی<ArrowLeft size={18} aria-hidden="true"/></a></div><div>{faqs.map(([question, answer]) => <details key={question}><summary>{question}<ChevronDown size={20} aria-hidden="true"/></summary><p>{answer}</p></details>)}</div></section>
    <MarketingClose/>
  </main></MarketingFrame>;
}
