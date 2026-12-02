"use client";
import { Activity, useEffect, useRef } from 'react';
import Link, { useLinkStatus } from 'next/link';
import { useRouter } from 'next/navigation';
import { CalendarDays, ChartNoAxesCombined, Clock3, Gift, History, LayoutDashboard, MessageSquare, Scissors, Store, Users, Wallet } from 'lucide-react';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { SessionLoading } from '@/components/ui/loading';
import { ProfileMenu } from '@/components/auth/profile-menu';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { today } from '@/lib/format';
import { ProviderLive, useProviderLive } from './live';
import { useScrollPosition } from './use-scroll-position';
import dynamic from 'next/dynamic';
import './workspace.css';
const NotificationCenter = dynamic(() => import('./notification-center').then(m => m.NotificationCenter), { ssr: false, loading: () => <span className="inbox-placeholder" aria-hidden="true"/> });

export type ProviderContext = { profile: AuthProfile; workspace: Workspace; setWorkspace: (w: Workspace) => void; api: SessionAPI };
const links = [
  ['/', 'امروز', LayoutDashboard],
  ['/provider/calendar/', 'تقویم', CalendarDays],
  ['/provider/services/', 'خدمات', Scissors],
  ['/provider/profile/', 'صفحهٔ من', Store],
] as const;
const management = [
  ['/provider/calendar/history/', 'تاریخچهٔ نوبت‌ها', History],
  ['/provider/clients/', 'مشتری‌ها', Users],
  ['/provider/hours/', 'ساعت کاری', Clock3],
  ['/provider/reports/', 'گزارش‌ها', ChartNoAxesCombined],
  ['/provider/offers/', 'پیشنهادها و تخفیف‌ها', Gift],
  ['/provider/money/', 'کیف پول', Wallet],
  ['/provider/campaigns/', 'پیامک', MessageSquare],
] as const;

function primarySection(active: string) {
  if (links.some(([href]) => href === active)) return active;
  if (active.startsWith('/provider/calendar/') || active === '/provider/hours/') return '/provider/calendar/';
  return '/provider/profile/';
}

function WorkspaceNavigation({ active }: { active: string }) {
  const section = primarySection(active);
  return <aside className="provider-sidebar">
    <nav aria-label="ناوبری اصلی کسب‌وکار">{links.map(([href, label, Icon]) =>
      <Link key={href} href={href} aria-current={active === href ? 'page' : undefined} data-section={section === href && active !== href ? 'current' : undefined}>
        <span className="provider-nav-icon"><Icon size={20} aria-hidden="true"/></span><span>{label}</span><NavigationPending/>
      </Link>
    )}</nav>
    <div className="provider-management">
      <p>مدیریت کسب‌وکار</p>
      <nav aria-label="مدیریت کسب‌وکار">{management.map(([href, label, Icon]) =>
        <Link key={href} href={href} aria-current={active === href ? 'page' : undefined}>
          <span className="provider-nav-icon"><Icon size={18} aria-hidden="true"/></span><span>{label}</span><NavigationPending/>
        </Link>
      )}</nav>
    </div>
  </aside>;
}
function ShellInbox({ api }: { api: SessionAPI }) {
  const { revision } = useProviderLive();
  return <NotificationCenter api={api} revision={revision}/>;
}
function NavigationPending() {
  const { pending } = useLinkStatus();
  return pending ? <span className="navigation-pending" role="status"><span className="sr-only">در حال باز کردن صفحه…</span></span> : null;
}
export function ProviderGate({ title, active, children, guest, ownHeading = false }: { title: string; active: string; guest?: React.ReactNode; ownHeading?: boolean; children: (ctx: ProviderContext) => React.ReactNode }) {
  const { session, status, profile, workspace, error, suspended } = useSession('provider');
  const router = useRouter();
  const calendar = active === "/provider/calendar/";
  const scroll = useRef<HTMLDivElement>(null);
  useScrollPosition(scroll, (profile?.id??'')+':'+active, Boolean(workspace)&&!suspended&&!calendar);
  useEffect(() => { void session.ensure(); }, [session]);
  useEffect(() => {
    if (status !== 'authenticated') return;
    void session.workspace();
    if (active === '/') void session.api.call('/v1/provider/home?date=' + today()).catch(() => {});
  }, [session, status, active]);
  useEffect(() => {
    if (status === 'anonymous' && !guest) router.replace('/login/?realm=provider&next=' + encodeURIComponent(window.location.pathname + window.location.search));
  }, [status, guest, router]);
  if (status === 'anonymous' && guest) return <>{guest}</>;
  if (status === 'unknown' || status === 'anonymous' || (!profile && status !== 'error')) return <SessionLoading />;
  if (status === 'error') return <main id="main" className="session-error"><img src="/logo.svg" alt="وقتی" width={52} height={52}/><RequestState error={error} retry={() => void session.ensure(true)}/></main>;
  if (!profile) return <SessionLoading />;
  const pageHeading = active !== '/' && !calendar && !ownHeading;
  return <ProviderLive enabled={!suspended}><div className={"provider-shell provider-workspace" + (calendar ? " provider-shell-calendar" : "")}>
    <header className="provider-header">
      <div className="provider-header-identity">
        <Link href="/" className="brand" aria-label="وقتی، دفتر کسب‌وکار"><img src="/logo.svg" width={42} height={42} alt=""/><span>وقتی</span></Link>
        {!suspended && workspace?.document.name ? <span className="provider-header-business">{workspace.document.name}</span> : null}
      </div>
      <div className="provider-header-actions"><ThemeToggle/>{!suspended?<ShellInbox key={profile.id} api={session.api}/>:null}<ProfileMenu knownProfile={suspended ? null : profile} profileLoading={suspended}/></div>
    </header>
    <div className="provider-layout">
      <WorkspaceNavigation active={active}/>
      <main id="main" className={'provider-main' + (pageHeading ? ' provider-main-titled' : '')}>
        {pageHeading ? <div className="page-heading"><h1>{title}</h1></div> : null}
        {(!workspace && !error) || suspended ? <Skeleton label="در حال باز کردن دفترت…"/> : null}
        <RequestState error={error} retry={() => void session.workspace(true)}/>
        {workspace ? <Activity key={profile.id} mode={suspended ? 'hidden' : 'visible'}><div ref={scroll} className="provider-content" key={active}>{children({ profile, workspace, setWorkspace: session.setWorkspace, api: session.api })}</div></Activity> : null}
      </main>
    </div>
  </div></ProviderLive>;
}
export { weekdays, money, today, dateLabel, timeLabel } from '@/lib/format';
