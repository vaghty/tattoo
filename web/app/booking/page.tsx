import { LoadingPanel } from '@/components/ui/loading';
import { Suspense } from 'react';
import { BookingJourney } from '@/components/booking/journey';
export const metadata={title:'رزرو نوبت | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<main id="main"><h1 className="sr-only">رزرو نوبت</h1><LoadingPanel label="در حال آماده‌سازی…" minHeight="70svh"/></main>}><BookingJourney/></Suspense>}
