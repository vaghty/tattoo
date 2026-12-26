"use client";

import { useEffect, useRef, useState } from 'react';
import { BadgeCheck, CreditCard, ShieldCheck } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import type { SessionAPI } from '@/components/auth/session-provider';
import { commandKey, createClient, RequestError } from '@/lib/api/client';
import { money } from '@/lib/money-format';
import { normalizeReferral, opaqueResourceID, type CheckoutSelection } from '@/lib/checkout-links';
import type { PlanTerm } from '@/lib/subscription';

type InviteState = 'none' | 'checking' | 'valid' | 'invalid' | 'unavailable';
type Purchase = { order_id: string; payment_id: string };
import { readPendingSubscription, persistPendingSubscription, clearPendingSubscription, samePendingSubscription, providerPurchaseScope, parsePurchaseReceipt, type PendingSubscriptionPurchase as Pending, type SubscriptionPurchaseBody } from '@/lib/subscription-pending';

function useInvitation(selection: CheckoutSelection, enabled: boolean) {
  const [disregarded, setDisregarded] = useState(false);
  const [revision, setRevision] = useState(0);
  const [state, setState] = useState<InviteState>(selection.invite ? 'checking' : selection.invalidInvite ? 'invalid' : 'none');
  useEffect(() => {
    if (!enabled || disregarded || !selection.invite) return;
    const controller = new AbortController();
    const client = createClient();
    setState('checking');
    const query = new URLSearchParams({ code: selection.invite });
    void client.request<{ valid: boolean }>('/v1/public/plans/referral?' + query, { signal: controller.signal }).then(result => {
      if (!controller.signal.aborted) setState(typeof result?.valid !== 'boolean' ? 'unavailable' : result.valid ? 'valid' : 'invalid');
    }).catch(() => { if (!controller.signal.aborted) setState('unavailable'); });
    return () => { controller.abort(); client.dispose(); };
  }, [selection.invite, disregarded, revision, enabled]);

  return { state: disregarded ? 'none' as const : state, disregard: () => setDisregarded(true), retry: () => setRevision(n => n + 1), invalidate: () => setState('invalid') };
}

