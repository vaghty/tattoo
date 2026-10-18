"use client";
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { CalendarDays, Search, UserRound } from 'lucide-react';

export function CustomerNav({origin=''}:{origin?:string}) {
  const pathname = usePathname();
  return <nav className="customer-nav" aria-label="منوی مشتری">{([
    ['/discover/', 'آرایشگاه‌ها', Search], ['/wallet/', 'نوبت‌های من', CalendarDays], ['/account/', 'حساب من', UserRound],
  ] as const).map(([href, label, Icon]) => <Link key={href} href={origin+href} aria-current={pathname===href?'page':undefined}><Icon size={21}/><span>{label}</span></Link>)}</nav>;
}
