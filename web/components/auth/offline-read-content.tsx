"use client";
import Link from 'next/link';
import { dateLabel,weekdays } from '@/lib/format';
import type { Realm } from '@/lib/api/client';
import type { SafeViews } from '@/lib/api/offline-views';
import './offline-read-panel.css';
const n=(x:number)=>x.toLocaleString('fa-IR');
const fmt=new Intl.DateTimeFormat('fa-IR',{hour:'2-digit',minute:'2-digit',timeZone:'Asia/Tehran'});
export function OfflineReadPanel({page,realm,values,retry}:{page:string;realm:Realm;values:SafeViews;retry:()=>void}){
 const catalog=realm==='provider'&&['/provider/services/','/provider/hours/','/provider/calendar/','/'].includes(page)?values.catalogue:undefined;
 const agenda=realm==='provider'&&['/','/provider/calendar/'].includes(page)?values.agenda:undefined;
 const bookings=realm==='customer'&&['/wallet/','/account/'].includes(page)?values.bookings:undefined;
 const requests=realm==='customer'&&['/wallet/','/account/','/booking/'].includes(page)?values.requests:undefined;
 const any=catalog||agenda||bookings||requests, hours=page==='/provider/calendar/'||page==='/provider/hours/';
 const stamp=(at:number)=><small>آخرین دریافت: <time dateTime={new Date(at).toISOString()}>{fmt.format(at)} به وقت تهران</time></small>;
 return <section className="offline-read" aria-label="نمای فقط‌خواندنی آفلاین" data-testid="offline-read-panel">
  <h2>نمای آفلاین</h2><p>{any?'این آخرین اطلاعات دریافت‌شده است؛ ممکن است تغییر کرده باشد.':'برای این صفحه اطلاعات آفلاین قابل نمایش نیست. همچنان می‌توانی بین بخش‌ها جابه‌جا شوی.'}</p>
  {agenda&&<section><h3>خلاصهٔ نوبت‌ها · {dateLabel(agenda.value.date)}</h3><p>{n(agenda.value.total)} نوبت، {n(agenda.value.remaining)} باقی‌مانده، {n(agenda.value.completed)} انجام‌شده</p>
  {page==='/provider/calendar/'&&<ul>{agenda.value.days.map(d=><li key={d.date}>{dateLabel(d.date)} · {n(d.total)} نوبت</li>)}</ul>}{stamp(agenda.at)}</section>}
  {catalog&&<section><h3>{hours?'ساعت‌های کاری ثبت‌شده':'خدمات منتشرشده'}</h3>
   {hours?<ul>{catalog.value.hours.filter(d=>d.intervals.length).map(d=><li key={d.day}>{weekdays.find(x=>x.day===d.day)?.name}: {d.intervals.map(i=><bdi dir="ltr" key={i.start}>{i.start}–{i.end} </bdi>)}</li>)}</ul>:<ul>{catalog.value.services.map((s,i)=><li key={i}>{s.name} · {n(s.minutes)} دقیقه</li>)}</ul>}{stamp(catalog.at)}</section>}
  {([['نوبت‌های من',bookings],['درخواست‌های من',requests]] as const).map(([label,row])=>row?<section key={label}><h3>{label}</h3><p>در فهرست دریافت‌شده: {n(row.value.total)} مورد، {n(row.value.active)} فعال، {n(row.value.cancelled)} لغوشده یا منقضی</p>{stamp(row.at)}</section>:null)}
  <p>زمان‌های آزاد، اطلاعات شخصی و پرداخت فقط با اتصال بررسی می‌شوند. تغییری در صف ارسال نیست.</p>
  <button type="button" className="offline-read-retry" onClick={retry}>بررسی دوبارهٔ اتصال</button><Link href="/discover/">فهرست عمومی کسب‌وکارها</Link>
 </section>;
}
