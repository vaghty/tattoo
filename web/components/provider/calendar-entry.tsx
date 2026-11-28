"use client";
import dynamic from 'next/dynamic';
import { LoadingPanel } from '@/components/ui/loading';
import { ProviderGate } from './shell';

const Calendar = dynamic(() => import('./calendar').then(module => module.Calendar), {
  ssr: false,
  loading: () => <LoadingPanel label="در حال خواندن تقویم…"/>,
});

export function CalendarScreen({ guest }: { dashboard?: boolean; guest?: React.ReactNode }) {
 return <ProviderGate title="تقویم نوبت‌ها" guest={guest} active="/provider/calendar/">{ctx => <Calendar ctx={ctx}/>}</ProviderGate>;
}
