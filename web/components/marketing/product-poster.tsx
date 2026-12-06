import { ArrowLeft, CalendarDays, Clock3, Grid3X3, Info, MapPin, Scissors } from 'lucide-react';
import { demoBusiness, fa, posts, services, toman } from '@/lib/demo';
import { SamplePhoto } from './sample-photo';

/** First-paint profile, backed by the same fictional records as the local demo. */
export function ProductPoster({ eager = false }: { eager?: boolean }) {
  const service = services[0];
  return <div className="mkt-poster" role="group" aria-label="پیش‌نمایش صفحهٔ آرایشگاه با اطلاعات نمایشی">
    <div className="mkt-poster-top"><span><Scissors size={16} aria-hidden="true"/><bdi dir="ltr">@{demoBusiness.username}</bdi></span><span className="mkt-sample">صفحهٔ نمایشی</span></div>
    <div className="mkt-poster-identity"><div className="mkt-poster-avatar"><SamplePhoto photo={demoBusiness.avatar} avatar eager={eager}/></div><div><strong>{demoBusiness.name}</strong><p>{demoBusiness.bio}</p><span><MapPin size={13} aria-hidden="true"/>{demoBusiness.neighborhood}</span></div></div>
    <div className="mkt-poster-tabs" aria-hidden="true"><span className="selected"><Grid3X3 size={16}/>نمونه‌کار</span><span><Scissors size={16}/>خدمات</span><span><CalendarDays size={16}/>تقویم</span><span><Info size={16}/>درباره</span></div>
    <div className="mkt-poster-photos">{[posts[0], posts[3], posts[1]].map(photo => <div key={photo.id}><SamplePhoto photo={photo} eager={eager} priority={eager && photo.id === "fade"}/><span>{photo.title}</span></div>)}</div>
    <div className="mkt-poster-service"><Scissors size={20} aria-hidden="true"/><div><small>خلاصهٔ نوبت نمونه</small><strong>{service.name}</strong><span><Clock3 size={13} aria-hidden="true"/>{fa(service.minutes)} دقیقه</span></div><b>{toman(service.priceRial)}<small>تومان</small></b></div>
    <div className="mkt-poster-bottom"><a href="#demo">از دید مشتری امتحان کن<ArrowLeft size={17} aria-hidden="true"/></a><span>کسب‌وکار نمایشی است؛ تصاویر با هوش مصنوعی ساخته شده‌اند.</span></div>
  </div>;
}
