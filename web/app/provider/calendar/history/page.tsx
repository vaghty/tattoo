import { AppointmentHistoryScreen } from '@/components/provider/appointment-history';

export const metadata = {
  title: 'تاریخچهٔ نوبت‌ها | وقتی',
  robots: { index: false, follow: false },
};

export default function Page() {
  return <AppointmentHistoryScreen/>;
}
