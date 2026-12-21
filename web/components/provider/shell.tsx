"use client";
import { PROVIDER_REQUESTS_HREF, PROVIDER_SETUP_HREF, PROVIDER_SERVICES_HREF, PROVIDER_SERVICES_LABEL } from '@/lib/provider/links';
import { Activity, Suspense, useEffect, useRef } from 'react';
import Link, { useLinkStatus } from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { MessageSquare, CalendarDays, CircleUserRound, House, Scissors } from 'lucide-react';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { SessionLoading } from '@/components/ui/loading';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { today } from '@/lib/format';
import { OfflineReadPanel, useOfflineRead } from '@/components/auth/offline-read-panel';
import { useScrollPosition } from './use-scroll-position';
import dynamic from 'next/dynamic';
import './workspace.css';
import './workspace-navigation.css';
const Studio = dynamic(() => import('./studio'), {ssr:false,loading:()=> <Skeleton label="در حال باز کردن فرم استودیو…"/>});
const Enrollment = dynamic(() => import('./enrollment'), {ssr:false,loading:()=> <SessionLoading/>});
const NotificationCenter = dynamic(() => import('./notification-center').then(m => m.NotificationCenter), { ssr: false, loading: () => <span className="inbox-placeholder" aria-hidden="true"/> });
const WorkspaceMenu = dynamic(() => import('./workspace-menu').then(m => m.WorkspaceMenu), {
  ssr: false,
  loading: () => <span className="provider-menu-placeholder" aria-hidden="true"/>,
});

export type ProviderContext = { profile: AuthProfile; workspace: Workspace; setWorkspace: (w: Workspace) => void; api: SessionAPI };
const links = [
  ['/', 'امروز', House],
  ['/provider/calendar/', 'تقویم', CalendarDays],
  [PROVIDER_SERVICES_HREF, PROVIDER_SERVICES_LABEL, Scissors],
  ['/provider/profile/', 'صفحهٔ من', CircleUserRound],
] as const;

function primarySection(active: string) {
  if (links.some(([href]) => href === active)) return active;
  if (active.startsWith('/provider/calendar/') || active === '/provider/hours/') return '/provider/calendar/';
  return '/provider/profile/';
}

function StudioNavigation({active}:{active:string}) {
  const params=useSearchParams();
  const requests=active==='/provider/calendar/' && !!params.get('request');
  return <WorkspaceNavigation active={requests ? PROVIDER_REQUESTS_HREF : active} studio/>;
}

