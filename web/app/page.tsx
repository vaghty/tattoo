import { HomeEntry } from '@/components/provider/home-entry';
import Landing from './landing/page';
export const metadata={title:'خانه | وقتی'};
export default function Home(){return <HomeEntry guest={<Landing/>}/>;}
