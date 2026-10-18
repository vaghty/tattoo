import { CalendarDays, Check, Clock3, Grid3X3, MapPin, Scissors } from 'lucide-react';

/** A useful first paint; this fictional example never calls a booking API. */
export function ProductPoster() {
  return <div className="mkt-poster" aria-label="پیش‌نمایش صفحهٔ آرایشگاه با اطلاعات ساختگی">
    <div className="mkt-poster-top"><span><Scissors size={17} aria-hidden="true"/>صفحهٔ آراد</span><span className="mkt-sample">نمونهٔ ساختگی</span></div>
    <div className="mkt-poster-identity"><img src="/images/cut-fade.svg" width={80} height={80} alt="تصویرسازی آرایشگر نمونه"/><div><strong>آراد استودیو</strong><p>مو و ریش، به سبک خودت.</p><span><MapPin size={14} aria-hidden="true"/>تهران، یوسف‌آباد</span></div></div>
    <div className="mkt-poster-photos">{['cut-classic','shop','cut-fade'].map((name, index) => <img key={name} src={'/images/'+name+'.svg'} width={160} height={160} alt={['تصویرسازی نمونه‌کار مو','تصویرسازی فضای آرایشگاه','تصویرسازی نمونه‌کار اصلاح'][index]}/>)}</div>
    <div className="mkt-poster-tabs" aria-hidden="true"><span><Grid3X3 size={17}/>نمونه‌کار</span><span className="selected"><Scissors size={17}/>خدمات</span><span><CalendarDays size={17}/>زمان‌ها</span></div>
    <div className="mkt-poster-service"><span className="mkt-poster-check"><Check size={17}/></span><div><strong>کوتاهی مو و اصلاح ریش</strong><span><Clock3 size={14} aria-hidden="true"/>۴۵ دقیقه</span></div><b>۳۵۰٬۰۰۰<small>تومان</small></b></div>
    <div className="mkt-poster-bottom"><p>انتخاب خدمت، زمان و تأیید نوبت</p><span>صفحهٔ خودت. برنامهٔ خودت.</span></div>
  </div>;
}