function WorkspaceNavigation({ active, studio=false }: { active: string; studio?:boolean }) {
  const destinations=studio ? [links[0], links[1], [PROVIDER_REQUESTS_HREF,'درخواست‌ها',MessageSquare] as const,
    [PROVIDER_SETUP_HREF,'صفحهٔ من',CircleUserRound] as const] : links;
  const section = active===PROVIDER_REQUESTS_HREF ? active : primarySection(active);
  return <aside className="provider-sidebar">
    <nav aria-label="ناوبری اصلی کسب‌وکار">{destinations.map(([href, label, Icon]) =>
      <Link key={href} href={href} aria-current={active === href ? 'page' : section === href ? 'location' : undefined}>
        <span className="provider-nav-icon"><Icon size={23} aria-hidden="true"/></span><span>{label}</span><NavigationPending/>
      </Link>
    )}</nav>
  </aside>;
}
function ShellInbox({ api }: { api: SessionAPI }) {
  return <NotificationCenter api={api}/>;
}
function NavigationPending() {
  const { pending } = useLinkStatus();
  return pending ? <span className="navigation-pending" role="status"><span className="sr-only">در حال باز کردن صفحه…</span></span> : null;
}
export function ProviderGate({ title, active, children, guest, ownHeading = false }: { title: string; active: string; guest?: React.ReactNode; ownHeading?: boolean; children: (ctx: ProviderContext) => React.ReactNode }) {
  const { session, status, profile, workspace, error, suspended } = useSession('provider');
  const offline = useOfflineRead(session);
  const router = useRouter();
  const calendar = active === "/provider/calendar/";
  const scroll = useRef<HTMLDivElement>(null);
  useScrollPosition(scroll, (profile?.id??'')+':'+active, Boolean(workspace)&&!suspended&&!calendar);
  useEffect(() => { void session.ensure(); }, [session]);
  useEffect(() => {
    if (status !== 'authenticated') return;
    void session.workspace();
    void session.refreshSeen(false);
    if (active === '/') void session.api.call('/v1/provider/home?date=' + today()).catch(() => {});
  }, [session, status, active]);
  useEffect(() => {
    if (status === 'anonymous' && !guest) router.replace('/login/?realm=provider&next=' + encodeURIComponent(window.location.pathname + window.location.search));
  }, [status, guest, router]);
  if (status === 'anonymous' && guest) return <>{guest}</>;
  if (profile && error && 'code' in error && typeof error.code==='string' && ['provider.business_required','provider.type_required','provider.subscription_required'].includes(error.code)) return <Enrollment key={profile.id+":"+profile.version+":"+error.code} actorKey={profile.id+":"+profile.version} api={session.api} reason={error.code}/>;
  const panel = <OfflineReadPanel page={active} realm="provider" values={offline.values} retry={() => void session.resume()}/>;
  if (offline.unavailable && status !== 'anonymous' && (!profile || status === 'error')) return <div className="provider-shell provider-workspace">
    <header className="provider-header"><Link href="/" className="brand">وقتی</Link><h1>{title}</h1></header>
    <div className="provider-layout"><WorkspaceNavigation active={active}/><main id="main" className="provider-main">{panel}</main></div>
  </div>;
  if (status === 'unknown' || status === 'anonymous' || (!profile && status !== 'error')) return <SessionLoading />;
  if (status === 'error') return <main id="main" className="session-error"><img src="/logo.svg" alt="وقتی" width={52} height={52}/><RequestState error={error} retry={() => void session.ensure(true)}/></main>;
  if (!profile) return <SessionLoading />;
  const conceal = suspended || offline.unavailable;
  const studio=workspace?.business_type==="tattoo";
  const studioEditor=studio && [PROVIDER_SETUP_HREF,PROVIDER_SERVICES_HREF,"/provider/profile/"].includes(active);
  const section=studioEditor ? PROVIDER_SETUP_HREF : active;
  const pageHeading = active !== '/' && !calendar && !ownHeading && !studioEditor;
  const onProfile = active === '/provider/profile/';
  return <div className={"provider-shell provider-workspace" + (calendar ? " provider-shell-calendar" : "")}>
    <header className="provider-header">
      <div className="provider-header-identity" data-profile={onProfile || undefined}>
        <Link href="/" className="brand" aria-label="وقتی، دفتر کسب‌وکار"><img src="/logo.svg" width={34} height={34} alt=""/>{!onProfile ? <span>وقتی</span> : null}</Link>
        {!conceal && onProfile ? <span className="provider-header-handle">{workspace?.username ? <bdi dir="ltr">@{workspace.username}</bdi> : 'صفحهٔ من'}</span> : null}
        {!conceal && !onProfile && workspace?.document.name ? <span className="provider-header-business">{workspace.document.name}</span> : null}
      </div>
      <div className="provider-header-actions">{!conceal ? <>
        <ShellInbox key={profile.id} api={session.api}/>
        <WorkspaceMenu key={profile.id} active={active} studio={studio}/>
      </> : null}</div>
    </header>
    <div className="provider-layout">
      {studio ? <Suspense fallback={<WorkspaceNavigation active={section} studio/>}><StudioNavigation active={section}/></Suspense> : <WorkspaceNavigation active={active}/>}
      <main id="main" className={'provider-main' + (pageHeading ? ' provider-main-titled' : '')}>
        {pageHeading ? <div className="page-heading"><h1>{title}</h1></div> : null}
        {offline.unavailable ? panel : null}
        {!offline.unavailable && ((!workspace && !error) || suspended) ? <Skeleton label="در حال باز کردن دفترت…"/> : null}
        {!offline.unavailable && <RequestState error={error} retry={() => void session.workspace(true)}/>}
        {workspace ? <Activity key={profile.id} mode={conceal ? 'hidden' : 'visible'}><div ref={scroll} className="provider-content" key={active}>{
          studioEditor ? <Studio key={workspace.id} profile={profile} workspace={workspace} api={session.api} setWorkspace={session.setWorkspace}/>
          : children({ profile, workspace, setWorkspace: session.setWorkspace, api: session.api })
        }</div></Activity> : null}
      </main>
    </div>
  </div>;
}
export { weekdays, money, today, dateLabel, timeLabel } from '@/lib/format';
