"use client";

import { useEffect, useRef, useState } from 'react';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError } from '@/lib/api/client';
import type { PlanInterest as Interest, PlanInterestList } from '@/lib/api/contract';

type Plan = Interest['plan'];

export function PlanInterest({ plan }: { plan: Plan }) {
  const { session, status, profile, suspended, error } = useSession('provider');
  useEffect(() => { void session.ensure(); }, [session]);
  if (status === 'unknown' || suspended) return <div className="mkt-plan-actions"><Button variant="outline" disabled>در حال بررسی حساب…</Button></div>;
  if (status === 'error') return <div className="mkt-plan-actions"><RequestState error={error} retry={() => void session.ensure(true)}/></div>;
  if (status !== 'authenticated' || !profile) return <div className="mkt-plan-actions"><Button asChild variant="outline"><a href={'/login/?next=' + encodeURIComponent('/pricing/?plan=' + plan)}>ورود برای ثبت علاقه‌مندی</a></Button><p>بعد از ورود، با انتخاب خودت علاقه‌مندی ثبت می‌شود.</p></div>;
  return <InterestAction key={profile.id + ':' + plan} api={session.api} plan={plan}/>;
}

function InterestAction({ api, plan }: { api: SessionAPI; plan: Plan }) {
  const [item, setItem] = useState<Interest | null>(null), [loading, setLoading] = useState(true), [busy, setBusy] = useState(false);
  const [error, setError] = useState<Error | null>(null), [notice, setNotice] = useState(''), [uncertain, setUncertain] = useState(false);
  const read = useRef<AbortController | null>(null), alive = useRef(true), lock = useRef(false);
  const action = useRef<HTMLButtonElement>(null), returnHandled = useRef(false);
  const intent = useRef<{ key: string; interested: boolean } | null>(null);
  useLeaveGuard(busy || uncertain);
  async function load() {
    read.current?.abort(); const controller = new AbortController(); read.current = controller;
    setLoading(true); setError(null);
    try {
      const result = await api.call<PlanInterestList>('/v1/provider/plan-interest', { fresh: true, signal: controller.signal });
      if (!alive.current || controller.signal.aborted) return;
      const found = result.items.find(value => value.plan === plan);
      if (!found) throw new Error('وضعیت این طرح دریافت نشد. دوباره بررسی کن.');
      setItem(found);
    } catch (cause) { if (alive.current && !controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause); }
    finally { if (alive.current && !controller.signal.aborted) setLoading(false); }
  }
  useEffect(() => { alive.current = true; void load(); return () => { alive.current = false; read.current?.abort(); }; }, [api, plan]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (loading || !item || returnHandled.current) return;
    returnHandled.current = true;
    if (new URLSearchParams(window.location.search).get('plan') === plan) {
      action.current?.focus({ preventScroll: true });
      document.getElementById(plan)?.scrollIntoView({ block: 'center' });
    }
  }, [loading, item, plan]);
  async function save() {
    if (lock.current || !item) return;
    lock.current = true; setBusy(true); setError(null); setNotice('');
    const attempt = intent.current ?? { key: commandKey(), interested: !item.interested }; intent.current = attempt;
    try {
      const result = await api.call<Interest>('/v1/provider/plan-interest/' + plan, { method: 'PUT', body: { interested: attempt.interested }, key: attempt.key });
      if (!alive.current) return;
      setItem(result); intent.current = null; setUncertain(false);
      setNotice(result.interested ? 'علاقه‌مندی‌ات ثبت شد. هنوز اشتراکی خریداری نشده است.' : 'علاقه‌مندی‌ات لغو شد.');
    } catch (cause) {
      if (!alive.current) return;
      const unknown = cause instanceof Error && cause.name === 'AbortError' || cause instanceof RequestError && (cause.outcomeUnknown || cause.code === 'command.in_flight');
      setUncertain(unknown);
      if (!unknown) intent.current = null;
      setError(unknown ? new Error('نتیجهٔ درخواست روشن نیست. با بررسی دوباره، همان درخواست پیگیری می‌شود.') : cause instanceof Error ? cause : new Error('ثبت انجام نشد. دوباره تلاش کن.'));
    } finally { lock.current = false; if (alive.current) setBusy(false); }
  }
  return <div className="mkt-plan-actions">
    <RequestState error={error} retry={!item ? () => void load() : undefined}/>
    <Button ref={action} variant="outline" disabled={loading || busy || !item} loading={busy} onClick={() => void save()}>{loading ? 'در حال دریافت وضعیت…' : uncertain ? 'بررسی نتیجهٔ درخواست' : item?.interested ? 'لغو علاقه‌مندی' : 'ثبت علاقه‌مندی'}</Button>
    {notice ? <p role="status">{notice}</p> : item?.interested ? <p>علاقه‌مندی این طرح برای حساب تو ثبت شده است.</p> : <p>فقط اعلام علاقه‌مندی؛ بدون خرید یا تعهد پرداخت.</p>}
  </div>;
}
