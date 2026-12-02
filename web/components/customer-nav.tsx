"use client";
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { CalendarDays, Search, UserRound, Gift } from 'lucide-react';

export function CustomerNav({origin=''}:{origin?:string}) {
  const pathname = usePathname();
  return <nav className="customer-nav" aria-label="منوی مشتری">{([
    ['/discover/', 'آرایشگاه‌ها', Search], ['/wallet/', 'نوبت‌های من', CalendarDays], ['/offers/', 'پیشنهادهای من', Gift], ['/account/', 'حساب من', UserRound],
  ] as const).map(([href, label, Icon]) => <Link key={href} href={origin + href} aria-current={pathname.replace(/\/$/, '') === href.slice(0, -1) ? 'page' : undefined}>
    <span className="customer-nav-icon"><Icon size={20} aria-hidden="true"/></span><span>{label}</span>
  </Link>)}</nav>;
}
