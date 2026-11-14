"use client";

import { useEffect, useRef, useState } from 'react';
import { ArrowRight, CalendarDays, Clock, Download, MapPin } from 'lucide-react';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { Button } from '@/components/ui/button';
import { LoadingPanel } from '@/components/ui/loading';
import { RequestState } from '@/components/ui/request-state';
import type { BookingDetails } from '@/lib/api/contract';
import { dateKey, dateLabel, money, timeLabel } from '@/lib/format';
import './experience.css';
import './provider-receipt.css';

const statuses: Record<BookingDetails['status'], string> = {
  held: 'در انتظار تأیید', pending: 'در انتظار پرداخت', confirmed: 'تأیید شده',
  in_progress: 'در حال انجام', completed: 'انجام شده', cancelled: 'لغو شده',
};

// This receipt requires only the provider participant session. It intentionally
// does not require a published workspace or enter the customer checkout journey.
export function ProviderReceipt({ query }: { query: string }) {
  const search = new URLSearchParams(query), id = search.get('id') ?? '';
  if (search.getAll('realm').length !== 1 || search.get('realm') !== 'provider' || search.getAll('id').length !== 1 || !/^[A-Za-z][A-Za-z0-9_]{1,100}$/.test(id)) {
    return <div className="client-surface"><main id="main" className="state-page"><h1>پیوند نوبت معتبر نیست</h1><p>پیوند نوبت را دوباره از اعلان یا حساب خودت باز کن.</p><Button asChild><a href="/">بازگشت به صفحهٔ اصلی</a></Button></main></div>;
  }
  return <PrivateProviderReceipt id={id}/>;
}

function PrivateProviderReceipt({ id }: { id: string }) {
  const { session, status, profile, suspended, error } = useSession('provider');
  useEffect(() => { void session.ensure(); }, [session]);
  const login = '/login/?realm=provider&next=' + encodeURIComponent('/booking/?realm=provider&id=' + encodeURIComponent(id));
  return <div className="client-surface booking-surface provider-receipt">
    <header className="client-topbar"><a className="client-icon" href="/provider/calendar/" aria-label="بازگشت به تقویم"><ArrowRight size={21}/></a><span>نوبت کسب‌وکار</span><img src="/logo.svg" width={30} height={30} alt="وقتی"/></header>
    <main id="main" className="booking-main">
      {status === 'unknown' || suspended ? <LoadingPanel label="در حال بررسی حساب کسب‌وکار…" minHeight="50svh"/>
        : status === 'anonymous' ? <section className="state-page"><h1>برای دیدن نوبت، وارد حساب کسب‌وکارت شو</h1><p>این پیوند مربوط به کسب‌وکار است و با حساب مشتری باز نمی‌شود.</p><Button asChild><a href={login}>ورود به حساب کسب‌وکار</a></Button></section>
        : status === 'error' ? <section className="state-page"><h1>حساب کسب‌وکار بررسی نشد</h1><RequestState error={error} retry={() => void session.ensure(true)}/></section>
        : profile?.realm === 'provider' ? <Receipt key={profile.id + ':' + id} id={id} api={session.api}/>
        : <LoadingPanel label="در حال بررسی حساب کسب‌وکار…"/>}
    </main>
  </div>;
}

function Receipt({ id, api }: { id: string; api: SessionAPI }) {
  const [details, setDetails] = useState<BookingDetails | null>(null);
  const [error, setError] = useState<Error | null>(null), [loading, setLoading] = useState(true), [attempt, setAttempt] = useState(0);
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setDetails(null); setError(null);
    void api.call<BookingDetails>('/v1/provider/bookings/' + encodeURIComponent(id) + '/details', { fresh: true, signal: controller.signal }).then(result => {
      if (controller.signal.aborted) return;
      if (result?.realm !== 'provider' || result.id !== id || !Object.hasOwn(statuses, result.status)
        || typeof result.business?.name !== 'string' || typeof result.customer?.name !== 'string' || !result.provider || !Array.isArray(result.services)
        || result.services.some(service => !service || typeof service.name !== 'string' || !Number.isSafeInteger(service.duration_minutes))
        || Number.isNaN(Date.parse(result.starts_at)) || Number.isNaN(Date.parse(result.ends_at))
        || !result.money || [result.money.total_rial, result.money.online_rial, result.money.offline_rial].some(value => typeof value !== 'string' || !/^[0-9]+$/.test(value))) {
        throw new Error('جزئیات نوبت دریافت نشد. دوباره بررسی کن.');
      }
      setDetails(result);
    }).catch(cause => { if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [api, id, attempt]);
  useEffect(() => { if (details) heading.current?.focus({ preventScroll: true }); }, [details]);
  const day = details ? dateKey(new Date(details.starts_at)) : '';
  const calendar = '/provider/calendar/?' + new URLSearchParams({ date: day, appointment: id });
  return <section className="booking-content" aria-busy={loading}>
    <h1 ref={heading} tabIndex={-1}>جزئیات نوبت کسب‌وکار</h1>
    <RequestState error={error} retry={() => setAttempt(value => value + 1)}/>
    {loading ? <LoadingPanel label="در حال خواندن جزئیات نوبت…" minHeight={260}/> : details ? <>
      <p className="provider-receipt-status" data-status={details.status}>{statuses[details.status]}</p>
      <div className="booking-details">
        <div className="booking-place"><h2>{details.business.name}</h2>{details.business.address ? <p><MapPin size={15} aria-hidden="true"/>{details.business.address}</p> : null}<p><CalendarDays size={15} aria-hidden="true"/>{dateLabel(day)}</p><p><Clock size={15} aria-hidden="true"/><bdi>{timeLabel(details.starts_at)} – {timeLabel(details.ends_at)}</bdi><span>به وقت تهران</span></p></div>
        <div className="provider-receipt-party"><h3>مشتری</h3><p>{details.customer.name}</p>{details.customer.phone ? <a href={'tel:' + details.customer.phone}><bdi>{details.customer.phone}</bdi></a> : null}</div>
        {details.services.length ? <ul>{details.services.map(service => <li key={service.id}><span>{service.name}<small>{service.duration_minutes.toLocaleString('fa-IR')} دقیقه</small></span></li>)}</ul> : null}
        <dl><div><dt>قیمت کل خدمات</dt><dd>{money(details.money.total_rial)}</dd></div><div><dt>مبلغ آنلاین ثبت‌شده</dt><dd>{money(details.money.online_rial)}</dd></div><div><dt>دریافت حضوری ثبت‌شده</dt><dd>{money(details.money.offline_rial)}</dd></div></dl>
      </div>
      <p className="provider-receipt-reference">شمارهٔ پیگیری: <bdi>{details.id}</bdi></p>
      {details.status === 'held' || details.status === 'pending' ? <p className="booking-policy">این نوبت هنوز قطعی نشده است.</p> : null}
      <div className="booking-receipt-actions"><Button asChild><a href={calendar}>{details.status === 'confirmed' ? 'مدیریت، جابه‌جایی یا لغو در تقویم' : 'دیدن نوبت در تقویم'}</a></Button>{details.status !== 'held' && details.status !== 'pending' ? <Button asChild variant="outline"><a href={'/v1/provider/bookings/' + encodeURIComponent(id) + '/calendar.ics'} download><Download size={16} aria-hidden="true"/>افزودن به تقویم</a></Button> : null}<Button variant="outline" onClick={() => setAttempt(value => value + 1)}>به‌روزرسانی وضعیت نوبت</Button></div>
    </> : null}
  </section>;
}