export function ProCheckout({ api, businessID, actorID, terms, selection, renewing, allowNew }: {
  api: SessionAPI; businessID: string; actorID: string; terms: PlanTerm[]; selection: CheckoutSelection; renewing: boolean; allowNew: boolean;
}) {
  const storageKey = 'vaghty-pro-order:' + businessID;
  const mounted = useRef(false);
  const [restoreComplete, setRestoreComplete] = useState(false);
  const [storageInvalid, setStorageInvalid] = useState(false);
  const [pending, setPending] = useState<Pending | null>(null);
  const pendingRef = useRef<Pending | null>(null);
  const lock = useRef(false);
  const redirecting = useRef(false);
  const [paymentURL, setPaymentURL] = useState('');
  const [offer, setOffer] = useState(selection.offer);
  const [manual, setManual] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const invitation = useInvitation(selection, allowNew && restoreComplete && !storageInvalid && !pending);
  const term = terms.find(term => term.id === offer) ?? terms[0];
  const heading = pending ? 'پیگیری سفارش قبلی' : renewing ? 'تمدید اشتراک پرو' : 'خرید اشتراک پرو';

  useEffect(() => {
    mounted.current = true;
    try {
      const result = readPendingSubscription(sessionStorage, storageKey);
      const previous = result.state === 'pending' && (!result.attempt.actor_id || result.attempt.actor_id === actorID) ? result.attempt : null;
      pendingRef.current = previous;
      setPending(previous);
      setStorageInvalid(result.state === 'invalid' || (result.state === 'pending' && !previous));
      if (previous) setOffer(previous.body.offer_id);
    } catch { setStorageInvalid(true); }
    setRestoreComplete(true);
    return () => { mounted.current = false; };
  }, [storageKey, actorID]);
  useLeaveGuard(busy || Boolean(pending), () => !redirecting.current && (lock.current || Boolean(pendingRef.current)));

  function setAttempt(value: Pending | null) {
    pendingRef.current = value;
    setPending(value);
  }

  async function submit() {
    if (lock.current || redirecting.current || !restoreComplete || storageInvalid) return;
    const previous = pendingRef.current;
    const scope = api.commandScope();
    const currentScope = () => mounted.current && providerPurchaseScope(scope, actorID) && api.commandScope() === scope;
    // A prior attempt is only observed through the read-only receipt route,
    // never replayed through purchase. Foreign actor-bound records stay locked.
    if (!currentScope() || (previous?.actor_id && previous.actor_id !== actorID)) return;
    if (!previous && (!allowNew || !term)) return;
    if (!previous && (invitation.state === 'checking' || invitation.state === 'invalid' || invitation.state === 'unavailable')) return;
    const manualCode = normalizeReferral(manual);
    if (!previous && invitation.state !== 'valid' && manual.trim() && !manualCode) {
      setError(new Error('کد معرفی باید ۴ تا ۴۰ حرف انگلیسی، عدد، خط تیره یا زیرخط باشد.'));
      return;
    }
    const body: SubscriptionPurchaseBody | undefined = term ? {
      offer_id: term.id,
      ...(invitation.state === 'valid' ? { invite_code: selection.invite } : manualCode ? { referral_code: manualCode } : {}),
    } : undefined;
    if (!previous && (!body || !term)) return;
    const attempt: Pending = previous ? { ...previous, possiblyCommitted: true } : {
      body: body!, key: commandKey(), actor_id: actorID, possiblyCommitted: true,
      snapshot: { price_rial: term!.price_rial, paid_months: term!.paid_months },
    };
    lock.current = true;
    setBusy(true);
    setError(null);
    try {
      // Verify the tab's actual durable record before creating/replaying any order.
      const current = readPendingSubscription(sessionStorage, storageKey);
      if (current.state === 'invalid' || (previous
        ? current.state !== 'pending' || !samePendingSubscription(current.attempt, previous)
        : current.state !== 'empty')) throw new Error('شناسهٔ سفارش قبلی تغییر کرده است. صفحه را دوباره باز کن.');
      if (!previous) persistPendingSubscription(sessionStorage, storageKey, attempt);
    } catch (cause) {
      setStorageInvalid(true);
      setError(cause instanceof Error ? cause : new Error('نگهداری امن شناسهٔ سفارش ممکن نیست.'));
      lock.current = false; setBusy(false); return;
    }
    if (!currentScope()) { lock.current = false; if(mounted.current){setStorageInvalid(true);setBusy(false);} return; }
    setAttempt(attempt);
    try {
      let result: Purchase;
      if (previous) {
        const observed=await api.call<unknown>('/v1/provider/subscription/purchase-receipt',{method:'POST',body:attempt.body,key:attempt.key});
        if (!currentScope()) return;
        const receipt=parsePurchaseReceipt(observed);
        if (!receipt || receipt.state!=='committed') {
          setError(new Error(receipt?.state==='key_reused' ? 'رسید با اطلاعات سفارش قبلی مطابقت ندارد. سفارش تازه ثبت نکن.' : 'نتیجهٔ سفارش هنوز تأیید نشده است. همین رسید را دوباره بررسی کن.'));
          return;
        }
        result=receipt;
      } else {
        result=await api.call<Purchase>('/v1/provider/subscription/purchase',{method:'POST',body:attempt.body,key:attempt.key});
      }
      if (!currentScope()) return;
      if (!opaqueResourceID(result?.order_id) || !opaqueResourceID(result?.payment_id)) {
        throw new RequestError(200, { code: 'request.invalid_response', request_id: '', message: 'نتیجهٔ ثبت سفارش هنوز مشخص نیست. همین سفارش را دوباره بررسی کن.' }, null, true);
      }
      try {
        clearPendingSubscription(sessionStorage, storageKey, attempt);
        setAttempt(null);
      } catch {
        // The verified payment link remains safe; don't unlock a new order.
        setStorageInvalid(true);
      }
      redirecting.current = true;
      const destination = '/payment/?' + new URLSearchParams({ realm: 'provider', id: result.payment_id, ...(!previous ? {start:'1'} : {}) });
      setPaymentURL(destination);
      try { window.location.assign(destination); }
      catch { setError(new Error('سفارش ثبت شد، اما صفحهٔ پرداخت باز نشد. از همین لینک ادامه بده.')); }
    } catch (cause) {
      if (!currentScope()) return;
      const value = cause instanceof Error ? cause : new Error('نتیجهٔ ثبت سفارش مشخص نیست.');
      const uncertain = !(value instanceof RequestError) || value.outcomeUnknown || value.code === 'command.in_flight';
      if (!uncertain && !previous && value instanceof RequestError && ['subscription.referral_invalid','subscription.price_stale'].includes(value.code)) {
        try { clearPendingSubscription(sessionStorage, storageKey, attempt); setAttempt(null); }
        catch { setStorageInvalid(true); }
        if (attempt.body.invite_code && value.code === 'subscription.referral_invalid') invitation.invalidate();
      }
      setError(value.name === 'AbortError' ? new Error('نتیجهٔ ثبت سفارش مشخص نیست. دوباره همین سفارش را بررسی کن.') : value);
    } finally {
      lock.current = false;
      if (mounted.current) { setBusy(false); if(!currentScope())setStorageInvalid(true); }
    }
  }

  if (!restoreComplete || (!allowNew && !pending && !storageInvalid && !paymentURL)) return null;
  const price = storageInvalid || paymentURL || (pending && !pending.actor_id) ? undefined : pending ? pending.snapshot?.price_rial ?? pending.body.expected_price_rial : term?.price_rial;
  const months = storageInvalid || paymentURL || (pending && !pending.actor_id) ? undefined : pending ? pending.snapshot?.paid_months : term?.paid_months;
  const amount = price ? money(price) : 'مبلغ اصلی در دسترس نیست';
  const showOptions = allowNew && !pending && !paymentURL && !storageInvalid;
  return <section className="subscription-purchase" aria-labelledby="pro-checkout-title">
    <div className="subscription-purchase-title"><span><CreditCard size={22} aria-hidden="true"/></span><div><h2 id="pro-checkout-title">{heading}</h2><p>{pending ? 'فقط نتیجهٔ سفارش قبلی را بررسی کن.' : 'مدت اشتراک را انتخاب کن. تمدید خودکار نیست.'}</p></div></div>
    <form className="subscription-purchase-grid" onSubmit={event => { event.preventDefault(); void submit(); }}>
      <div className="subscription-purchase-options">
        {showOptions ? <fieldset disabled={busy} className="subscription-term-selector">
          <legend>مدت اشتراک</legend>
          <div className="subscription-term-grid">{terms.map(item => <label key={item.id} className="subscription-term-choice">
            <input type="radio" name="pro-term" value={item.id} checked={item.id === term?.id}
              onChange={() => { setOffer(item.id); setError(null); }}/>
            <span><strong>{item.paid_months.toLocaleString('fa-IR')} ماه</strong><small>{money(item.price_rial)}</small></span>
          </label>)}</div>
        </fieldset> : null}
        {showOptions && invitation.state === 'valid' ? <p className="subscription-invite applied" role="status"><BadgeCheck size={18} aria-hidden="true"/> معرفی از لینک دعوت اعمال شد.</p> : null}
        {showOptions && invitation.state === 'checking' ? <p className="subscription-invite" role="status">در حال بررسی لینک دعوت…</p> : null}
        {showOptions && (invitation.state === 'invalid' || invitation.state === 'unavailable') ? <div className="subscription-invite" role="status">
          <p>{invitation.state === 'invalid' ? 'این لینک دعوت معتبر یا فعال نیست.' : 'اعتبار لینک دعوت هنوز مشخص نیست.'}</p>
          <div className="subscription-actions">
            {invitation.state === 'unavailable' ? <Button type="button" variant="outline" onClick={invitation.retry}>بررسی دوبارهٔ لینک</Button> : null}
            <Button type="button" variant="ghost" onClick={invitation.disregard}>ادامه بدون لینک دعوت</Button>
          </div>
        </div> : null}
        {showOptions && invitation.state === 'none' ? <details className="subscription-referral">
          <summary>کد معرفی دارم <span>اختیاری</span></summary>
          <label htmlFor="subscription-referral-code">کد معرفی</label>
          <input id="subscription-referral-code" value={manual} maxLength={40} dir="ltr" autoCapitalize="none" autoComplete="off" spellCheck={false}
            disabled={busy} onChange={event => { setManual(event.target.value); setError(null); }}/>
        </details> : null}
      </div>
      <aside className="subscription-invoice" aria-label="خلاصهٔ سفارش">
        <p>خلاصهٔ سفارش</p>
        <dl><div><dt>دورهٔ پرو</dt><dd>{months ? months.toLocaleString('fa-IR') + ' ماه' : 'مدت اصلی در دسترس نیست'}</dd></div><div><dt>{pending || paymentURL ? "مبلغ تلاش قبلی (تأیید نشده)" : "مبلغ قابل پرداخت"}</dt><dd><bdi>{amount}</bdi></dd></div></dl>
        {paymentURL ? <Button asChild><a href={paymentURL}>مشاهدهٔ وضعیت پرداخت همین سفارش</a></Button>
          : storageInvalid ? null : <Button type="submit" loading={busy} loadingLabel={pending ? "در حال بررسی رسید…" : "در حال ثبت سفارش…"}
              disabled={storageInvalid || !restoreComplete || (!pending && (!allowNew || !term)) || (!pending && invitation.state !== 'none' && invitation.state !== 'valid')}>
              <ShieldCheck aria-hidden="true"/>{pending ? 'بررسی همان سفارش' : 'ادامه به درگاه پرداخت'}
            </Button>}
        {pending && !busy ? <small role="status">فقط رسید سفارش قبلی بررسی می‌شود؛ سفارش تازه یا پرداخت جدید ثبت نمی‌شود.</small> : null}
        {storageInvalid ? <p role="alert">اطلاعات سفارش قبلی قابل تأیید نیست. برای جلوگیری از خرید تکراری، ابتدا تاریخچهٔ سفارش‌ها را بررسی کن و صفحه را دوباره باز کن.</p> : null}
        <RequestState error={error}/>
      </aside>
    </form>
  </section>;
}
