import Link from "next/link";

// Navigation is supplied by the completed feature: never render future routes.
export function AppShell({ title, children, links = [] }: { title: string; children: React.ReactNode; links?: { href: string; label: string; current?: boolean }[] }) {
  return <div className="app-shell">
    <header className="app-header"><Link href="/" aria-label="صفحهٔ اصلی وقتی"><img src="/logo.svg" alt="" width={40} height={40} /></Link><h1>{title}</h1></header>
    <main id="main" className="app-main">{children}</main>
    {links.length ? <nav className="app-nav" aria-label="منوی اصلی">{links.map(link => <Link key={link.href} href={link.href} aria-current={link.current ? "page" : undefined}>{link.label}</Link>)}</nav> : null}
  </div>;
}
