import { ArrowDown, ArrowLeft, CalendarDays, Check, CheckCheck, ChevronDown, Clock3, CreditCard,  MapPin, MessageCircle, Scissors, ShieldCheck, Sparkles, Users, Wallet } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DeferredProductDemo } from "@/components/deferred-product-demo";

import { ProfileMenu } from "@/components/auth/profile-menu";

const faqs = [
  ["وقتی جای پیج اینستاگرامم را می‌گیرد؟", "لازم نیست پیجت را کنار بگذاری. نمونه‌کارت را همان‌جا معرفی کن و لینک صفحه‌ی وقتی را در بیو بگذار. مشتری در صفحه‌ی تو، خدمات، قیمت و زمان‌های قابل رزرو را می‌بیند. طراحی پروفایل، پست و استوری هم برایش آشناست."],
  ["مشتری‌های خودم هم کمیسیون دارند؟", "خیر. رزرو از لینک مستقیم تو و نوبت‌های بعدی همان مشتری، کمیسیون جذب ندارند. ۱۰٪ کمیسیون فقط برای اولین رزرو هر مشتری جدیدی است که از جست‌وجو و کاتالوگ وقتی به کسب‌وکارت می‌رسد؛ نه برای هر نوبت."],
  ["مقدار بیعانه را چه کسی مشخص می‌کند؟", "خودت؛ برای هر خدمت می‌توانی درصد بیعانه را از صفر تا صد تعیین کنی. بیعانه بخشی از قیمت همان خدمت است. مشتری می‌تواند از کف تعیین‌شده تا کل مبلغ خدمات را پیش‌پرداخت کند. بدون بیعانه، هزینه‌ی ضمانت نوبت هم صفر است."],
  ["اگر مشتری چند خدمت را با هم انتخاب کند چه می‌شود؟", "مدت و قیمت خدمات با هم جمع می‌شود. فقط زمانی پیشنهاد می‌شود که تمام خدمات در آن جا شوند و با نوبت، استراحت یا تعطیلی آرایشگر تداخل نداشته باشند. بیعانه هم از جمع بیعانه‌ی همان خدمات حساب می‌شود."],
  ["پیام و اطلاعات مشتری‌ها را چه کسی می‌بیند؟", "در محصول نهایی، گفت‌وگو خصوصی و دسترسی کارکنان بر اساس نقش خواهد بود. پیام مشتری با گفت‌وگوی همکاران جدا می‌ماند. در نمونه‌ی این صفحه، پیام‌ها فقط در مرورگر نمایش داده می‌شوند؛ ارسال و ذخیره‌سازی واقعی فعال نیست."],
  ["الان می‌توانم نوبت واقعی ثبت کنم؟", "هنوز نه. این صفحه معرفی محصول و پیش‌نمایش تعاملی است. ورود، پروفایل آرایشگر، خدمات و برنامهٔ کاری فعال‌اند. رزرو آنلاین، پرداخت، پیام‌رسانی زنده و تبلیغات هنوز فعال نیستند. می‌توانی مسیر انتخاب خدمات و زمان را همین‌جا امتحان کنی."],
];

