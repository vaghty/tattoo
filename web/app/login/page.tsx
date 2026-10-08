import { LoadingPanel } from '@/components/ui/loading';
import { Suspense } from 'react';
import Login from '@/components/auth/login';
export const metadata={title:'ورود | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<main id="main"><h1 className="sr-only">ورود به وقتی</h1><LoadingPanel label="در حال آماده‌سازی…" minHeight="70svh"/></main>}><Login/></Suspense>}
