"use client";
import { lazy, Suspense, useEffect } from 'react';
import { useSession } from '@/components/auth/session-provider';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { PlanInterest as Interest } from '@/lib/api/contract';
type Plan = Interest['plan'];
const InterestAction = lazy(() => import('./interest-action'));

export function PlanInterest({ plan, withdrawOnly = false }: { plan: Plan; withdrawOnly?: boolean }) {
  const { session, status, profile, suspended, error } = useSession('provider');
  useEffect(() => { void session.ensure(); }, [session]);
  if (status === 'unknown' || suspended) return <div className="mkt-plan-actions"><Button variant="outline" disabled>در حال بررسی حساب…</Button></div>;
  if (status === 'error') return <div className="mkt-plan-actions"><RequestState error={error} retry={() => void session.ensure(true)}/></div>;
  if (status !== 'authenticated' || !profile) return <div className="mkt-plan-actions"><Button asChild variant="outline"><a href={'/login/?next=' + encodeURIComponent('/pricing/?plan=' + plan)}>{withdrawOnly ? 'ورود برای مدیریت علاقه‌مندی' : 'ورود برای ثبت علاقه‌مندی'}</a></Button><p>{withdrawOnly ? 'پس از ورود، می‌توانی علاقه‌مندی قبلی‌ات را لغو کنی.' : 'بعد از ورود، با انتخاب خودت علاقه‌مندی ثبت می‌شود.'}</p></div>;
  return <Suspense fallback={<div className="mkt-plan-actions"><Button variant="outline" disabled>در حال دریافت وضعیت…</Button></div>}><InterestAction key={profile.id + ':' + plan + ':' + withdrawOnly} api={session.api} plan={plan} withdrawOnly={withdrawOnly}/></Suspense>;
}
