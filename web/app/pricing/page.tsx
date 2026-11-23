import type { Metadata } from 'next';
import '@/components/marketing/articles.css';
import { MarketingFrame } from '@/components/marketing/frame';
import { PlanInterest } from '@/components/marketing/plan-interest';
import { PricingCatalogue } from '@/components/marketing/pricing-catalogue';

export const metadata: Metadata = { title: 'طرح پایه و پرو | وقتی', description: 'تعرفه و امکانات طرح پایهٔ رایگان و پرو ماهانهٔ وقتی برای کسب‌وکارها.', alternates: { canonical: '/pricing/' } };

export default function Pricing() {
  return <MarketingFrame active="pricing"><main id="main" className="mkt-shell">
    <div className="mkt-page-intro"><h1>اشتراک کسب‌وکار</h1><a className="mkt-text-link" href="/provider/subscription/">وضعیت اشتراک من</a></div>
    <PricingCatalogue/>
    {(['pro', 'enterprise'] as const).map(plan => <details key={plan} className="mkt-legacy-interest" id={plan}><summary>مدیریت علاقه‌مندی پیشین به طرح {plan === 'pro' ? 'پرو' : 'سازمانی'}</summary><PlanInterest plan={plan} withdrawOnly/></details>)}
  </main></MarketingFrame>;
}
