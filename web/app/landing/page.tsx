import type { Metadata } from 'next';
import { MarketingHome } from '@/components/marketing/home';

const path = '/landing/';
const title = 'وقتی | نوبت‌دهی آنلاین برای سالن‌ها و استودیوهای تتو';
const description = 'نمونه‌کارهایت را معرفی کن و نوبت‌ها و درخواست‌های مشاوره را با اشتراک کسب‌وکار مدیریت کن.';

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
