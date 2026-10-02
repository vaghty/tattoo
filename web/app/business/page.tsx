import { Suspense } from 'react';
import { PublicBusiness } from '@/components/public/business';
import { AppShell } from '@/components/app-shell';
export const metadata={title:'صفحهٔ آرایشگاه | وقتی'};
export default function Page(){return <Suspense fallback={<AppShell title="صفحهٔ آرایشگاه"><p>در حال خواندن صفحه…</p></AppShell>}><PublicBusiness/></Suspense>}
