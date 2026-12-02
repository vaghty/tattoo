"use client";

import { Suspense, useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { CalendarDays, ChevronDown, ChevronLeft, Clock3, History, Search, SlidersHorizontal, UserRound, X } from 'lucide-react';
import { ProviderGate, type ProviderContext } from './shell';
import { Button } from '@/components/ui/button';
import { DatePicker } from '@/components/ui/date-picker';
import { LoadingPanel } from '@/components/ui/loading';
import { RequestState } from '@/components/ui/request-state';
import type { ClientHistory, ClientHistoryItem } from '@/lib/api/contract';
import { dateKey, dateLabel, money, timeLabel } from '@/lib/format';
import './appointment-history.css';

const route = '/provider/calendar/history/';
const heading = 'تاریخچهٔ نوبت‌ها';
const statuses: Record<ClientHistoryItem['status'], string> = {
  confirmed: 'تأیید شده',
  in_progress: 'در حال انجام',
  completed: 'انجام شده',
  cancelled: 'لغو شده',
  held: 'در انتظار تأیید',
  pending: 'در انتظار پرداخت',
};
const statusFilters = ['', 'confirmed', 'in_progress', 'completed', 'cancelled'] as const;
type StatusFilter = typeof statusFilters[number];
const emptyFilters = { q: '', from: '', to: '' };

export function AppointmentHistoryScreen() {
  return <ProviderGate title={heading} active={route} ownHeading>
    {({ api }) => <Suspense fallback={<LoadingPanel label="در حال باز کردن تاریخچهٔ نوبت‌ها…" minHeight={240}/>}>
      <HistoryEntry api={api}/>
    </Suspense>}
  </ProviderGate>;
}

function HistoryEntry({ api }: { api: ProviderContext['api'] }) {
  const search = useSearchParams();
  const status = statusFilters.find(value => value === search.get('status')) ?? '';
  return <AppointmentHistory key={status} api={api} initialStatus={status}/>;
}

function AppointmentHistory({ api, initialStatus }: { api: ProviderContext['api']; initialStatus: StatusFilter }) {
  const [status, setStatus] = useState(initialStatus);
  const [draft, setDraft] = useState(emptyFilters);
  const [applied, setApplied] = useState(emptyFilters);
  const query = new URLSearchParams();
  if (status) query.set('status', status);
  for (const [key, value] of Object.entries(applied)) {
    if (value) query.set(key, value);
  }
  const path = '/v1/provider/appointments' + (query.size ? '?' + query : '');

  function clear() {
    setStatus('');
    setDraft(emptyFilters);
    setApplied(emptyFilters);
  }

  return <section className="appointment-history" aria-labelledby="appointment-history-title">
    <header className="appointment-history-heading">
      <div className="appointment-history-heading-text">
        <span className="appointment-history-emblem"><History size={23} aria-hidden="true"/></span>
        <div>
          <h1 id="appointment-history-title">{heading}</h1>
          <p>آرشیو نوبت‌های آنلاین و دستی کسب‌وکار</p>
        </div>
      </div>
      <Button asChild variant="outline" className="appointment-history-calendar">
        <Link href="/provider/calendar/"><CalendarDays size={17} aria-hidden="true"/>تقویم نوبت‌ها</Link>
      </Button>
    </header>

    <div className="appointment-history-controls">
      <div className="appointment-history-status-filters" role="group" aria-label="وضعیت نوبت">
        {statusFilters.map(value => <button key={value} type="button" onClick={() => setStatus(value)} aria-pressed={status === value}>
          {value ? statuses[value] : 'همهٔ نوبت‌ها'}
        </button>)}
      </div>
      <form className="appointment-history-search" aria-label="جستجو و فیلتر نوبت‌ها" onSubmit={event => {
        event.preventDefault();
        setApplied({ ...draft, q: draft.q.trim() });
      }}>
        <div className="appointment-history-search-row">
          <label className="appointment-history-search-field">
            <span className="sr-only">جستجوی نوبت</span>
            <Search size={19} aria-hidden="true"/>
            <input type="search" placeholder="نام مشتری، خدمت یا شمارهٔ پیگیری" maxLength={100} value={draft.q} onChange={event => setDraft(value => ({ ...value, q: event.target.value }))}/>
          </label>
          <Button type="submit">جستجو</Button>
        </div>
        <details className="appointment-history-date-filter">
          <summary>
            <SlidersHorizontal size={16} aria-hidden="true"/>
            <span>بازهٔ زمانی</span>
            {applied.from || applied.to ? <span className="appointment-history-date-indicator">فعال</span> : null}
            <ChevronDown size={16} aria-hidden="true"/>
          </summary>
          <div className="appointment-history-date-fields">
            <DatePicker label="از تاریخ" value={draft.from} max={draft.to || undefined} onChange={from => setDraft(value => ({ ...value, from }))}/>
            <DatePicker label="تا تاریخ" value={draft.to} min={draft.from || undefined} onChange={to => setDraft(value => ({ ...value, to }))}/>
            <Button type="submit" variant="outline">اعمال تاریخ</Button>
          </div>
        </details>
        {query.size || draft.q || draft.from || draft.to ? <button className="appointment-history-clear" type="button" onClick={clear}><X size={16} aria-hidden="true"/>پاک کردن فیلترها</button> : null}
      </form>
    </div>

    <HistoryResults key={path} api={api} path={path} filtered={query.size > 0} clearFilters={clear}/>
  </section>;
}

function HistoryResults({ api, path, filtered, clearFilters }: { api: ProviderContext['api']; path: string; filtered: boolean; clearFilters: () => void }) {
  const [page, setPage] = useState<ClientHistory>({ items: [], next_cursor: '' });
  const [pending, setPending] = useState(true);
  const [error, setError] = useState<Error | null>(null);
  const request = useRef<AbortController | null>(null);
  const load = useCallback(async (cursor: string) => {
    if (request.current && !request.current.signal.aborted) return;
    const controller = new AbortController();
    request.current = controller;
    setPending(true);
    setError(null);
    try {
      const pagePath = cursor ? path + (path.includes('?') ? '&' : '?') + new URLSearchParams({ cursor }) : path;
      const response = await api.call<ClientHistory>(pagePath, { signal: controller.signal });
      if (controller.signal.aborted) return;
      setPage(previous => {
        if (!cursor) return response;
        const seen = new Set(previous.items.map(item => item.id));
        return { ...response, items: [...previous.items, ...response.items.filter(item => !seen.has(item.id))] };
      });
    } catch (cause) {
      if (!controller.signal.aborted) setError(cause instanceof Error ? cause : new Error('نوبت‌ها دریافت نشدند.'));
    } finally {
      if (!controller.signal.aborted) {
        request.current = null;
        setPending(false);
      }
    }
  }, [api, path]);
  useEffect(() => {
    void load('');
    return () => request.current?.abort();
  }, [load]);

  const groups = new Map<string, ClientHistoryItem[]>();
  for (const item of page.items) {
    const day = dateKey(new Date(item.starts_at));
    const items = groups.get(day);
    if (items) items.push(item);
    else groups.set(day, [item]);
  }

  return <section className="appointment-history-results" aria-labelledby="appointment-history-result-title" aria-busy={pending}>
    <div className="appointment-history-result-header">
      <h2 id="appointment-history-result-title">نوبت‌های ثبت‌شده</h2>
      <span role="status">{page.items.length ? `نمایش ${page.items.length.toLocaleString('fa-IR')} نوبت` : null}</span>
    </div>
    {!groups.size && pending ? <LoadingPanel label="در حال دریافت نوبت‌ها…" minHeight={190}/> : null}
    {!groups.size && !pending && !error ? <div className="appointment-history-empty">
      <span><CalendarDays size={25} aria-hidden="true"/></span>
      <h3>{filtered ? 'نوبتی با این فیلترها پیدا نشد' : 'هنوز نوبتی ثبت نشده'}</h3>
      {filtered ? <Button type="button" variant="outline" onClick={clearFilters}>پاک کردن فیلترها</Button>
        : <Button asChild variant="outline"><Link href="/provider/calendar/">رفتن به تقویم</Link></Button>}
    </div> : null}
    {Array.from(groups, ([day, items]) => <section className="appointment-history-day" key={day} aria-label={dateLabel(day)}>
      <h3><CalendarDays size={17} aria-hidden="true"/><time dateTime={day}>{dateLabel(day)}</time></h3>
      <ul>
        {items.map(item => <AppointmentHistoryRow key={item.id} item={item}/>)}
      </ul>
    </section>)}
    {error ? <RequestState error={error} retry={() => void load(page.next_cursor)}/> : null}
    {page.next_cursor && !error ? <div className="appointment-history-pagination">
      <Button type="button" variant="outline" disabled={pending} onClick={() => void load(page.next_cursor)}>
        {pending ? 'در حال دریافت نوبت‌ها…' : 'نمایش نوبت‌های قدیمی‌تر'}
        <ChevronDown size={17} aria-hidden="true"/>
      </Button>
    </div> : null}
  </section>;
}

function AppointmentHistoryRow({ item }: { item: ClientHistoryItem }) {
  const service = item.services?.map(entry => entry.name).filter(Boolean).join('، ') || item.service_name;
  const href = '/booking/?' + new URLSearchParams({ realm: 'provider', id: item.id });
  return <li className="appointment-history-row">
    <div className="appointment-history-person">
      <span className="appointment-history-avatar" aria-hidden="true">{Array.from(item.client_name.trim())[0] || <UserRound size={18}/>}</span>
      <div>
        <strong>{item.client_name || 'مشتری'}</strong>
        <span>{service}</span>
      </div>
    </div>
    <div className="appointment-history-time">
      <Clock3 size={15} aria-hidden="true"/>
      <span dir="ltr"><time dateTime={item.starts_at}>{timeLabel(item.starts_at)}</time> – <time dateTime={item.ends_at}>{timeLabel(item.ends_at)}</time></span>
    </div>
    <div className="appointment-history-price">
      <strong>{money(item.price_rial)}</strong>
      <span>{item.customer_booking ? 'رزرو آنلاین' : 'ثبت دستی'}{item.payment_mode === 'mock' ? ' · آزمایشی' : ''}</span>
    </div>
    <span className="appointment-history-status" data-status={item.status}>{statuses[item.status]}</span>
    <Link className="appointment-history-detail" href={href} prefetch={false}>
      جزئیات<span className="sr-only"> نوبت {item.client_name} در {timeLabel(item.starts_at)}</span><ChevronLeft size={17} aria-hidden="true"/>
    </Link>
  </li>;
}
