"use client";

import { PROVIDER_REQUESTS_HREF, PROVIDER_SETUP_HREF, PROVIDER_REPORTS_HREF } from '@/lib/provider/links';
import { useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import {
  ArrowLeft, BarChart3, CalendarCheck, CalendarDays, CalendarX, ChevronDown, Clock3,
  Globe, Plus, RefreshCw, Share2, Wallet, WifiOff,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { RequestError } from '@/lib/api/client';
import type { Appointment, ProviderHome as HomeData } from '@/lib/api/contract';
import { dateKey } from '@/lib/format';
import { tomanAmount } from '@/lib/money-format';
import { absolutePublicURL, publicProfileURL } from '@/lib/public-site';
import { clock, minute } from '@/components/calendar/model';
import { useProviderLive } from './live';
import { dateLabel, ProviderGate, timeLabel, today, type ProviderContext } from './shell';
import { useCalendarLive } from './use-calendar-live';
import { TodayCustomRequests } from './today-custom-requests';
import { needsFollowUp, planToday } from './today-agenda';
import './home.css';

const numerals = new Intl.NumberFormat('fa-IR');
const weekday = new Intl.DateTimeFormat('fa-IR', { weekday: 'short', timeZone: 'Asia/Tehran' });
const monthDay = new Intl.DateTimeFormat('fa-IR', { day: 'numeric', timeZone: 'Asia/Tehran' });
const localClock = new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Tehran', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
const number = (value: number) => numerals.format(value);
const toman = (rial: string) => tomanAmount(rial) ?? '—';
const historyHref = '/provider/calendar/history/';
const newWorkspaceHref = PROVIDER_SETUP_HREF;

function duration(minutes: number) {
  const hours = Math.floor(minutes / 60);
  const remainder = minutes % 60;
  if (!hours) return `${number(minutes)} دقیقه`;
  return `${number(hours)} ساعت${remainder ? ` و ${number(remainder)} دقیقه` : ''}`;
}

function calendarHref(date: string, appointment?: string, start?: string) {
  const query = new URLSearchParams({ date });
  if (appointment) query.set('appointment', appointment);
  if (start !== undefined) query.set('book', '1');
  if (start) query.set('start', start);
  return `/provider/calendar/?${query}`;
}

const labels: Record<Appointment['status'], string> = {
  held: 'در انتظار تأیید', pending: 'در انتظار پرداخت', confirmed: 'پیش رو',
  in_progress: 'در حال انجام', completed: 'انجام شده', cancelled: 'لغو شده',
};

export function HomeScreen({ guest }: { guest?: React.ReactNode }) {
  return <ProviderGate title="امروز" active="/" guest={guest}>
    {ctx => <Home key={ctx.profile.id} ctx={ctx}/>}
  </ProviderGate>;
}

function useTodayClock() {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;
    function tick() {
      clearTimeout(timer);
      if (document.visibilityState === 'hidden') return;
      const time = Date.now();
      setNow(time);
      // Appointment and free-slot boundaries are minute-based. A tick does not fetch.
      timer = setTimeout(tick, 60_000 - (time % 60_000));
    }
    tick();
    document.addEventListener('visibilitychange', tick);
    window.addEventListener('focus', tick);
    window.addEventListener('pageshow', tick);
    return () => {
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', tick);
      window.removeEventListener('focus', tick);
      window.removeEventListener('pageshow', tick);
    };
  }, []);
  return now;
}

