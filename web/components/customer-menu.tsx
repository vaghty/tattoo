"use client";

import { useState } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { CalendarClock, ChevronLeft, CircleHelp, Info, Menu, Settings2 } from 'lucide-react';
import { AccountSwitch } from '@/components/auth/account-switch';
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from '@/components/ui/dialog';

const links = [
  ['/account/', 'حساب و تنظیمات', Settings2],
  ['/booking/?request=list', 'درخواست‌های نوبت من', CalendarClock],
  ['/help/', 'راهنمای وقتی', CircleHelp],
  ['/landing/', 'دربارهٔ وقتی', Info],
] as const;

export function CustomerMenu() {
  const [open, setOpen] = useState(false);
  const path = usePathname();
  const close = () => setOpen(false);
  return <Dialog open={open} onOpenChange={setOpen}>
    <DialogTrigger asChild>
      <button type="button" className="customer-menu-trigger" aria-label="منوی مشتری">
        <Menu size={23} strokeWidth={2} aria-hidden="true"/>
      </button>
    </DialogTrigger>
    <DialogContent className="customer-settings-dialog">
      <DialogTitle>حساب و تنظیمات مشتری</DialogTitle>
      <DialogDescription>حساب، درخواست‌های نوبت و راهنما.</DialogDescription>
      <nav className="customer-menu-links" aria-label="حساب و راهنمای مشتری">
        <ul>
          {open ? <AccountSwitch current="customer" onNavigate={close}/> : null}
          {links.map(([href, label, Icon]) => <li key={href}>
            <Link href={href} prefetch={false} onNavigate={close} aria-current={path === href ? 'page' : undefined}>
              <Icon size={20} aria-hidden="true"/><span>{label}</span><ChevronLeft size={17} aria-hidden="true"/>
            </Link>
          </li>)}
        </ul>
      </nav>
    </DialogContent>
  </Dialog>;
}
