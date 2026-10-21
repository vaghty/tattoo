import { Suspense } from 'react';
import { ProviderOffers } from '@/components/offers/provider';
import { SessionLoading } from '@/components/ui/loading';
export const metadata={title:'پیشنهادها و تخفیف‌ها | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<SessionLoading/>}><ProviderOffers/></Suspense>}
