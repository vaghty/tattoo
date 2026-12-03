"use client";
import Link, { useLinkStatus } from 'next/link';
import { usePathname } from 'next/navigation';
import { CalendarDays, Search, UserRound, Gift } from 'lucide-react';
import './customer-nav.css';

const destinations = [
  ['/discover/', 'آرایشگاه‌ها', Search],
  ['/wallet/', 'نوبت‌های من', CalendarDays],
  ['/offers/', 'پیشنهادهای من', Gift, 'پیشنهادها'],
  ['/account/', 'حساب من', UserRound],
] as const;

function CustomerNavigationStatus() {
  const { pending } = useLinkStatus();
  return pending ? <span className="customer-nav-pending" role="status">
    <span className="sr-only">در حال باز کردن صفحه…</span>
  </span> : null;
}

export function CustomerNav({ origin = '' }: { origin?: string }) {
  const path = usePathname()?.replace(/\/$/, '');
  return <nav className="customer-nav customer-nav-social" aria-label="منوی مشتری">
    {destinations.map(([href, label, Icon, shortLabel]) =>
      <Link key={href} href={origin + href} aria-label={label} aria-current={path === href.slice(0, -1) ? 'page' : undefined}>
        <span className="customer-nav-icon"><Icon size={20} aria-hidden="true" /></span>
        <span className="customer-nav-label" aria-hidden="true">{shortLabel ?? label}</span>
        <CustomerNavigationStatus />
      </Link>
    )}
  </nav>;
}
