"use client";

import { useEffect, useRef, useState } from 'react';
import { BadgeCheck, CreditCard, ShieldCheck } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import type { SessionAPI } from '@/components/auth/session-provider';
import { commandKey, createClient, RequestError } from '@/lib/api/client';
import { money } from '@/lib/money-format';
import { normalizeReferral, opaqueResourceID, type CheckoutSelection, type PlanTerm } from '@/lib/subscription';
import './checkout.css';

type InviteState = 'none' | 'checking' | 'valid' | 'invalid' | 'unavailable';
type PurchaseInput = { offer_id: string; invite_code?: string; referral_code?: string };
type Pending = { key: string; body: PurchaseInput };
type Purchase = { order_id: string; payment_id: string };

function restorePending(name: string, terms: PlanTerm[]): Pending | null {
  try {
    const saved = JSON.parse(sessionStorage.getItem(name) ?? 'null') as Pending | null;
    if (!saved || typeof saved.key !== 'string' || !/^[\w-]{8,128}$/.test(saved.key)
      || !terms.some(term => term.id === saved.body?.offer_id)) return null;
    const { offer_id, invite_code, referral_code } = saved.body;
    if ((invite_code !== undefined && (typeof invite_code !== 'string' || !normalizeReferral(invite_code)))
      || (referral_code !== undefined && (typeof referral_code !== 'string' || !normalizeReferral(referral_code)))
      || (invite_code !== undefined && referral_code !== undefined)) return null;
    return { key: saved.key, body: { offer_id, ...(invite_code ? { invite_code } : referral_code ? { referral_code } : {}) } };
  } catch { return null; }
}

function persist(name: string, value: Pending | null) {
  try {
    if (value) sessionStorage.setItem(name, JSON.stringify(value));
    else sessionStorage.removeItem(name);
  } catch {
    // The mounted form still retains the original request when storage is disabled.
  }
}

function useInvitation(selection: CheckoutSelection) {
  const [disregarded, setDisregarded] = useState(false);
  const [revision, setRevision] = useState(0);
  const [state, setState] = useState<InviteState>(selection.invite ? 'checking' : selection.invalidInvite ? 'invalid' : 'none');
  useEffect(() => {
    if (disregarded || !selection.invite) return;
    const controller = new AbortController();
    const client = createClient();
    setState('checking');
    const query = new URLSearchParams({ code: selection.invite });
    void client.request<{ valid: boolean }>('/v1/public/plans/referral?' + query, { signal: controller.signal }).then(result => {
      if (!controller.signal.aborted) setState(typeof result?.valid !== 'boolean' ? 'unavailable' : result.valid ? 'valid' : 'invalid');
    }).catch(() => { if (!controller.signal.aborted) setState('unavailable'); });
    return () => { controller.abort(); client.dispose(); };
  }, [selection.invite, disregarded, revision]);

  return { state: disregarded ? 'none' as const : state, disregard: () => setDisregarded(true), retry: () => setRevision(n => n + 1), invalidate: () => setState('invalid') };
}

