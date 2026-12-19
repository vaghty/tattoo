import { HomeEntry } from '@/components/provider/home-entry';
import Landing from './landing/page';
export const metadata={title:'وقتی | نوبت‌دهی آنلاین برای سالن‌ها و استودیوهای تتو',alternates:{canonical:'/landing/'}};
export default function Home(){return <HomeEntry guest={<Landing/>}/>;}
