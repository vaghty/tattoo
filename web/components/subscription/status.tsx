"use client";

import { useEffect, useState } from 'react';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { Button } from '@/components/ui/button';
import { LoadingPanel } from '@/components/ui/loading';
import { RequestState } from '@/components/ui/request-state';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import type { ProviderSubscription } from '@/lib/api/contract';
import { money } from '@/lib/money-format';
import './status.css';
import { SubscriptionCheckout } from './checkout';

const orderLabels = { awaiting_payment: 'در انتظار پرداخت', review: 'در حال بررسی نتیجهٔ پرداخت', paid: 'پرداخت تأیید شده', failed: 'پرداخت ناموفق' };
const grantLabels = { pending_policy: 'هنوز فعال نشده', active: 'فعال', revoked: 'لغو شده' };
const grantDisplayLabels = { ...grantLabels, ended: 'پایان‌یافته', scheduled: 'آغاز نشده' };
const sourceLabels = { paid: 'دورهٔ خریداری‌شده', campaign_bonus: 'هدیهٔ آغازین', transition: 'دسترسی انتقالی', manual: 'دسترسی ثبت‌شده' };
const admissionCopy = {
 ready: 'اشتراک پایه را انتخاب کن؛ پس از تأیید بانکی به‌صورت خودکار فعال می‌شود.',
  no_business: 'برای شروع، اطلاعات کسب‌وکارت را کامل کن. خرید آنلاین اشتراک هنوز در دسترس نیست.',
  sales_disabled: 'فروش آنلاین اشتراک در حال حاضر فعال نیست.',
  policy_pending: 'شرایط نهایی عرضه هنوز اعلام نشده‌اند. خرید آنلاین اشتراک در حال حاضر در دسترس نیست.',
  integration_pending: 'خرید آنلاین اشتراک در حال حاضر در دسترس نیست.',
};
const instantFormat = new Intl.DateTimeFormat('fa-IR', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Tehran' });
const instant = (value: string) => instantFormat.format(new Date(value));
const validInstant = (value: unknown): value is string => typeof value === 'string' && !Number.isNaN(Date.parse(value));
const validNullableInstant = (value: unknown) => value === null || validInstant(value);
function grantDisplayState(grant: ProviderSubscription['grants'][number], serverNow: string): keyof typeof grantDisplayLabels {
  if (grant.state !== 'active') return grant.state;
  // Active rows retain their stored state after expiry; display their interval
  // against the same authoritative timestamp as the effective-access snapshot.
  if (Date.parse(grant.ends_at!) <= Date.parse(serverNow)) return 'ended';
  if (Date.parse(grant.starts_at!) > Date.parse(serverNow)) return 'scheduled';
  return 'active';
}

export function SubscriptionStatus() {
  const { session, status, profile, suspended, error } = useSession('provider');
  useEffect(() => { void session.ensure(); }, [session]);
  return <div className="app-shell subscription-shell">
    <header className="app-header subscription-header"><a className="brand" href="/"><img src="/logo.svg" width={40} height={40} alt=""/><span>وقتی</span></a><nav aria-label="حساب کسب‌وکار"><a href="/">دفتر من</a><a href="/provider/account/">حساب من</a><ThemeToggle/></nav></header>
    <main id="main" className="subscription-main"><div className="subscription-heading"><h1>اشتراک من</h1><p>وضعیت ثبت‌شدهٔ دسترسی، سفارش‌ها و دوره‌های اشتراک کسب‌وکارت.</p></div>
      {status === 'unknown' || suspended ? <LoadingPanel label="در حال بررسی حساب کسب‌وکار…" minHeight={260}/>
        : status === 'anonymous' ? <section className="subscription-card subscription-empty"><h2>وارد حساب کسب‌وکارت شو</h2><p>وضعیت اشتراک فقط با حساب صاحب کسب‌وکار در دسترس است.</p><Button asChild><a href="/login/?realm=provider&next=%2Fprovider%2Fsubscription%2F">ورود به حساب کسب‌وکار</a></Button></section>
        : status === 'error' ? <RequestState error={error} retry={() => void session.ensure(true)}/>
        : profile?.realm === 'provider' ? <StatusContent key={profile.id} api={session.api}/>
        : <LoadingPanel label="در حال بررسی حساب کسب‌وکار…"/>}
    </main>
  </div>;
}

function StatusContent({ api }: { api: SessionAPI }) {
  const [data, setData] = useState<ProviderSubscription | null>(null);
  const [error, setError] = useState<Error | null>(null), [loading, setLoading] = useState(true), [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setData(null); setError(null);
    void api.call<ProviderSubscription>('/v1/provider/subscription', { fresh: true, signal: controller.signal }).then(result => {
      if (controller.signal.aborted) return;
      if (!result || !['no_business', 'inactive', 'active'].includes(result.status) || !validInstant(result.server_now)
        || typeof result.effective !== 'boolean' || (result.status === 'active') !== result.effective || !validNullableInstant(result.effective_until)
        || (result.effective && (!validInstant(result.effective_until) || Date.parse(result.effective_until) <= Date.parse(result.server_now)))
        || typeof result.sales_enabled !== 'boolean' || typeof result.checkout_enabled !== 'boolean' || !Object.hasOwn(admissionCopy, result.admission_reason)
        || !Array.isArray(result.orders) || !Array.isArray(result.grants)
        || result.orders.some(order => !order || typeof order.id !== 'string' || !order.id || order.plan !== 'basic' || !Number.isSafeInteger(order.paid_months) || order.paid_months <= 0
          || typeof order.price_rial !== 'string' || !/^[0-9]+$/.test(order.price_rial) || !Number.isSafeInteger(order.granted_bonus_months) || order.granted_bonus_months < 0 || !Object.hasOwn(orderLabels, order.state) || !validInstant(order.created_at))
        || result.grants.some(grant => !grant || !grant.id || !Object.hasOwn(sourceLabels, grant.source_kind) || !Object.hasOwn(grantLabels, grant.state)
          || (grant.months !== null && (!Number.isSafeInteger(grant.months) || grant.months <= 0)) || !validNullableInstant(grant.starts_at) || !validNullableInstant(grant.ends_at)
          || (grant.state === 'active' && (!validInstant(grant.starts_at) || !validInstant(grant.ends_at) || Date.parse(grant.starts_at) >= Date.parse(grant.ends_at))))) {
        throw new Error('وضعیت اشتراک دریافت نشد. دوباره بررسی کن.');
      }
      setData(result);
    }).catch(cause => { if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [api, attempt]);
  return <div className="subscription-content" aria-busy={loading}>
    <RequestState error={error} retry={() => setAttempt(value => value + 1)}/>
    {loading ? <LoadingPanel label="در حال دریافت وضعیت اشتراک…" minHeight={260}/> : data ? <>
      <section className="subscription-card subscription-access" aria-labelledby="access-title"><div><span className="subscription-status" data-active={data.effective}>{data.effective ? 'اشتراک فعال' : 'اشتراک فعال ثبت نشده'}</span><h2 id="access-title">{data.status === 'no_business' ? 'ابتدا کسب‌وکارت را آماده کن' : data.effective ? 'اشتراک پایهٔ کسب‌وکارت فعال است' : 'در حال حاضر اشتراک فعالی نداری'}</h2>
        {data.effective && data.effective_until ? <p>پایان دسترسی ثبت‌شده: <time dateTime={data.effective_until}>{instant(data.effective_until)}</time></p> : <p>این صفحه وضعیت ثبت‌شدهٔ اشتراک را نشان می‌دهد.</p>}
        <p className="subscription-admission">{admissionCopy[data.admission_reason]}</p></div>
        <div className="subscription-actions">{data.status === 'no_business' ? <Button asChild><a href="/provider/setup/">تکمیل اطلاعات کسب‌وکار</a></Button> : null}<Button asChild variant="outline"><a href="/pricing/">دیدن تعرفه‌های اشتراک پایه</a></Button><Button variant="outline" onClick={() => setAttempt(value => value + 1)}>به‌روزرسانی وضعیت اشتراک</Button></div>
      </section>
      {data.checkout_enabled?<SubscriptionCheckout api={api}/>:null}
      <p className="subscription-updated">وضعیت تا <time dateTime={data.server_now}>{instant(data.server_now)}</time>؛ به وقت تهران.</p>
      <section className="subscription-history" aria-labelledby="orders-title"><h2 id="orders-title">سفارش‌های اشتراک</h2>{data.orders.length ? <ul className="subscription-records">{data.orders.map(order => <li className="subscription-card" key={order.id}><div className="subscription-record-heading"><h3>{order.paid_months.toLocaleString('fa-IR')} ماه اشتراک پایه</h3><span className="subscription-status" data-state={order.state}>{orderLabels[order.state]}</span></div><dl><div><dt>مبلغ سفارش</dt><dd>{money(order.price_rial)}</dd></div><div><dt>زمان ثبت</dt><dd><time dateTime={order.created_at}>{instant(order.created_at)}</time></dd></div>{order.granted_bonus_months > 0 ? <div><dt>هدیهٔ ثبت‌شده</dt><dd>{order.granted_bonus_months.toLocaleString('fa-IR')} ماه</dd></div> : null}<div><dt>شمارهٔ پیگیری</dt><dd><bdi>{order.id}</bdi></dd></div></dl></li>)}</ul> : <div className="subscription-card subscription-empty"><p>هنوز سفارشی برای این کسب‌وکار ثبت نشده است.</p></div>}</section>
      <section className="subscription-history" aria-labelledby="grants-title"><h2 id="grants-title">دوره‌های دسترسی</h2>{data.grants.length ? <ul className="subscription-records">{data.grants.map(grant => <li className="subscription-card" key={grant.id}><div className="subscription-record-heading"><h3>{sourceLabels[grant.source_kind]}</h3><span className="subscription-status" data-state={grantDisplayState(grant, data.server_now)}>{grantDisplayLabels[grantDisplayState(grant, data.server_now)]}</span></div><dl>{grant.months !== null ? <div><dt>مدت ثبت‌شده</dt><dd>{grant.months.toLocaleString('fa-IR')} ماه</dd></div> : null}{grant.starts_at ? <div><dt>شروع دوره</dt><dd><time dateTime={grant.starts_at}>{instant(grant.starts_at)}</time></dd></div> : null}{grant.ends_at ? <div><dt>پایان دوره</dt><dd><time dateTime={grant.ends_at}>{instant(grant.ends_at)}</time></dd></div> : null}</dl>{!grant.starts_at && !grant.ends_at ? <p className="subscription-record-note">بازهٔ دسترسی هنوز ثبت نشده است.</p> : null}</li>)}</ul> : <div className="subscription-card subscription-empty"><p>هنوز دورهٔ دسترسی ثبت نشده است.</p></div>}</section>
    </> : null}
  </div>;
}
