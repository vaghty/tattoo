"use client";

import { lazy, Suspense } from 'react';
import { useSearchParams } from 'next/navigation';
import { LoadingPanel } from '@/components/ui/loading';
import { Button } from '@/components/ui/button';
import { PlanComparison } from '@/components/subscription/plan-comparison';
import { usePublicPlans } from '@/components/subscription/use-public-plans';
import { checkoutURL, readCheckoutSelection } from '@/lib/checkout-links';
import { dynamicVersion } from '@/lib/catalogue-version';
const DynamicPlanComparison = lazy(() => import(/* webpackChunkName: "pro-preview" */ '@/components/subscription/dynamic-plan-comparison').then(m => ({ default: m.DynamicPlanComparison })));
const RequestState = lazy(() => import('@/components/ui/request-state').then(module => ({ default: module.RequestState })));

export function PricingCatalogue() {
  return <Suspense fallback={<LoadingPanel label="در حال دریافت تعرفه‌های اشتراک…" minHeight={240}/>}>
    <CatalogueWithReferral/>
  </Suspense>;
}

function CatalogueWithReferral() {
  const { invite, invalidInvite } = readCheckoutSelection(useSearchParams());
  const { catalogue, error, loading, retry } = usePublicPlans();
  return <section className="mkt-catalogue" aria-labelledby="basic-terms-title" aria-busy={loading}>
    <div className="mkt-catalogue-heading"><h2 id="basic-terms-title">مقایسهٔ طرح‌ها</h2></div>
    {loading ? <LoadingPanel label="در حال دریافت تعرفه‌های اشتراک…" minHeight={240}/>
      : error ? <Suspense fallback={<p role="alert">{error.message}</p>}><RequestState error={error} retry={retry}/></Suspense>
        : catalogue ? <>
            {invalidInvite && <p role="status">این لینک دعوت معتبر نیست. می‌توانی بدون آن ادامه بدهی.</p>}
            {catalogue.catalogue_version === dynamicVersion ? <><Suspense fallback={<LoadingPanel label="در حال دریافت تعرفه‌های اشتراک…" minHeight={240}/>}><DynamicPlanComparison catalogue={catalogue} basicAction={<a className="mkt-text-link" href="/provider/setup/">شروع راه‌اندازی</a>}/></Suspense><p><a className="mkt-text-link" href={checkoutURL({offer:'',invite})}>مشاهدهٔ وضعیت اشتراک</a></p></> : <PlanComparison priceRial={catalogue.pro[0]?.price_rial} closed={!catalogue.sales_enabled}
              basicAction={<a className="mkt-text-link" href="/provider/setup/">شروع راه‌اندازی</a>}
              proAction={catalogue.sales_enabled
                ? <Button asChild><a href={checkoutURL({ offer: catalogue.pro[0].id, invite })}>
                    {invalidInvite ? 'ادامهٔ خرید پرو بدون لینک دعوت' : 'انتخاب مدت و خرید پرو'}
                  </a></Button>
                : <a className="mkt-text-link" href={checkoutURL({ offer: '', invite })}>مشاهدهٔ وضعیت اشتراک</a>}/>}
          </> : null}
  </section>;
}
