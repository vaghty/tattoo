import { Suspense } from 'react';
import { BookingJourney } from '@/components/booking/journey';
export const metadata={title:'رزرو نوبت | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<main id="main" className="client-empty"><h1>رزرو نوبت</h1><p role="status">در حال آماده‌سازی رزرو…</p></main>}><BookingJourney/></Suspense>}
