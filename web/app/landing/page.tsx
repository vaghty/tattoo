import type { Metadata } from 'next';
import { MarketingHome } from '@/components/marketing/home';

const path = '/landing/';
const title = 'وقتی | نوبت‌دهی آنلاین رایگان برای آرایشگرها';
const description = 'خدمات، نمونه‌کارها و وقت‌های آزادت را در صفحهٔ آرایشگاهت بگذار. رزرو آنلاین، تقویم و دفتر مشتری‌ها در طرح پایهٔ رایگان وقتی.';

export const metadata: Metadata = {
  title,
  description,
  alternates: { canonical: path },
  openGraph: {
    title,
    description,
    url: path,
    siteName: 'وقتی',
    locale: 'fa_IR',
    type: 'website',
  },
};

export default MarketingHome;
