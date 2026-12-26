import type { Metadata } from 'next';
import '@/components/marketing/articles.css';
import { MarketingFrame } from '@/components/marketing/frame';
import { LegacyPlanInterest } from '@/components/marketing/legacy-plan-interest';
import { PricingCatalogue } from '@/components/marketing/pricing-catalogue';

export const metadata: Metadata = { title: 'طرح پایه و پرو | وقتی', description: 'تعرفه و امکانات طرح پایهٔ رایگان و دوره‌های پرو وقتی برای کسب‌وکارها.', alternates: { canonical: '/pricing/' } };

export default function Pricing() {
  return <MarketingFrame active="pricing"><main id="main" className="mkt-shell">
    <div className="mkt-page-intro"><h1>اشتراک کسب‌وکار</h1><a className="mkt-text-link" href="/provider/subscription/">وضعیت اشتراک من</a></div>
    <PricingCatalogue/>
    {(['pro', 'enterprise'] as const).map(plan => <LegacyPlanInterest key={plan} plan={plan}/>)}
  </main></MarketingFrame>;
}
