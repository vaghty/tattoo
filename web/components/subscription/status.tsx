"use client";

import { lazy, Suspense, useEffect, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { Button } from '@/components/ui/button';
import { LoadingPanel } from '@/components/ui/loading';
import { RequestState } from '@/components/ui/request-state';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import type { ProviderSubscription } from '@/lib/api/contract';
import { money } from '@/lib/money-format';
import { checkoutSetupURL, checkoutURL, opaqueResourceID, pricingURL, readCheckoutSelection, type CheckoutSelection } from '@/lib/checkout-links';
import { dynamicVersion } from '@/lib/catalogue-version';
import { subscriptionInstant as instant } from '@/lib/subscription-instant';
const ProCheckout=lazy(()=>import(/* webpackChunkName: "pro-preview" */ './checkout').then(m=>({default:m.ProCheckout})).catch(()=>({default:()=> <p role="alert">بررسی سفارش قابل دریافت نیست. صفحه را دوباره باز کن.</p>})));
import { PlanComparison } from './plan-comparison';
const DynamicPlanComparison = lazy(() => import(/* webpackChunkName: "pro-preview" */ './dynamic-plan-comparison').then(m => ({ default: m.DynamicPlanComparison })));
import { usePublicPlans } from './use-public-plans';
import './status.css';
import './checkout.css';

const orderLabels = { awaiting_payment: 'در انتظار پرداخت', review: 'در حال بررسی نتیجهٔ پرداخت', paid: 'پرداخت تأیید شده', failed: 'پرداخت ناموفق' };
const grantLabels = { pending_policy: 'هنوز فعال نشده', active: 'فعال', revoked: 'لغو شده' };
const grantDisplayLabels = { ...grantLabels, ended: 'پایان‌یافته', scheduled: 'آغاز نشده' };
const sourceLabels = { paid: 'دورهٔ خریداری‌شده', campaign_bonus: 'هدیهٔ آغازین', transition: 'دسترسی انتقالی', manual: 'دسترسی ثبت‌شده' };
const admissionCopy = {
 ready: 'خرید آنلاین پرو فعلاً فعال نیست.',
  no_business: 'برای شروع، اطلاعات کسب‌وکارت را کامل کن. خرید آنلاین اشتراک هنوز در دسترس نیست.',
  sales_disabled: 'فروش آنلاین اشتراک در حال حاضر فعال نیست.',
  policy_pending: 'شرایط نهایی عرضه هنوز اعلام نشده‌اند. خرید آنلاین اشتراک در حال حاضر در دسترس نیست.',
  integration_pending: 'خرید آنلاین اشتراک در حال حاضر در دسترس نیست.',
};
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
  const selection = readCheckoutSelection(useSearchParams());
  const destination = checkoutURL(selection);
  const joining = Boolean(selection.offer || selection.invite);
  const publicPlans = usePublicPlans(status === 'anonymous' && joining);
  const loginURL = '/login/?' + new URLSearchParams({ realm: 'provider', next: destination });
  useEffect(() => { void session.ensure(); }, [session]);
  return <div className="app-shell subscription-shell">
    <header className="app-header subscription-header"><a className="brand" href="/"><img src="/logo.svg" width={40} height={40} alt=""/><span>وقتی</span></a><nav aria-label="حساب کسب‌وکار"><a href="/">دفتر من</a><a href="/provider/account/">حساب من</a><ThemeToggle/></nav></header>
    <main id="main" className="subscription-main"><div className="subscription-heading"><h1>اشتراک من</h1><p>وضعیت ثبت‌شدهٔ دسترسی، سفارش‌ها و دوره‌های اشتراک کسب‌وکارت.</p></div>
      {status === 'unknown' || suspended ? <LoadingPanel label="در حال بررسی حساب کسب‌وکار…" minHeight={260}/>
        : status === 'anonymous' ? <><section className="subscription-card subscription-empty">
          <h2>وارد حساب کسب‌وکارت شو</h2><p>{joining ? 'برای انتخاب مدت و پرداخت اشتراک پرو وارد شو.' : 'وضعیت اشتراک فقط با حساب صاحب کسب‌وکار در دسترس است.'}</p>
          <Button asChild><a href={loginURL}>ورود به حساب کسب‌وکار</a></Button>
        </section>{publicPlans.catalogue ? <div className="subscription-guest-comparison">{publicPlans.catalogue.catalogue_version === dynamicVersion ? <Suspense fallback={<LoadingPanel label="در حال دریافت تعرفه‌ها…"/>}><DynamicPlanComparison catalogue={publicPlans.catalogue}/></Suspense> : <PlanComparison priceRial={publicPlans.catalogue.pro[0]?.price_rial} closed={!publicPlans.catalogue.sales_enabled}/>}</div> : null}</>
        : status === 'error' ? <RequestState error={error} retry={() => void session.ensure(true)}/>
        : profile?.realm === 'provider' ? <StatusContent key={profile.id} api={session.api} actorID={profile.id} selection={selection}/>
        : <LoadingPanel label="در حال بررسی حساب کسب‌وکار…"/>}
    </main>
  </div>;
}

