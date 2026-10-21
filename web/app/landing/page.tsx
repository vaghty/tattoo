import type { Metadata } from 'next';
import { MarketingHome } from '@/components/marketing/home';

export const metadata: Metadata = {
  title: 'وقتی | نوبت‌دهی آنلاین رایگان برای آرایشگرها',
  description: 'صفحهٔ اختصاصی آرایشگاه، رزرو آنلاین، تقویم و مدیریت مشتری‌ها. خدمات و ساعت کاری دست خودت؛ ابزارهای پایه رایگان و پیامک تبلیغاتی اختیاری.',
  alternates: { canonical: '/landing/' },
  openGraph: { title: 'نمونه‌کارت را نشان بده. نوبت‌ها را آنلاین بگیر. | وقتی', description: 'صفحهٔ حرفه‌ای، نمونه‌کار و رزرو آنلاین برای آرایشگرها؛ با ابزارهای پایهٔ رایگان.', url: '/landing/', locale: 'fa_IR', type: 'website' },
};
export default MarketingHome;
