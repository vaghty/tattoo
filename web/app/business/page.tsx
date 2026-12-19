import { LoadingPanel } from '@/components/ui/loading';
import { Suspense } from 'react';
import { PublicBusiness } from '@/components/public/business';
export const metadata={title:'صفحهٔ کسب‌وکار | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<main id="main"><h1 className="sr-only">صفحهٔ کسب‌وکار</h1><LoadingPanel label="در حال آماده‌سازی…" minHeight="70svh"/></main>}><PublicBusiness/></Suspense>}