type OrdersWithPayment = ProviderSubscription['orders'][number] & { payment_id?: string };
type OwnerStatus = Omit<ProviderSubscription, 'orders'> & { orders: OrdersWithPayment[] };

function StatusContent({ api, actorID, selection }: { api: SessionAPI; actorID: string; selection: CheckoutSelection }) {
  const [data, setData] = useState<OwnerStatus | null>(null);
  const plans = usePublicPlans(Boolean(data));
  const [error, setError] = useState<Error | null>(null), [loading, setLoading] = useState(true), [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setData(null); setError(null);
    void api.call<OwnerStatus>('/v1/provider/subscription', { fresh: true, signal: controller.signal }).then(result => {
      if (controller.signal.aborted) return;
      if (!result || !['no_business', 'inactive', 'active'].includes(result.status) || !validInstant(result.server_now)
        || typeof result.effective !== 'boolean' || (result.status === 'active') !== result.effective || !validNullableInstant(result.effective_until)
        || (result.effective && (!validInstant(result.effective_until) || Date.parse(result.effective_until) <= Date.parse(result.server_now)))
        || typeof result.sales_enabled !== 'boolean' || typeof result.checkout_enabled !== 'boolean' || !Object.hasOwn(admissionCopy, result.admission_reason)
        || (result.checkout_enabled && (!result.sales_enabled || result.admission_reason !== 'ready'))
        || (result.status !== 'no_business' && !opaqueResourceID(result.business_id))
        || (result.status === 'no_business' && result.business_id !== '')
        || (result.plan !== undefined && result.plan !== 'pro' && result.plan !== 'basic')
        || (result.pro_until !== undefined && !validNullableInstant(result.pro_until))
        || !Array.isArray(result.orders) || !Array.isArray(result.grants)
        || result.orders.some(order => !order || typeof order.id !== 'string' || !order.id || !['basic', 'pro'].includes(order.plan) || !Number.isSafeInteger(order.paid_months) || order.paid_months <= 0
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
  const activeUntil = data?.plan === 'pro' && validInstant(data.pro_until) && Date.parse(data.pro_until) > Date.parse(data.server_now) ? data.pro_until : '';
  const dynamicDisplay = plans.catalogue?.catalogue_version === dynamicVersion;
  const salesAvailable = Boolean(data?.checkout_enabled && plans.catalogue?.sales_enabled && !dynamicDisplay && plans.catalogue.pro.length);
  const setupURL = selection.offer || selection.invite || data?.sales_enabled ? checkoutSetupURL(selection) : '/provider/setup/';
  return <div className="subscription-content" aria-busy={loading}>
    <RequestState error={error} retry={() => setAttempt(value => value + 1)}/>
    {loading ? <LoadingPanel label="در حال دریافت وضعیت اشتراک…" minHeight={260}/> : data ? <>
      <section className="subscription-card subscription-access" aria-labelledby="access-title"><div><span className="subscription-status" data-active={data.effective}>{activeUntil ? 'پرو' : data.effective ? 'اشتراک فعال' : 'پایهٔ رایگان'}</span><h2 id="access-title">{data.status === 'no_business' ? 'ابتدا کسب‌وکارت را آماده کن' : activeUntil ? 'اشتراک پرو فعال است' : data.effective ? 'دورهٔ ثبت‌شدهٔ کسب‌وکارت فعال است' : 'طرح پایهٔ رایگان'}</h2>
        {activeUntil ? <p>پایان اشتراک پرو: <time dateTime={activeUntil}>{instant(activeUntil)}</time></p>
          : data.effective && data.effective_until ? <p>پایان دسترسی ثبت‌شده: <time dateTime={data.effective_until}>{instant(data.effective_until)}</time></p> : null}
        {!salesAvailable && !(dynamicDisplay && data.checkout_enabled) ? <p className="subscription-admission">{data.status === 'no_business' && data.sales_enabled ? 'برای خرید پرو، اول کسب‌وکارت را ثبت کن.' : admissionCopy[data.admission_reason]}</p> : null}</div>
        <div className="subscription-actions">{activeUntil ? <Button asChild variant="outline"><a href="/provider/profile/#custom-subdomain">مدیریت زیردامنه</a></Button> : null}{data.status === 'no_business' ? <Button asChild><a href={setupURL}>تکمیل اطلاعات کسب‌وکار</a></Button> : null}<Button asChild variant="outline"><a href={pricingURL(selection)}>مقایسهٔ طرح پایه و پرو</a></Button><Button variant="outline" onClick={() => setAttempt(value => value + 1)}>به‌روزرسانی وضعیت اشتراک</Button></div>
      </section>
      {data.checkout_enabled && plans.loading ? <LoadingPanel label="در حال دریافت دوره‌های پرو…" minHeight={100}/> : null}
      {data.checkout_enabled ? <RequestState error={plans.error} retry={plans.retry}/> : null}
      {dynamicDisplay && plans.catalogue ? <section aria-label="تعرفه‌های فعلی اشتراک"><p className="subscription-admission">تعرفه‌های عمومی؛ شرایط حساب هنگام خرید مشخص می‌شود.</p><Suspense fallback={<LoadingPanel label="در حال دریافت تعرفه‌ها…"/>}><DynamicPlanComparison catalogue={plans.catalogue} api={api} preferredOffer={selection.offer}/></Suspense></section> : null}
      {data.status !== 'no_business' && data.business_id ? <Suspense fallback={<LoadingPanel label="در حال بررسی سفارش قبلی…"/>}><ProCheckout key={data.business_id + ':' + checkoutURL(selection) + ':' + selection.invalidInvite} api={api} actorID={actorID} businessID={data.business_id} terms={salesAvailable ? plans.catalogue!.pro : []} allowNew={salesAvailable} selection={selection} renewing={Boolean(activeUntil)}/></Suspense> : null}
      <p className="subscription-updated">وضعیت تا <time dateTime={data.server_now}>{instant(data.server_now)}</time>؛ به وقت تهران.</p>
      <section className="subscription-history" aria-labelledby="orders-title"><h2 id="orders-title">سفارش‌های اشتراک</h2>{data.orders.length ? <ul className="subscription-records">{data.orders.map(order => <li className="subscription-card" key={order.id}><div className="subscription-record-heading"><h3>{order.paid_months.toLocaleString('fa-IR')} ماه اشتراک {order.plan === 'basic' ? 'پایه' : 'پرو'}</h3><span className="subscription-status" data-state={order.state}>{orderLabels[order.state]}</span></div><dl><div><dt>مبلغ سفارش</dt><dd>{money(order.price_rial)}</dd></div><div><dt>زمان ثبت</dt><dd><time dateTime={order.created_at}>{instant(order.created_at)}</time></dd></div>{order.granted_bonus_months > 0 ? <div><dt>هدیهٔ ثبت‌شده</dt><dd>{order.granted_bonus_months.toLocaleString('fa-IR')} ماه</dd></div> : null}<div><dt>شمارهٔ پیگیری</dt><dd><bdi>{order.id}</bdi></dd></div></dl>{opaqueResourceID(order.payment_id) ? <Button asChild variant="outline"><a href={'/payment/?' + new URLSearchParams({ realm: 'provider', id: order.payment_id })}>{order.state === 'paid' ? 'رسید پرداخت' : 'پیگیری پرداخت'}</a></Button> : null}</li>)}</ul> : <div className="subscription-card subscription-empty"><p>هنوز سفارشی برای این کسب‌وکار ثبت نشده است.</p></div>}</section>
      <section className="subscription-history" aria-labelledby="grants-title"><h2 id="grants-title">دوره‌های دسترسی</h2>{data.grants.length ? <ul className="subscription-records">{data.grants.map(grant => <li className="subscription-card" key={grant.id}><div className="subscription-record-heading"><h3>{sourceLabels[grant.source_kind]}</h3><span className="subscription-status" data-state={grantDisplayState(grant, data.server_now)}>{grantDisplayLabels[grantDisplayState(grant, data.server_now)]}</span></div><dl>{grant.months !== null ? <div><dt>مدت ثبت‌شده</dt><dd>{grant.months.toLocaleString('fa-IR')} ماه</dd></div> : null}{grant.starts_at ? <div><dt>شروع دوره</dt><dd><time dateTime={grant.starts_at}>{instant(grant.starts_at)}</time></dd></div> : null}{grant.ends_at ? <div><dt>پایان دوره</dt><dd><time dateTime={grant.ends_at}>{instant(grant.ends_at)}</time></dd></div> : null}</dl>{!grant.starts_at && !grant.ends_at ? <p className="subscription-record-note">بازهٔ دسترسی هنوز ثبت نشده است.</p> : null}</li>)}</ul> : <div className="subscription-card subscription-empty"><p>هنوز دورهٔ دسترسی ثبت نشده است.</p></div>}</section>
    </> : null}
  </div>;
}
