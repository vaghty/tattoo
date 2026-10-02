import { HomeScreen } from '@/components/provider/home';
import Landing from './landing/page';
export const metadata={title:'خانه | وقتی'};
export default function Home(){return <HomeScreen guest={<Landing/>}/>;}