function Home({ ctx }: { ctx: ProviderContext }) {
  const { api, setWorkspace, workspace } = ctx;
  const now = useTodayClock();
  const date = dateKey(new Date(now));
  const dayRef = useRef(date);
  const [snapshot, setSnapshot] = useState(() => api.peek<HomeData>('/v1/provider/home?date=' + today()));
  const data = snapshot?.date === date ? snapshot : null;
  const [error, setError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(true);
  const [shareStatus, setShareStatus] = useState('');
  const epoch = useRef(0);
  const mounted = useRef(true);
  const running = useRef(false);
  const queued = useRef(false);
  const load = useCallback(async (fresh = false) => {
    if (running.current) {
      queued.current = true;
      return;
    }
    running.current = true;
    const generation = ++epoch.current;
    const requestedDay = today();
    setLoading(true);
    try {
      const result = await api.call<HomeData>('/v1/provider/home?date=' + requestedDay, { fresh });
      if (mounted.current && generation === epoch.current && requestedDay === today()) {
        if (result.date !== requestedDay) throw new Error('برنامهٔ دریافت‌شده مربوط به امروز نیست.');
        setSnapshot(result);
        if (result.workspace) setWorkspace(result.workspace);
        setError(null);
      }
    } catch (cause) {
      if (mounted.current && generation === epoch.current && cause instanceof Error && cause.name !== 'AbortError') {
        if (cause instanceof RequestError && (cause.status === 401 || cause.status === 403)) {
          setSnapshot(null);
          if (cause.status === 401) window.dispatchEvent(new Event('barbers-provider-revalidate'));
        }
        if (requestedDay === today()) setError(cause);
      }
    } finally {
      running.current = false;
      if (mounted.current && generation === epoch.current) setLoading(false);
      if (queued.current && mounted.current) {
        queued.current = false;
        void load(true);
      }
    }
  }, [api, setWorkspace]);

  const live = useProviderLive();
  useCalendarLive(() => { api.invalidate(); void load(true); });
  useEffect(() => {
    mounted.current = true;
    void load();
    return () => { mounted.current = false; epoch.current++; };
  }, [load]);
  useEffect(() => {
    if (dayRef.current === date) return;
    dayRef.current = date;
    setError(null);
    void load(true);
  }, [date, load]);

  const publicHref = workspace.published && workspace.username ? publicProfileURL(workspace.username, workspace.public_url, workspace.public_subdomain) : null;
  async function share() {
    if (!publicHref) return;
    const url = absolutePublicURL(publicHref);
    try {
      if (navigator.share) {
        await navigator.share({ title: workspace.document.name, url });
      } else {
        await navigator.clipboard.writeText(url);
        setShareStatus('لینک صفحه کپی شد.');
      }
    } catch (cause) {
      if (cause instanceof Error && cause.name !== 'AbortError') setShareStatus('برای اشتراک‌گذاری، لینک صفحهٔ عمومی را کپی کن.');
    }
  }

  const studio = workspace.business_type === 'tattoo';
  const configured = studio ? workspace.published : workspace.document.services.some(service => !service.archived);
  const ready = Boolean(workspace.id && configured && workspace.document.week.some(day => day.intervals.length));
  const newBookingHref = !ready ? newWorkspaceHref : studio ? PROVIDER_REQUESTS_HREF : calendarHref(date, undefined, '');
  const isStale = !live.online || Boolean(error);
  const isLive = live.connected && !isStale;
  let freshness = 'در حال دریافت';
  if (data) freshness = isStale ? 'آخرین اطلاعات' : isLive ? 'به‌روز' : 'آخرین دریافت';
  else if (isStale) freshness = 'در دسترس نیست';
  const { timeline, remaining, next } = planToday(data?.calendar.appointments ?? [], now);
  const nextNeedsFollowUp = next ? needsFollowUp(next, now) : false;
  // Reclip a retained snapshot at the same five-minute boundary as the API.
  const earliestSlot = clock((Math.floor(minute(localClock.format(now)) / 5) + 1) * 5);
  const slots = (data?.calendar.free ?? []).flatMap(slot => {
    const start = slot.start < earliestSlot ? earliestSlot : slot.start;
    return start < slot.end ? [{ ...slot, start }] : [];
  });
  const freeMinutes = slots.reduce((minutes, slot) => minutes + minute(slot.end) - minute(slot.start), 0);
  const emptyNextHeading = data?.summary.completed ? 'کار امروزت انجام شده'
    : !ready ? 'دفترت را آمادهٔ رزرو کن'
    : timeline.length ? 'نوبت پیش‌رویی برای امروز نداری' : 'امروز هنوز نوبتی نداری';

  return <div className="provider-dashboard dh-home">
    <header className="dh-topline">
      <div className="dh-title">
        <p className="dh-date"><CalendarDays size={16} aria-hidden="true"/><time dateTime={date}>{dateLabel(date)}</time></p>
        <h1>{workspace.document.name || ctx.profile.name || 'به دفترت خوش آمدی'}</h1>
      </div>
      <div className="dh-top-actions">
        <div className="dh-freshness">
          <span className={isLive ? 'is-live' : undefined}>
            {live.online ? <i aria-hidden="true"/> : <WifiOff size={14} aria-hidden="true"/>}
            <span>{freshness}{data ? <time dateTime={data.generated_at}> {timeLabel(data.generated_at)}</time> : null}</span>
          </span>
          <button type="button" onClick={() => window.dispatchEvent(new Event('barbers-notifications-refresh'))} disabled={loading} aria-label="به‌روزرسانی خانه">
            <RefreshCw size={17} className={loading ? 'dh-refreshing' : undefined} aria-hidden="true"/>
          </button>
        </div>
        <Button asChild><Link href={newBookingHref}>{!studio && <Plus aria-hidden="true"/>}{!ready ? 'تکمیل دفتر' : studio ? 'درخواست‌ها' : 'نوبت تازه'}</Link></Button>
      </div>
    </header>

    {!studio && (workspace.document.custom_requests_enabled || workspace.document.services.some(s=>!s.archived&&s.approval_required)) && <Link href={PROVIDER_REQUESTS_HREF}>درخواست‌های نوبت</Link>}
    {workspace.id&&workspace.published&&<TodayCustomRequests api={api}/>}
    <RequestState error={error} retry={() => void load(true)}/>
    {!live.online && <p className="dh-offline" role="status">آفلاین هستی. برای دیدن تغییرات تازه، دوباره به اینترنت وصل شو.</p>}
    {!data && loading && <Skeleton label="در حال دریافت برنامهٔ امروز…"/>}

    {data && <>
      <section className="dh-next" aria-labelledby="next-heading">
        <div className="dh-next-top">
          <span className="dh-next-tag" data-follow-up={nextNeedsFollowUp || undefined}><Clock3 size={16} aria-hidden="true"/>{nextNeedsFollowUp ? 'نیاز به پیگیری' : next?.status === 'in_progress' ? 'در حال انجام' : next ? 'نوبت بعدی' : 'برنامهٔ امروز'}</span>
          <Link href={calendarHref(date)}>تقویم امروز<ArrowLeft size={16} aria-hidden="true"/></Link>
        </div>
        {next ? <>
          <div className="dh-next-main">
            <div className="dh-next-identity">
              <span className="dh-next-avatar" aria-hidden="true">
                {Array.from(next.client_name.trim())[0] || <CalendarCheck size={18}/>}
              </span>
              <div className="dh-next-person">
                <h2 id="next-heading">{next.client_name}</h2>
                <p>{next.service_name}</p>
                <small>{duration(Math.round((Date.parse(next.ends_at) - Date.parse(next.starts_at)) / 60000))}{next.payment_mode === 'mock' ? ' · پرداخت آزمایشی' : ''}</small>
              </div>
            </div>
            <div className="dh-next-time">
              <time dateTime={next.starts_at}>{timeLabel(next.starts_at)}</time>
              <small>تا <time dateTime={next.ends_at}>{timeLabel(next.ends_at)}</time></small>
            </div>
          </div>
          <div className="dh-next-actions">
            <Button asChild variant="outline" className="dh-next-action"><Link href={calendarHref(date, next.id)}>{next.status === 'in_progress' ? 'پایان خدمت و ثبت دریافت' : 'مشاهده و شروع خدمت'}<ArrowLeft aria-hidden="true"/></Link></Button>
          </div>
        </> : <div className="dh-next-main dh-next-empty">
          <div>
            <h2 id="next-heading">{emptyNextHeading}</h2>
            <p>{studio ? (ready ? 'درخواست‌های مشاوره را مرور کن و زمان پیشنهادی بده.' : 'پرسش‌ها و ساعت کاری را تکمیل و صفحه را منتشر کن.') : data.summary.completed ? 'دریافتی‌ها و برنامهٔ روزهای بعد را مرور کن.' : ready ? 'برای مراجعهٔ حضوری یا تلفنی می‌توانی نوبت ثبت کنی.' : 'خدمات و ساعت کاری را اضافه کن تا نوبت‌گذاری شروع شود.'}</p>
          </div>
        </div>}
      </section>

      <div className="dh-columns">
        <TodayAgenda date={date} now={now} appointments={timeline} active={remaining}/>
        <div className="dh-side-column">
          <section className="dh-overview" aria-label="خلاصهٔ امروز">
            {([
              [data.summary.total, 'نوبت امروز', CalendarDays, 'total'],
              [data.summary.remaining, 'باقی‌مانده', Clock3, 'remaining'],
              [data.summary.completed, 'انجام شده', CalendarCheck, 'completed'],
              [data.summary.cancelled, 'لغو شده', CalendarX, 'cancelled'],
            ] as const).map(([value, label, Icon, tone]) => <div key={tone} className={`dh-kpi dh-kpi-${tone}`}>
              <span className="dh-kpi-icon"><Icon size={16} aria-hidden="true"/></span>
              <div><strong>{number(value)}</strong><span>{label}</span></div>
            </div>)}
          </section>
          <section className="dh-panel dh-money" aria-labelledby="money-heading">
            <div className="dh-section-heading"><h2 id="money-heading"><Wallet size={19} aria-hidden="true"/>دریافتی ثبت‌شدهٔ امروز</h2></div>
            <p className="dh-money-amount"><bdi className="dh-money-value">{toman(data.stats.income_rial)}</bdi><span>تومان</span></p>
            <dl>
              <div><dt>ارزش نوبت‌های امروز</dt><dd>{toman(data.summary.scheduled_rial)}</dd></div>
              <div><dt>ماندهٔ خدمات انجام‌شده</dt><dd>{toman(data.summary.outstanding_rial)}</dd></div>
            </dl>
            <Link className="dh-section-link" href={PROVIDER_REPORTS_HREF}>گزارش کسب‌وکار<ArrowLeft size={16} aria-hidden="true"/></Link>
          </section>

          <section className="dh-panel dh-capacity" aria-labelledby="capacity-heading">
            <div className="dh-section-heading"><h2 id="capacity-heading"><Clock3 size={19} aria-hidden="true"/>ظرفیت امروز</h2></div>
            <p className="dh-capacity-summary"><strong>{duration(freeMinutes)}</strong><span>وقت آزاد تا پایان روز</span></p>
            {data.summary.working_minutes > 0 ? <>
              <progress value={Math.min(data.summary.booked_minutes, data.summary.working_minutes)} max={data.summary.working_minutes} aria-label="زمان اشغال‌شده از ساعت کاری"/>
              <div className="dh-capacity-legend"><span>{duration(data.summary.booked_minutes)} اشغال‌شده</span><span>{duration(data.summary.working_minutes)} کاری</span></div>
            </> : <p className="dh-caption">برای امروز ساعت کاری تعیین نشده است.</p>}
            {!studio && slots.length > 0 && <div className="dh-free-times">
              {slots.slice(0, 3).map(slot => <Link key={slot.start} href={calendarHref(date, undefined, slot.start)}>
                <bdi dir="ltr">{timeLabel(`${date}T${slot.start}:00+03:30`)} — {slot.end === '24:00' ? '۲۴:۰۰' : timeLabel(`${date}T${slot.end}:00+03:30`)}</bdi>
                <Plus size={16} aria-hidden="true"/><span className="sr-only">ثبت نوبت در بازهٔ آزاد</span>
              </Link>)}
            </div>}
            <Link className="dh-section-link" href={data.summary.working_minutes ? calendarHref(date) : studio ? PROVIDER_SETUP_HREF : '/provider/hours/'}>
              {slots.length > 3 ? 'همهٔ بازه‌های آزاد' : data.summary.working_minutes ? 'مشاهدهٔ تقویم' : 'تنظیم ساعت کاری'}<ArrowLeft size={16} aria-hidden="true"/>
            </Link>
          </section>

          <section className="dh-panel dh-reach" aria-labelledby="reach-heading">
            <div className="dh-section-heading"><h2 id="reach-heading"><Globe size={19} aria-hidden="true"/>مشتری‌ها و صفحهٔ رزرو</h2></div>
            <dl>
              <div><dt>مشتری‌های امروز</dt><dd>{number(data.stats.clients)}</dd></div>
              <div><dt>رزرو آنلاین امروز</dt><dd>{number(data.summary.online_bookings)}</dd></div>
              {publicHref && <div><dt>بازدید صفحهٔ رزرو امروز</dt><dd>{number(data.stats.profile_views)}</dd></div>}
            </dl>
            {publicHref ? <div className="dh-reach-actions">
              <Button variant="outline" onClick={() => void share()}><Share2 aria-hidden="true"/>اشتراک‌گذاری</Button>
              <a className="dh-section-link" href={publicHref}>دیدن صفحه<ArrowLeft size={16} aria-hidden="true"/></a>
            </div> : <Link className="dh-section-link" href={newWorkspaceHref}>تکمیل و انتشار صفحه<ArrowLeft size={16} aria-hidden="true"/></Link>}
            {shareStatus && <p role="status" className="dh-caption">{shareStatus}</p>}
          </section>
          <WeekPerformance week={data.week}/>
        </div>
      </div>
    </>}
  </div>;
}

function TodayAgenda({ date, now, appointments, active }: { date: string; now: number; appointments: Appointment[]; active: Appointment[] }) {
  const [filter, setFilter] = useState<'active' | 'all'>('active');
  const visible = filter === 'active' ? active : appointments;

  return <section className="dh-panel dh-agenda" aria-labelledby="agenda-heading">
    <div className="dh-section-heading">
      <h2 id="agenda-heading"><CalendarDays size={19} aria-hidden="true"/>برنامهٔ امروز</h2>
      <Link className="dh-section-link" href={historyHref}>سوابق نوبت‌ها<ArrowLeft size={16} aria-hidden="true"/></Link>
    </div>
    <div className="dh-segment" role="group" aria-label="فیلتر برنامهٔ امروز">
      <button type="button" aria-pressed={filter === 'active'} onClick={() => setFilter('active')}>باقی‌مانده ({number(active.length)})</button>
      <button type="button" aria-pressed={filter === 'all'} onClick={() => setFilter('all')}>همهٔ نوبت‌ها</button>
    </div>
    {visible.length ? <ul className="dh-agenda-list">
      {visible.map(appointment => {
        const followUp = needsFollowUp(appointment, now);
        const label = followUp ? (appointment.status === 'in_progress' ? 'پایان ثبت نشده' : 'زمان گذشته') : labels[appointment.status];
        return <li key={appointment.id}>
          <Link className={`dh-appointment dh-appointment-${appointment.status}`} href={calendarHref(date, appointment.id)}>
            <div className="dh-appointment-time">
              <time dateTime={appointment.starts_at}>{timeLabel(appointment.starts_at)}</time>
              <time dateTime={appointment.ends_at}>{timeLabel(appointment.ends_at)}</time>
            </div>
            <div className="dh-appointment-info">
              <h3>{appointment.client_name}</h3>
              <p>{appointment.service_name}</p>
            </div>
            <span className={`dh-status dh-status-${appointment.status}`} data-follow-up={followUp || undefined}>{label}</span>
            <ArrowLeft size={16} aria-hidden="true" className="dh-row-arrow"/>
          </Link>
        </li>;
      })}
    </ul> : <div className="dh-quiet-empty">
      <span><CalendarDays size={23} aria-hidden="true"/></span>
      <h3>{filter === 'active' && appointments.length ? 'نوبت باقی‌مانده‌ای نداری' : 'هنوز نوبتی نداری'}</h3>
      {filter === 'active' && appointments.length > 0 && <p>نوبت‌های امروز را در «همهٔ نوبت‌ها» ببین.</p>}
    </div>}
  </section>;
}

function WeekPerformance({ week }: { week: HomeData['week'] }) {
  const [metric, setMetric] = useState<'appointments' | 'receipts'>('appointments');
  const receipts = metric === 'receipts';
  const values = week.map(day => BigInt(receipts ? day.income_rial : day.appointments));
  const total = values.reduce((sum, value) => sum + value, 0n);
  const maximum = values.reduce((max, value) => value > max ? value : max, 1n);
  const format = (value: bigint) => receipts ? toman(value.toString()) : numerals.format(value);
  const unit = receipts ? 'تومان' : 'نوبت';

  return <section className="dh-panel dh-week" aria-labelledby="week-heading">
    <div className="dh-section-heading">
      <h2 id="week-heading"><BarChart3 size={19} aria-hidden="true"/>عملکرد ۷ روز اخیر</h2>
      <div className="dh-segment" role="group" aria-label="شاخص عملکرد هفتگی">
        <button type="button" aria-pressed={!receipts} onClick={() => setMetric('appointments')}>نوبت‌ها</button>
        <button type="button" aria-pressed={receipts} onClick={() => setMetric('receipts')}>دریافتی</button>
      </div>
    </div>
    {week.length ? <>
      <p className="dh-week-total"><bdi>{format(total)}</bdi><span>{unit}</span></p>
      <div className="dh-chart" role="group" aria-label={receipts ? 'دریافتی روزانه' : 'تعداد نوبت‌های هر روز'}>
        {week.map((day, index) => {
          const value = values[index];
          const size = Number(value * 10000n / maximum) / 100;
          const label = `${dateLabel(day.date)}، ${format(value)} ${unit}`;
          return <Link className="dh-chart-link" href={calendarHref(day.date)} key={day.date} aria-label={label} title={label}>
            <span className="dh-chart-track" aria-hidden="true"><span className="dh-chart-bar" style={{ height: `${size}%` }}/></span>
            <time dateTime={day.date} aria-hidden="true">{monthDay.format(new Date(`${day.date}T12:00:00+03:30`))}</time>
          </Link>;
        })}
      </div>
      <details className="dh-week-details">
        <summary>مرور ۷ روز اخیر<ChevronDown size={16} aria-hidden="true"/></summary>
        <table>
          <thead><tr><th scope="col">روز</th><th scope="col">نوبت</th><th scope="col">انجام‌شده</th><th scope="col">دریافتی (تومان)</th></tr></thead>
          <tbody>{week.map(day => <tr key={day.date}>
            <th scope="row"><Link href={calendarHref(day.date)}>{weekday.format(new Date(`${day.date}T12:00:00+03:30`))}</Link></th>
            <td>{number(day.appointments)}</td><td>{number(day.completed)}</td><td>{toman(day.income_rial)}</td>
          </tr>)}</tbody>
        </table>
      </details>
    </> : <p className="dh-caption">آمار هفتگی در دسترس نیست.</p>}
  </section>;
}
