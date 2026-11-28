"use client";

import { lazy, Suspense, useEffect, useState } from 'react';

const PlanInterest = lazy(() => import('./plan-interest').then(module => ({ default: module.PlanInterest })));

export function LegacyPlanInterest({ plan }: { plan: 'pro' | 'enterprise' }) {
  const [open, setOpen] = useState(false);
  const [visited, setVisited] = useState(false);
  useEffect(() => {
    if (new URLSearchParams(location.search).get('plan') === plan) setOpen(true);
  }, [plan]);
  return <details id={plan} open={open} className="mkt-legacy-interest" onToggle={event => {
    setOpen(event.currentTarget.open);
    if (event.currentTarget.open) setVisited(true);
  }}>
    <summary>مدیریت علاقه‌مندی پیشین به طرح {plan === 'pro' ? 'پرو' : 'سازمانی'}</summary>
    {open || visited ? <Suspense fallback={<p role="status">در حال بررسی حساب…</p>}>
      <PlanInterest plan={plan} withdrawOnly/>
    </Suspense> : null}
  </details>;
}
