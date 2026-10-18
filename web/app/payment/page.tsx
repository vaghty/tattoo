import { Suspense } from 'react';
import { SessionLoading } from '@/components/ui/loading';
import { PaymentPage } from '@/components/money/payment';
export const metadata={title:'وضعیت پرداخت | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<SessionLoading/>}><PaymentPage/></Suspense>}
