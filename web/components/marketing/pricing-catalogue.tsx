"use client";

import { lazy, Suspense } from 'react';
import { LoadingPanel } from '@/components/ui/loading';
import { Button } from '@/components/ui/button';
import { PlanComparison } from '@/components/subscription/plan-comparison';
import { usePublicPlans } from '@/components/subscription/use-public-plans';
import { checkoutURL } from '@/lib/subscription';
const RequestState = lazy(() => import('@/components/ui/request-state').then(module => ({ default: module.RequestState })));

export function PricingCatalogue() {
  const { catalogue, error, loading, retry } = usePublicPlans();
  return <section className="mkt-catalogue" aria-labelledby="basic-terms-title" aria-busy={loading}>
    <div className="mkt-catalogue-heading"><h2 id="basic-terms-title">مقایسهٔ طرح‌ها</h2></div>
    {loading ? <LoadingPanel label="در حال دریافت تعرفه‌های اشتراک…" minHeight={240}/>
      : error ? <Suspense fallback={<p role="alert">{error.message}</p>}><RequestState error={error} retry={retry}/></Suspense>
        : catalogue ? <PlanComparison priceRial={catalogue.pro[0].price_rial} closed={!catalogue.sales_enabled}
            basicAction={<a className="mkt-text-link" href="/provider/setup/">راه‌اندازی رایگان</a>}
            proAction={catalogue.sales_enabled
              ? <Button asChild><a href={checkoutURL({ offer: catalogue.pro[0].id, invite: '' })}>انتخاب مدت و خرید پرو</a></Button>
              : <a className="mkt-text-link" href={checkoutURL()}>مشاهدهٔ وضعیت اشتراک</a>}/>
          : null}
  </section>;
}
