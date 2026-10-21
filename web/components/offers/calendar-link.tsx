import Link from 'next/link';
import { Button } from '@/components/ui/button';
export function SlotOfferLink({selection}:{selection:{date:string;start:string;end:string}}){const at=(time:string)=>new Date(selection.date+'T'+time+':00+03:30').toISOString();return <Button asChild variant="outline"><Link href={'/provider/offers/?'+new URLSearchParams({slot_start:at(selection.start),slot_end:at(selection.end)})}>ایجاد تخفیف برای این زمان</Link></Button>}