export function ProCheckout({ api, businessID, terms, selection, renewing }: {
  api: SessionAPI; businessID: string; terms: PlanTerm[]; selection: CheckoutSelection; renewing: boolean;
}) {
  const storageKey = 'vaghty-pro-order:' + businessID;
  const [restoreComplete, setRestoreComplete] = useState(false);
  const [pending, setPending] = useState<Pending | null>(null);
  const pendingRef = useRef<Pending | null>(null);
  const lock = useRef(false);
  const redirecting = useRef(false);
  const [paymentURL, setPaymentURL] = useState('');
  const [offer, setOffer] = useState(terms.some(term => term.id === selection.offer) ? selection.offer : terms[0].id);
  const [manual, setManual] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const invitation = useInvitation(selection);
  const term = terms.find(term => term.id === offer) ?? terms[0];
  const heading = renewing ? 'تمدید اشتراک پرو' : 'خرید اشتراک پرو';

  useEffect(() => {
    const previous = restorePending(storageKey, terms);
    pendingRef.current = previous;
    setPending(previous);
    if (previous) setOffer(previous.body.offer_id);
    setRestoreComplete(true);
  }, [storageKey, terms]);
  useLeaveGuard(busy || Boolean(pending), () => !redirecting.current && (lock.current || Boolean(pendingRef.current)));

  function setAttempt(value: Pending | null) {
    pendingRef.current = value;
    setPending(value);
    persist(storageKey, value);
  }

  async function submit() {
    if (lock.current || redirecting.current || !restoreComplete) return;
    const previous = pendingRef.current;
    if (!previous && (invitation.state === 'checking' || invitation.state === 'invalid' || invitation.state === 'unavailable')) return;
    const manualCode = normalizeReferral(manual);
    if (!previous && invitation.state !== 'valid' && manual.trim() && !manualCode) {
      setError(new Error('کد معرفی باید ۴ تا ۴۰ حرف انگلیسی، عدد، خط تیره یا زیرخط باشد.'));
      return;
    }
    const body: PurchaseInput = {
      offer_id: term.id,
      ...(invitation.state === 'valid' ? { invite_code: selection.invite } : manualCode ? { referral_code: manualCode } : {}),
    };
    const attempt = previous ?? { body, key: commandKey() };
    lock.current = true;
    setBusy(true);
    setError(null);
    setAttempt(attempt);
    try {
      const result = await api.call<Purchase>('/v1/provider/subscription/purchase', { method: 'POST', body: attempt.body, key: attempt.key });
      if (!opaqueResourceID(result?.order_id) || !opaqueResourceID(result?.payment_id)) {
        throw new RequestError(200, { code: 'request.invalid_response', request_id: '', message: 'نتیجهٔ ثبت سفارش هنوز مشخص نیست. همین سفارش را دوباره بررسی کن.' }, null, true);
      }
      setAttempt(null);
      redirecting.current = true;
      const destination = '/payment/?' + new URLSearchParams({ realm: 'provider', id: result.payment_id, start: '1' });
      setPaymentURL(destination);
      try { window.location.assign(destination); }
      catch { setError(new Error('سفارش ثبت شد، اما صفحهٔ پرداخت باز نشد. از همین لینک ادامه بده.')); }
    } catch (cause) {
      const value = cause instanceof Error ? cause : new Error('نتیجهٔ ثبت سفارش مشخص نیست.');
      const uncertain = !(value instanceof RequestError) || value.outcomeUnknown || value.code === 'command.in_flight';
      if (!uncertain) {
        setAttempt(null);
        if (attempt.body.invite_code && value.code === 'subscription.referral_invalid') invitation.invalidate();
      }
      setError(value.name === 'AbortError' ? new Error('نتیجهٔ ثبت سفارش مشخص نیست. دوباره همین سفارش را بررسی کن.') : value);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  }

  const amount = money(term.price_rial);
  return <section className="subscription-purchase" aria-labelledby="pro-checkout-title">
    <div className="subscription-purchase-title"><span><CreditCard size={22} aria-hidden="true"/></span><div><h2 id="pro-checkout-title">{heading}</h2><p>مدت اشتراک را انتخاب کن. تمدید خودکار نیست.</p></div></div>
    <form className="subscription-purchase-grid" onSubmit={event => { event.preventDefault(); void submit(); }}>
      <div className="subscription-purchase-options">
        <fieldset disabled={busy || Boolean(pending) || Boolean(paymentURL)} className="subscription-term-selector">
          <legend>مدت اشتراک</legend>
          <div className="subscription-term-grid">{terms.map(item => <label key={item.id} className="subscription-term-choice">
            <input type="radio" name="pro-term" value={item.id} checked={item.id === term.id}
              onChange={() => { setOffer(item.id); setError(null); }}/>
            <span><strong>{item.paid_months.toLocaleString('fa-IR')} ماه</strong><small>{money(item.price_rial)}</small></span>
          </label>)}</div>
        </fieldset>
        {!pending && !paymentURL && invitation.state === 'valid' ? <p className="subscription-invite applied" role="status"><BadgeCheck size={18} aria-hidden="true"/> معرفی از لینک دعوت اعمال شد.</p> : null}
        {!pending && !paymentURL && invitation.state === 'checking' ? <p className="subscription-invite" role="status">در حال بررسی لینک دعوت…</p> : null}
        {!pending && !paymentURL && (invitation.state === 'invalid' || invitation.state === 'unavailable') ? <div className="subscription-invite" role="status">
          <p>{invitation.state === 'invalid' ? 'این لینک دعوت معتبر یا فعال نیست.' : 'اعتبار لینک دعوت هنوز مشخص نیست.'}</p>
          <div className="subscription-actions">
            {invitation.state === 'unavailable' ? <Button type="button" variant="outline" onClick={invitation.retry}>بررسی دوبارهٔ لینک</Button> : null}
            <Button type="button" variant="ghost" onClick={invitation.disregard}>ادامه بدون لینک دعوت</Button>
          </div>
        </div> : null}
        {!pending && !paymentURL && invitation.state === 'none' ? <details className="subscription-referral">
          <summary>کد معرفی دارم <span>اختیاری</span></summary>
          <label htmlFor="subscription-referral-code">کد معرفی</label>
          <input id="subscription-referral-code" value={manual} maxLength={40} dir="ltr" autoCapitalize="none" autoComplete="off" spellCheck={false}
            disabled={busy} onChange={event => { setManual(event.target.value); setError(null); }}/>
        </details> : null}
      </div>
      <aside className="subscription-invoice" aria-label="خلاصهٔ سفارش">
        <p>خلاصهٔ سفارش</p>
        <dl><div><dt>دورهٔ پرو</dt><dd>{term.paid_months.toLocaleString('fa-IR')} ماه</dd></div><div><dt>مبلغ قابل پرداخت</dt><dd><bdi>{amount}</bdi></dd></div></dl>
        {paymentURL ? <Button asChild><a href={paymentURL}>ادامهٔ پرداخت همین سفارش</a></Button>
          : <Button type="submit" loading={busy} loadingLabel="در حال ثبت سفارش…"
              disabled={!restoreComplete || (!pending && invitation.state !== 'none' && invitation.state !== 'valid')}>
              <ShieldCheck aria-hidden="true"/>{pending ? 'بررسی همان سفارش' : 'ادامه به درگاه پرداخت'}
            </Button>}
        {pending && !busy ? <small role="status">برای جلوگیری از سفارش تکراری، نتیجهٔ همین درخواست را بررسی کن.</small> : null}
        <RequestState error={error}/>
      </aside>
    </form>
  </section>;
}
