import './marketing-home.css';
import { DeferredProductDemo } from '@/components/deferred-product-demo';
import { BookingWalkthrough } from './booking-walkthrough';
import { MarketingClose, MarketingFrame } from './frame';
import { ProductPoster } from './product-poster';
import { MarketingHeroCopy, MarketingStart } from './session-actions';
import { OutcomeStrip } from './sections/benefits';
import { BookingProof } from './sections/booking-proof';
import { CustomerRelationships } from './sections/customer-relationships';
import { DailyWorkflow } from './sections/daily-workflow';
import { LandingFAQ } from './sections/faq';
import { GettingStarted } from './sections/getting-started';
import { LandingHero } from './sections/hero';
import { PricingSummary } from './sections/pricing-summary';

export function MarketingHome() {
  return (
    <MarketingFrame landing>
      <main className="mkt-home-v2" id="main" tabIndex={-1}>
        <LandingHero copy={<MarketingHeroCopy/>} proof={<ProductPoster eager/>}/>
        <OutcomeStrip/>
        <BookingProof demo={<DeferredProductDemo><BookingWalkthrough/></DeferredProductDemo>}/>
        <DailyWorkflow/>
        <CustomerRelationships/>
        <GettingStarted><MarketingStart/></GettingStarted>
        <PricingSummary/>
        <LandingFAQ/>
        <MarketingClose/>
      </main>
    </MarketingFrame>
  );
}
