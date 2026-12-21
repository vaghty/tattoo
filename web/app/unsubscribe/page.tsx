import { Suspense } from 'react';
import { SessionLoading } from '@/components/ui/loading';
import { Unsubscribe } from '@/components/money/unsubscribe';
export const metadata={title:'لغو پیامک تبلیغاتی | وقتی',referrer:'no-referrer' as const,robots:{index:false,follow:false}};
export default function Page(){return <Suspense fallback={<SessionLoading/>}><Unsubscribe/></Suspense>}
