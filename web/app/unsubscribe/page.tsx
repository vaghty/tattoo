import { Suspense } from 'react';
import { SessionLoading } from '@/components/ui/loading';
import { Unsubscribe } from '@/components/money/unsubscribe';
export default function Page(){return <Suspense fallback={<SessionLoading/>}><Unsubscribe/></Suspense>}