export default function Home() {
  return <>
    <div className="announcement">برای آرایشگرهایی که وقت‌شان ارزش دارد. <span>با وقتی آشنا شو <ArrowDown size={12}/></span></div>
    <header className="site-header">
      <div className="shell header-inner">
        <a className="brand" href="/" aria-label="وقتی، صفحه اصلی"><img src="/logo.svg" width={52} height={52} alt=""/><span>وقتی<span className="brand-caption">وقت تو، کار ما.</span></span></a>
        <nav aria-label="ناوبری اصلی" className="desktop-nav"><a href="#how-it-works">چطور کار می‌کنه؟</a><a href="#workspace">برای آرایشگرها</a><a href="#pricing">هزینه‌ها</a><a href="#faq">سؤال‌های شما</a></nav>
        <ProfileMenu/>
      </div>
    </header>
    <main id="main">
      <section className="shell hero">
        <div className="hero-copy">
          <div className="hero-kicker"><span className="barber-pole"/> نوبت‌دهی، به سبک آرایشگرها</div>
          <h1>مشتری روی صندلیه؛<br/>نوبت‌ها دستِ وقتی.</h1>
          <p className="hero-description">نمونه‌کارت را نشان بده، خدمات و قیمتت را بچین،<br className="hidden lg:block"/> بگذار مشتری وقتش را خودش انتخاب کند.<br className="hidden lg:block"/> تو به کارت برس؛ هر نوبت، سر جای خودش.</p>
          <div className="hero-ctas"><Button asChild><a href="#demo">صفحه‌ی نمونه را امتحان کن <ArrowLeft/></a></Button><a className="text-link" href="#pricing">هزینه‌ها شفافه <ChevronDown size={15}/></a></div>
          <div className="hero-points"><span><Check size={15}/> بدون اشتراک ماهانه برای امکانات پایه</span><span><Check size={15}/> بیعانه، به انتخاب خودت</span></div>
          <div className="hero-footnote"><span className="small-line"/> از یک پیج آشنا، تا یک کسب‌وکار منظم.</div>
        </div>
        <DeferredProductDemo/>
      </section>
      <div className="shell product-caption"><span>یک صفحه برای دیده‌شدن. یک تقویم برای نظم‌دادن.</span><p>پیش‌نمایش محصول در حال ساخت است؛ رزرو واقعی هنوز فعال نیست.</p></div>

      <section className="section shell" id="how-it-works">
        <div className="section-heading"><div><p className="section-kicker">از «وقت داری؟» تا «می‌بینمت»</p><h2>همان حس آشنا.<br/>این بار، با دکمه‌ی رزرو.</h2></div><p>مشتری لازم نیست یک نرم‌افزار جدید یاد بگیرد. کارهایت را می‌بیند، انتخاب می‌کند و مسیر نوبت گرفتن را ادامه می‌دهد.</p></div>
        <div className="journey-grid">
          <article className="journey-card"><div className="mini-profile"><div className="mini-avatar"><img src="/images/cut-fade.svg" alt="" width={56} height={56}/></div><div><b>اسم تو. سبک تو.</b><span><MapPin size={11}/> آدرس آرایشگاهت</span></div><span className="mini-count">پیج تو</span></div><div className="mini-gallery">{["cut-fade","cut-classic","shop"].map(name=><img src={`/images/${name}.svg`} key={name} width={120} height={140} alt="نمونه تصویرسازی برای صفحه آرایشگر" loading="lazy"/>)}</div><span className="step">قدم اول</span><h3>کارت، خودش حرف می‌زند.</h3><p>عکس، بیو، آدرس، پست و استوری؛ یک صفحه‌ی شخصی برای معرفی سبک و فضای آرایشگاهت.</p></article>
          <article className="journey-card"><div className="mini-services"><div><Scissors size={17}/><b>کوتاهی مو</b><span>۴۵ دقیقه</span></div><div><Check size={17}/><b>قیمت مشخص</b><span>۳۵۰٬۰۰۰ ت</span></div><div><Wallet size={17}/><b>بیعانه‌ی انتخابی</b><span>۳۰٪</span></div><small>نمونه‌ی تنظیمات یک خدمت</small></div><span className="step">قدم دوم</span><h3>خدماتت را بچین.</h3><p>از خدمات آماده انتخاب کن یا خدمت خودت را بساز. قیمت، مدت و درصد بیعانه‌ی هر کدام دست خودت است.</p></article>
          <article className="journey-card"><div className="mini-booking"><span><CalendarDays size={15}/> شنبه · تقویم نمونه</span><div className="mini-slot"><i/><div><b>کوتاهی مو + اصلاح ریش</b><small>۱۱:۰۰ تا ۱۲:۰۰ · ۶۰ دقیقه</small></div><Check size={16}/></div><div className="free-slot">وقت بعدی، به اندازه‌ی خدمت بعدی.</div></div><span className="step">قدم سوم</span><h3>هر نوبت، به اندازه‌ی کارش.</h3><p>زمان خدمات با هم جمع می‌شود. مشتری فقط بازه‌ای را می‌بیند که برای انجام همه‌ی انتخاب‌هایش جا دارد.</p></article>
        </div>
      </section>

      <section className="workspace-section" id="workspace"><div className="shell workspace-grid">
        <div className="workspace-copy"><p className="section-kicker">پشت یک پیج مرتب، یک روز مرتب است.</p><h2>دفتر نوبتت،<br/>همیشه توی جیبت.</h2><p>قرار نیست برای مدیریت آرایشگاه، پشت میز بنشینی. نوبت بعدی، مشتری، بیعانه و پیام‌ها باید با چند لمس دم دستت باشند.</p><ul><li><CalendarDays/><div><b>روزت را یک‌جا ببین</b><p>نوبت‌ها، وقت‌های خالی، استراحت و برنامه‌ی هر آرایشگر.</p></div></li><li><Users/><div><b>مشتری را از اول نشناس</b><p>سابقه‌ی مراجعه، خدمات قبلی و یادداشت‌های مربوط به او.</p></div></li><li><MessageCircle/><div><b>هماهنگی، کنار همان نوبت</b><p>گفت‌وگوی زنده با مشتری و یک فضای جدا برای گفت‌وگو با همکاران.</p></div></li></ul><span className="planned-note">امکانات معرفی‌شده، مسیر توسعه‌ی محصول‌اند.</span></div>
        <div className="day-board"><div className="board-top"><div><span className="section-kicker">آراد، روزت بخیر</span><h3>امروز در آرایشگاه</h3></div><span className="sample-badge">نمایش نمونه</span></div><div className="board-tabs"><span className="active">امروز</span><span>تقویم</span><span>مشتری‌ها</span><span>پیام‌ها</span></div><div className="board-date"><b>شنبه، ۴ مهر</b><span>برنامه‌ی آراد</span></div><div className="timeline"><div className="timeline-row"><time>۱۰:۰۰</time><div className="appointment done"><div><b>علی رضایی</b><span className="status"><CheckCheck size={12}/> انجام‌شده</span></div><p>کوتاهی مو · ۴۵ دقیقه</p></div></div><div className="timeline-row current"><time>۱۱:۰۰</time><div className="appointment"><div><b>امیر محمدی</b><span className="status">نوبت بعدی</span></div><p>کوتاهی مو + ریش · ۶۰ دقیقه</p><span className="deposit-paid"><ShieldCheck size={13}/> بیعانه پرداخت شده</span></div></div><div className="timeline-row"><time>۱۲:۰۰</time><div className="calendar-gap"><span>یک ساعت وقت خالی</span><PlusMark/></div></div></div><div className="board-message"><span className="message-avatar">م</span><div><b>پیام جدید از مشتری نمونه</b><p>«همون مدل دفعه‌ی قبل، لطفاً.»</p></div><MessageCircle size={18}/></div><div className="board-footer"><span><Clock3 size={13}/> زمان‌بندی بر اساس مدت خدمات</span><span>همه‌چیز دم دست</span></div></div>
      </div></section>

      <section className="section shell connection-section"><div className="connection-art"><div className="chat-label"><MessageCircle size={16}/> گفت‌وگوی نمونه</div><div className="speech customer">سلام آراد، این مدل به موهای من میاد؟<span>مشتری · ۱۰:۲۴</span></div><div className="speech barber">آره، با یه تغییر کوچیک عالی می‌شه.<br/>کوتاهی و استایل رو انتخاب کن.<span>آرایشگر · ۱۰:۲۵ <CheckCheck size={13}/></span></div><div className="chat-booking"><Scissors size={19}/><div><b>از گفت‌وگو به نوبت</b><span>خدمت مشخص، زمان مشخص.</span></div><ArrowLeft size={18}/></div></div><div><p className="section-kicker">ارتباطی که به یک نوبت می‌رسد</p><h2>فقط نوبت نیست.<br/>رابطه‌ی تو و مشتریه.</h2><p className="section-body">قبل از مراجعه درباره‌ی مدل مو حرف بزنید، بعد از آن ارتباط را نگه دارید. پروفایل، پیام و سابقه‌ی نوبت کنار هم‌اند تا مشتری برای مراجعه‌ی بعدی دوباره پیدایت کند.</p><div className="connection-points"><span><MessageCircle size={16}/> گفت‌وگوی مشتری و آرایشگر</span><span><Users size={16}/> ارتباط با همکاران</span><span><Sparkles size={16}/> معرفی نمونه‌کار و کسب‌وکار</span></div><p className="subtle-note">پیام‌رسانی زنده و ابزارهای رشد در نسخه‌های بعدی فعال می‌شوند.</p></div></section>

      <section className="section shell" id="pricing"><div className="pricing-heading"><p className="section-kicker">حساب‌وکتاب روشن، از همان اول</p><h2>رشد تو، درآمد وقتی.</h2><p>امکانات پایه رایگان. هزینه‌ی جذب، فقط وقتی مشتری جدید از وقتی می‌گیری.</p></div><div className="pricing-grid"><article className="price-card"><span className="price-role">برای شروع و مدیریت روزانه</span><div className="price-value">رایگان</div><h3>بدون اشتراک ماهانه‌ی پایه</h3><p>پروفایل، خدمات و مدیریت نوبت‌ها؛ نقطه‌ی شروع یک آرایشگاه منظم.</p><ul><li><Check/> تعریف قیمت و زمان خدمات</li><li><Check/> مدیریت تقویم و مشتری‌ها</li><li><Check/> لینک مستقیم صفحه‌ی خودت</li></ul></article><article className="price-card featured"><span className="price-role">سهم آرایشگر برای جذب مشتری</span><div className="price-value">۱۰<span>٪</span></div><h3>فقط اولین نوبتِ هر مشتری جدید</h3><p>فقط مشتری‌ای که از کاتالوگ وقتی پیدایت کرده؛ نه همه‌ی نوبت‌ها، نه مشتری‌های همیشگی.</p><div className="pricing-note"><Check size={16}/> نوبت‌های بعدی همان مشتری: بدون کمیسیون جذب<br/><Check size={16}/> رزرو از لینک مستقیم تو: بدون کمیسیون جذب</div></article><article className="price-card"><span className="price-role">سهم مشتری هنگام رزرو با بیعانه</span><div className="price-value">۳<span>٪</span></div><h3>هزینه‌ی ضمانت نوبت</h3><p>از مبلغ کل خدمات، نه فقط بیعانه؛ تا سقف ۱۰۰٬۰۰۰ تومان و روشن پیش از پرداخت.</p><div className="pricing-note"><ShieldCheck size={16}/> بدون بیعانه، هزینه‌ی ضمانت هم صفر است.<br/><CreditCard size={16}/> بیعانه جزئی از قیمت خدمت است.</div></article></div><p className="pricing-disclaimer">درصد بیعانه‌ی هر خدمت را خود آرایشگر تعیین می‌کند. تبلیغات، پیامک و امکانات ویژه، در صورت ارائه، هزینه‌ی جدا و اعلام‌شده خواهند داشت.</p></section>

      <section className="section shell faq-section" id="faq"><div><p className="section-kicker">قبل از شروع</p><h2>چند سؤال،<br/>چند جواب روشن.</h2><p className="section-body">چیزهایی که بهتره از اول بدونی.</p></div><div className="faq-list">{faqs.map(([question,answer])=><details key={question}><summary>{question}<ChevronDown size={17}/></summary><p>{answer}</p></details>)}</div></section>
      <section className="shell closing"><div><p>وقتت را برای کاری بگذار که دوستش داری.</p><h2>صندلی با تو. نظم نوبت‌ها با وقتی.</h2></div><Button asChild variant="outline"><a href="#demo">یک نوبت نمونه را امتحان کن <ArrowLeft/></a></Button><span>بدون ثبت‌نام · بدون پرداخت · فقط یک تجربه‌ی کوتاه</span></section>
    </main>
    <footer className="shell site-footer"><a className="brand" href="/" aria-label="وقتی"><img src="/logo.svg" width={42} height={42} alt=""/><span>وقتی</span></a><p>برای آرایشگرها و مشتری‌هایشان.</p><div><a href="#pricing">هزینه‌ها</a><a href="#faq">پرسش‌ها</a><span dir="ltr">vaghty.com</span></div><a className="enamad-seal" referrerPolicy="origin" target="_blank" rel="noopener" href="https://trustseal.enamad.ir/?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" aria-label="مشاهدهٔ نماد اعتماد الکترونیکی وقتی؛ در پنجرهٔ تازه"><img referrerPolicy="origin" src="https://trustseal.enamad.ir/logo.aspx?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" alt="نماد اعتماد الکترونیکی" width={96} height={104} loading="lazy" {...{code:'E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp'}}/><span>نماد اعتماد الکترونیکی</span></a></footer>
  </>;
}

function PlusMark(){return <span aria-hidden="true" className="text-xl">+</span>;}
