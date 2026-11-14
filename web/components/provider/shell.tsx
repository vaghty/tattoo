"use client";
import { Activity, useEffect, useRef } from 'react';
import Link, { useLinkStatus } from 'next/link';
import { useRouter } from 'next/navigation';
import { CalendarDays, UserRound, House, Users } from 'lucide-react';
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
const links = [['/', 'امروز', House], ['/provider/calendar/', 'تقویم', CalendarDays], ['/provider/clients/', 'مشتری‌ها', Users], ['/provider/profile/', 'صفحهٔ من', UserRound]] as const;
const management = [['/provider/services/', 'خدمات'], ['/provider/hours/', 'ساعت کاری'], ['/provider/offers/', 'پیشنهادها و تخفیف‌ها'], ['/provider/reports/', 'گزارش کسب‌وکار'], ['/provider/money/', 'کیف پول'], ['/provider/campaigns/', 'پیامک']] as const;
function ShellInbox({ api }: { api: SessionAPI }) {
  const { revision } = useProviderLive();
  return <NotificationCenter api={api} revision={revision}/>;
}
function NavigationPending() {
  const { pending } = useLinkStatus();
  return pending ? <span className="navigation-pending" role="status"><span className="sr-only">در حال باز کردن صفحه…</span></span> : null;
}
export function ProviderGate({ title, active, children, guest }: { title: string; active: string; guest?: React.ReactNode; children: (ctx: ProviderContext) => React.ReactNode }) {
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
  return <ProviderLive enabled={!suspended}><div className={"provider-shell provider-workspace" + (calendar ? " provider-shell-calendar" : "")}>
    <header className="provider-header"><Link href="/" className="brand"><img src="/logo.svg" width={44} height={44} alt=""/><span>وقتی</span></Link><div className="provider-header-actions"><ThemeToggle/>{!suspended?<ShellInbox key={profile.id} api={session.api}/>:null}<ProfileMenu knownProfile={suspended ? null : profile} profileLoading={suspended}/></div></header>
    <div className="provider-layout"><aside className="provider-sidebar"><p>دفتر آرایشگاه</p><nav aria-label="مدیریت آرایشگاه">{links.map(([href, label, Icon]) => <Link key={href} href={href} aria-current={active === href ? 'page' : undefined} data-section={href==='/provider/profile/'&&!links.some(([path])=>path===active)?'current':undefined}><Icon size={21}/><span>{label}</span><NavigationPending/></Link>)}</nav><nav className="provider-management" aria-label="تنظیمات کسب‌وکار">{management.map(([href,label])=><Link key={href} href={href} aria-current={active===href?'page':undefined}><span>{label}</span><NavigationPending/></Link>)}</nav></aside>
      <main id="main" className="provider-main"><div className={active==='/' || calendar?'sr-only':'page-heading'}><h1>{title}</h1><span>به وقت تهران</span></div>
        {(!workspace && !error) || suspended ? <Skeleton label="در حال باز کردن دفترت…"/> : null}
        <RequestState error={error} retry={() => void session.workspace(true)}/>
        {workspace ? <Activity key={profile.id} mode={suspended ? 'hidden' : 'visible'}><div ref={scroll} className="provider-content" key={active}>{children({ profile, workspace, setWorkspace: session.setWorkspace, api: session.api })}</div></Activity> : null}
      </main>
    </div>
  </div></ProviderLive>;
}
export { weekdays, money, today, dateLabel, timeLabel } from '@/lib/format';
