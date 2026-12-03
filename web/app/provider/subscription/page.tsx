import { Suspense } from 'react';
import { SessionLoading } from '@/components/ui/loading';
import { SubscriptionStatus } from '@/components/subscription/status';

export const metadata = { title: 'اشتراک من | وقتی', robots: { index: false, follow: false } };
export default function Page() { return <Suspense fallback={<SessionLoading/>}><SubscriptionStatus/></Suspense>; }
