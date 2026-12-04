"use client";
import Link from "next/link";
import { ThemeToggle } from './ui/theme-toggle';


export function AppShell({ title, children, links = [], customer = false, navigation, homeHref, headerActions }: { title: string; children: React.ReactNode; customer?: boolean; navigation?: React.ReactNode; headerActions?: React.ReactNode; homeHref?: string; links?: { href: string; label: string; current?: boolean }[] }) {
  return <div className={'app-shell'+(customer?' customer-shell':'')}>
    <header className="app-header">
      <div className="app-header-identity">
        <Link className="brand" href={homeHref ?? (customer ? '/discover/' : '/')} aria-label="صفحهٔ اصلی وقتی"><img src="/logo.svg" alt="" width={40} height={40}/><span>وقتی</span></Link>
        <h1>{title}</h1>
      </div>
      {headerActions ? <div className="app-header-notifications">{headerActions}<ThemeToggle/></div> : <ThemeToggle/>}
    </header>
    <main id="main" className="app-main">{children}</main>
    {navigation??(links.length ? <nav className="app-nav" aria-label="منوی اصلی">{links.map(link => <Link key={link.href} href={link.href} aria-current={link.current ? "page" : undefined}>{link.label}</Link>)}</nav> : null)}
  </div>;
}
