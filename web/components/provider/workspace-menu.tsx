"use client";

import { PROVIDER_SERVICES_HREF, PROVIDER_SERVICES_LABEL, PROVIDER_REQUESTS_HREF, PROVIDER_SETUP_HREF, PROVIDER_REPORTS_HREF } from '@/lib/provider/links';
import { useState } from 'react';
import Link from 'next/link';
import {
  CalendarClock, ChartNoAxesCombined, ChevronLeft, Clock3, CreditCard, Gift,
  Menu, MessageSquare, PencilLine, Scissors, Settings2, Users,
} from 'lucide-react';
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { AccountSwitch } from '@/components/auth/account-switch';

const accountGroup = 'حساب و صفحه';
const groups = [
  { title: accountGroup, links: [
    ['/provider/account/', 'حساب و تنظیمات', Settings2],
    [PROVIDER_SETUP_HREF, 'ویرایش صفحهٔ کسب‌وکار', PencilLine],
  ] },
  { title: 'مدیریت کسب‌وکار', links: [
    [PROVIDER_REQUESTS_HREF, 'درخواست‌های نوبت', CalendarClock],
    ['/provider/calendar/history/', 'تاریخچهٔ نوبت‌ها', CalendarClock],
    ['/provider/clients/', 'مشتری‌ها', Users],
    ['/provider/hours/', 'ساعت کاری', Clock3],
    [PROVIDER_SERVICES_HREF, PROVIDER_SERVICES_LABEL, Scissors],
    [PROVIDER_REPORTS_HREF, 'گزارش‌ها', ChartNoAxesCombined],
    ['/provider/offers/', 'پیشنهادها و تخفیف‌ها', Gift],
  ] },
  { title: 'اشتراک و ارتباط', links: [
    ['/provider/subscription/', 'اشتراک من', CreditCard],
    ['/provider/campaigns/', 'پیامک', MessageSquare],
  ] },
] as const;

export function WorkspaceMenu({ active, studio=false }: { active: string; studio?:boolean }) {
  const [open, setOpen] = useState(false);
  return <Dialog open={open} onOpenChange={setOpen}>
    <DialogTrigger asChild>
      <button type="button" className="provider-menu-trigger" aria-label="تنظیمات و مدیریت">
        <Menu size={23} strokeWidth={2} aria-hidden="true"/>
      </button>
    </DialogTrigger>
    <DialogContent className="provider-settings-dialog">
      <DialogTitle>تنظیمات و مدیریت</DialogTitle>
      <DialogDescription>ابزارهای کسب‌وکار و تنظیمات حساب.</DialogDescription>
      {groups.map(({ title, links }) => <nav key={title} aria-label={title} className="provider-menu-group">
        <h3>{title}</h3>
        <ul>
          {open && title === accountGroup ? <AccountSwitch current="provider" onNavigate={() => setOpen(false)}/> : null}
          {links.filter(([href])=>!studio||![PROVIDER_SERVICES_HREF,'/provider/offers/','/provider/hours/'].includes(href)).map(([href, label, Icon]) => <li key={href}>
          <Link href={href} prefetch={false} onNavigate={() => setOpen(false)} aria-current={active === href ? 'page' : undefined}>
            <Icon size={20} aria-hidden="true"/><span>{studio && href===PROVIDER_SETUP_HREF?'صفحه و پرسش‌های استودیو':label}</span>
            <ChevronLeft size={17} aria-hidden="true"/>
          </Link>
        </li>)}
        </ul>
      </nav>)}
      <section className="provider-menu-group" aria-labelledby="provider-appearance-group">
        <h3 id="provider-appearance-group">ظاهر و راهنما</h3>
        <div className="provider-menu-appearance"><span>ظاهر برنامه</span><ThemeToggle/></div>
        <Link className="provider-menu-about" href="/landing/" prefetch={false} onNavigate={() => setOpen(false)}>دربارهٔ وقتی</Link>
      </section>
    </DialogContent>
  </Dialog>;
}
