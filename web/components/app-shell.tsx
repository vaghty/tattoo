"use client";
import Link from "next/link";
import { ThemeToggle } from './ui/theme-toggle';


// Navigation is supplied by the completed feature: never render future routes.
export function AppShell({ title, children, links = [], customer = false, navigation, homeHref }: { title: string; children: React.ReactNode; customer?: boolean; navigation?: React.ReactNode; homeHref?: string; links?: { href: string; label: string; current?: boolean }[] }) {
  return <div className={'app-shell'+(customer?' customer-shell':'')}>
    <header className="app-header"><Link className="brand" href={homeHref??(customer?'/discover/':'/')} aria-label="صفحهٔ اصلی وقتی"><img src="/logo.svg" alt="" width={40} height={40} /><span>وقتی</span></Link><div className="app-header-actions"><h1>{title}</h1><ThemeToggle/></div></header>
    <main id="main" className="app-main">{children}</main>
    {navigation??(links.length ? <nav className="app-nav" aria-label="منوی اصلی">{links.map(link => <Link key={link.href} href={link.href} aria-current={link.current ? "page" : undefined}>{link.label}</Link>)}</nav> : null)}
  </div>;
}
