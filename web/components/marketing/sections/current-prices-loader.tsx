'use client';

import { lazy, Suspense } from 'react';
const CurrentPrices = lazy(() => import(/* webpackChunkName: "pro-preview" */ '@/components/subscription/dynamic-plan-comparison').then(m=>({default:m.CurrentPrices})).catch(()=>({default:()=> <p className="mkt-caption" role="status">تعرفه‌های فعلی قابل دریافت نیست. دوباره تلاش کن.</p>})));
export function CurrentPricesLoader() {
  return <Suspense fallback={<p className="mkt-caption" role="status">در حال دریافت تعرفه‌های فعلی…</p>}><CurrentPrices/></Suspense>;
}
