'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { CalendarDays, ChevronLeft, RefreshCw } from 'lucide-react';
import { RequestList } from '@/components/booking/request-details';
import { siteOnline } from '@/lib/browser-request';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { CustomerGate, Status, type MoneyAPI } from './shared';

export function CustomerWallet() {
  return <CustomerGate title="نوبت‌های من">{api => <Bookings api={api}/>}</CustomerGate>;
}

type BookingItem = { id: string; status: string; starts_at: string; service_name: string };

function Bookings({ api }: { api: MoneyAPI }) {
  const [bookings, setBookings] = useState<BookingItem[] | null>(null);
  const [bookingsError, setBookingsError] = useState<Error | null>(null);
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    let reading = false;
    async function read() {
      if (document.visibilityState === 'hidden' || !siteOnline() || reading) return;
      reading = true;
      try {
        const result = await api.call<{ items: BookingItem[] }>('/v1/customer/bookings', { fresh: true, signal });
        if (!signal.aborted) {
          setBookings(result.items);
          setBookingsError(null);
        }
      } catch (error) {
        if (!signal.aborted) setBookingsError(error instanceof Error ? error : new Error('نوبت‌ها دریافت نشد'));
      } finally {
        reading = false;
      }
    }
    void read();
    const timer = setInterval(read, 15000);
    window.addEventListener('focus', read);
    return () => {
      controller.abort();
      clearInterval(timer);
      window.removeEventListener('focus', read);
    };
  }, [api, revision]);

  const now = Date.now();
  const upcoming: BookingItem[] = [];
  const history: BookingItem[] = [];
  for (const booking of bookings ?? []) {
    const active = booking.status === 'in_progress' ||
      (!['completed', 'cancelled', 'expired', 'rejected'].includes(booking.status) && Date.parse(booking.starts_at) >= now);
    (active ? upcoming : history).push(booking);
  }
  upcoming.sort((a,b) => Date.parse(a.starts_at) - Date.parse(b.starts_at));
  history.sort((a,b) => Date.parse(b.starts_at) - Date.parse(a.starts_at));

  function group(title: string, items: BookingItem[]) {
    return items.length ? <div>
      <h3 className="font-bold">{title}</h3>
      {items.map(booking => <Link className="money-row wallet-booking-row" key={booking.id} href={'/booking/?id=' + encodeURIComponent(booking.id)}>
        <span><b>{booking.service_name}</b><small><time dateTime={booking.starts_at}>{new Date(booking.starts_at).toLocaleString('fa-IR', { timeZone: 'Asia/Tehran', dateStyle: 'medium', timeStyle: 'short' })}</time></small></span>
        <Status value={booking.status}/><ChevronLeft size={17} aria-hidden="true"/>
       </Link>)}
    </div> : null;
  }

  return <div className="money-page" data-realm="customer">
    <section className="money-card" aria-labelledby="customer-requests-title">
      <h2 id="customer-requests-title">درخواست‌ها و پیشنهادهای نوبت</h2>
      <RequestList api={api} realm="customer"/>
    </section>
    <section className="money-card booking-list" id="bookings" aria-labelledby="customer-bookings-title">
      <div className="wallet-bookings-heading">
       <h2 id="customer-bookings-title"><CalendarDays size={19} aria-hidden="true"/>نوبت‌های من</h2>
       <Button variant="outline" size="icon" aria-label="به‌روزرسانی نوبت‌ها" onClick={() => setRevision(value => value + 1)}><RefreshCw size={17} aria-hidden="true"/></Button>
      </div>
      <RequestState error={bookingsError} retry={() => setRevision(value => value + 1)}/>
      {!bookings && !bookingsError ? <Skeleton label="در حال خواندن نوبت‌ها…"/> :
       bookings?.length ? <>
         {group('نوبت‌های پیش رو', upcoming)}
         {group('سوابق و لغوشده‌ها', history)}
       </> : !bookingsError ? <div className="money-empty"><p>هنوز نوبتی ثبت نکرده‌ای.</p><Button asChild variant="outline"><Link href="/discover/">جست‌وجوی کسب‌وکار</Link></Button></div> : null}
    </section>
  </div>;
}
