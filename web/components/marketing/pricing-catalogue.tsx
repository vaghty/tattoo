"use client";

import { useEffect, useState } from 'react';
import { createClient } from '@/lib/api/client';
import type { PublicPlans } from '@/lib/api/contract';
import { money } from '@/lib/money-format';
import { LoadingPanel } from '@/components/ui/loading';
import { RequestState } from '@/components/ui/request-state';
import { MarketingButton } from './action';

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
      if (!result?.catalogue_version || result.sales_enabled !== false || !Array.isArray(terms) || terms.length !== 4
        || terms.some(term => term?.plan !== 'basic' || typeof term.id !== 'string' || !term.id || ![1, 3, 6, 12].includes(term.paid_months) || typeof term.price_rial !== 'string' || !/^[1-9][0-9]*$/.test(term.price_rial))
        || new Set(terms.map(term => term.id)).size !== 4 || new Set(terms.map(term => term.paid_months)).size !== 4
        || result.promotion?.status !== 'pending_policy' || result.promotion.matching_months !== true
        || result.pro?.status !== 'future' || result.pro.purchasable !== false) {
        throw new Error('تعرفه‌ها دریافت نشدند. دوباره تلاش کن.');
      }
      setCatalogue({ ...result, terms: [...terms].sort((a, b) => a.paid_months - b.paid_months) });
    }).catch(cause => {
      if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause);
    }).finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => { controller.abort(); api.dispose(); };
  }, [api, attempt]);

  return <section className="mkt-catalogue" aria-labelledby="basic-terms-title" aria-busy={loading}>
    <div className="mkt-catalogue-heading"><h2 id="basic-terms-title">چهار دورهٔ اشتراک پایه</h2><p>مبلغ هر کارت، هزینهٔ کامل همان دوره است.</p></div>
    {loading ? <LoadingPanel label="در حال دریافت تعرفه‌های اشتراک…" minHeight={240}/> : error ? <RequestState error={error} retry={() => setAttempt(value => value + 1)}/> : catalogue ? <>
      <p className="mkt-purchase-status" id="subscription-sales-status">خرید آنلاین اشتراک در این صفحه هنوز فعال نیست. این تعرفه‌ها برای آشنایی با دوره‌ها هستند و پرداختی از این صفحه انجام نمی‌شود.</p>
      <div className="mkt-pricing-grid">
        {catalogue.terms.map(term => <article className="mkt-plan mkt-term" key={term.id} aria-labelledby={'term-' + term.id}>
          <h3 id={'term-' + term.id}>{term.paid_months.toLocaleString('fa-IR')} ماه اشتراک پایه</h3>
          <p className="mkt-term-price"><bdi>{money(term.price_rial)}</bdi></p>
          <p className="mkt-term-period">برای {term.paid_months.toLocaleString('fa-IR')} ماه خریداری‌شده</p>
          <p className="mkt-term-bonus">در طرح آغازین پیشنهادی: {term.paid_months.toLocaleString('fa-IR')} ماه هدیه</p>
          <MarketingButton disabled aria-describedby="subscription-sales-status launch-gift-status">خرید هنوز فعال نیست</MarketingButton>
        </article>)}
      </div>
      <aside className="mkt-launch-note" id="launch-gift-status" aria-labelledby="launch-gift-title"><h3 id="launch-gift-title">هدیهٔ آغازین؛ هنوز فعال نیست</h3><p>در طرح پیشنهادی، خریدهای واجد شرایط به تعداد ماه‌های خریداری‌شده، ماه هدیه می‌گیرند. تاریخ شروع و پایان، شرایط شمول و زمان فعال‌شدن هنوز اعلام نشده‌اند. این هدیه در حال حاضر قابل دریافت نیست.</p></aside>
    </> : null}
  </section>;
}
