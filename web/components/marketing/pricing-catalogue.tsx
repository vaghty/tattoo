"use client";

import { lazy, Suspense, useEffect, useState } from 'react';
import { createClient } from '@/lib/api/client';
import type { PublicPlans } from '@/lib/api/contract';
import { money } from '@/lib/money-format';
import { LoadingPanel } from '@/components/ui/loading';
const RequestState = lazy(() => import('@/components/ui/request-state').then(module => ({ default: module.RequestState })));

export function PricingCatalogue() {
  const [api] = useState(createClient);
  const [attempt, setAttempt] = useState(0);
  const [catalogue, setCatalogue] = useState<PublicPlans | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setError(null); setCatalogue(null);
    void api.request<PublicPlans>('/v1/public/plans', { signal: controller.signal }).then(result => {
      if (controller.signal.aborted) return;
      const terms = result?.terms;
      const basic = Array.isArray(terms) && terms.find(term => term?.id === 'basic-free');
      const pro = Array.isArray(terms) && terms.find(term => term?.id === 'pro-monthly-v1');
      if (result?.catalogue_version !== 'basic-pro-2026-11-21-v1' || result.sales_enabled !== false
        || !Array.isArray(terms) || terms.length !== 2
        || !basic || basic.plan !== 'basic' || basic.paid_months !== 0 || basic.price_rial !== '0'
        || !pro || pro.plan !== 'pro' || pro.paid_months !== 1 || pro.price_rial !== '9900000') {
        throw new Error('تعرفه‌ها دریافت نشدند. دوباره تلاش کن.');
      }
      setCatalogue({ ...result, terms: [...terms].sort((a, b) => a.paid_months - b.paid_months) });
    }).catch(cause => {
      if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause);
    }).finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => { controller.abort(); api.dispose(); };
  }, [api, attempt]);

  return <section className="mkt-catalogue" aria-labelledby="basic-terms-title" aria-busy={loading}>
    <div className="mkt-catalogue-heading"><h2 id="basic-terms-title">مقایسهٔ طرح‌ها</h2></div>
    {loading ? <LoadingPanel label="در حال دریافت تعرفه‌های اشتراک…" minHeight={240}/> : error ? <Suspense fallback={<p role="alert">{error.message}</p>}><RequestState error={error} retry={() => setAttempt(value => value + 1)}/></Suspense> : catalogue ? <div className="mkt-pricing-grid">
      {catalogue.terms.map(term => <article className="mkt-plan mkt-term" key={term.id}>
        <h3>{term.plan === 'basic' ? 'پایه' : 'پرو'}</h3>
        <p className="mkt-term-price">{term.plan === 'basic' ? 'رایگان' : <><bdi>{money(term.price_rial)}</bdi> در ماه</>}</p>
        <p>{term.plan === 'basic' ? 'بدون محدودیت زمانی. صفحهٔ کسب‌وکار، تقویم، مشتری‌ها و رزرو بدون بیعانه؛ هزینهٔ خدمت در محل پرداخت می‌شود.' : 'امکانات پایه به همراه امکان دریافت بیعانهٔ آنلاین برای کسب‌وکارهای واجد شرایط. خرید آنلاین پرو فعلاً فعال نیست.'}</p>
        <a className="mkt-text-link" href={term.plan === 'basic' ? '/provider/setup/' : '/provider/subscription/'}>{term.plan === 'basic' ? 'راه‌اندازی کسب‌وکار' : 'مشاهدهٔ وضعیت ارتقا به پرو'}</a>
      </article>)}
    </div> : null}
  </section>;
}
