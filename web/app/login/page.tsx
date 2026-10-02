import { Suspense } from 'react';
import Login from '@/components/auth/login';
export const metadata={title:'ورود | وقتی',robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<main id="main"><h1>ورود به وقتی</h1><p>در حال آماده‌سازی…</p></main>}><Login/></Suspense>}
