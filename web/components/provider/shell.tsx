"use client";
import { Activity, useEffect } from 'react';
import Link, { useLinkStatus } from 'next/link';
import { useRouter } from 'next/navigation';
import { Clock3, Scissors, UserRound, House } from 'lucide-react';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { SessionLoading } from '@/components/ui/loading-orb';
import { ProfileMenu } from '@/components/auth/profile-menu';
import { useSession, type SessionAPI } from '@/components/auth/session-provider';
import { today } from '@/lib/format';

export type ProviderContext = { profile: AuthProfile; workspace: Workspace; setWorkspace: (w: Workspace) => void; api: SessionAPI };
const links = [['/', 'خانه', House], ['/provider/calendar/', 'تقویم', Clock3], ['/provider/services/', 'خدمات', Scissors], ['/provider/hours/', 'زمان آزاد', Clock3], ['/provider/profile/', 'پروفایل', UserRound]] as const;
function NavigationPending() {
  const { pending } = useLinkStatus();
  return pending ? <span className="navigation-pending" role="status"><span className="sr-only">در حال باز کردن صفحه…</span></span> : null;
}
export function ProviderGate({ title, active, children, guest }: { title: string; active: string; guest?: React.ReactNode; children: (ctx: ProviderContext) => React.ReactNode }) {
  const { session, status, profile, workspace, error, suspended } = useSession('provider');
  const router = useRouter();
  useEffect(() => { void session.ensure(); }, [session]);
  useEffect(() => {
    if (status !== 'authenticated') return;
    void session.workspace();
    if (active === '/') void session.api.call('/v1/provider/home?date=' + today()).catch(() => {});
  }, [session, status, active]);
  useEffect(() => {
    if (status === 'anonymous' && !guest) router.replace('/login/?realm=provider&next=' + encodeURIComponent(window.location.pathname));
  }, [status, guest, router]);
  if (status === 'anonymous' && guest) return <>{guest}</>;
  if (status === 'unknown' || status === 'anonymous' || (!profile && status !== 'error')) return <SessionLoading />;
  if (status === 'error') return <main id="main" className="session-error"><img src="/logo.svg" alt="وقتی" width={52} height={52}/><RequestState error={error} retry={() => void session.ensure(true)}/></main>;
  if (!profile) return <SessionLoading />;
  return <div className="provider-shell">
    <header className="provider-header"><Link href="/" className="brand"><img src="/logo.svg" width={44} height={44} alt=""/><span>وقتی</span></Link><ProfileMenu knownProfile={suspended ? null : profile} profileLoading={suspended}/></header>
    <div className="provider-layout"><aside className="provider-sidebar"><p>دفتر آرایشگاه</p><nav aria-label="مدیریت آرایشگاه">{links.map(([href, label, Icon]) => <Link key={href} href={href} aria-current={active === href ? 'page' : undefined}><Icon size={19}/><span>{label}</span><NavigationPending/></Link>)}</nav></aside>
      <main id="main" className="provider-main"><div className="page-heading"><h1>{title}</h1><span>به وقت تهران</span></div>
        {(!workspace && !error) || suspended ? <Skeleton label="در حال باز کردن دفترت…"/> : null}
        <RequestState error={error} retry={() => void session.workspace(true)}/>
        {workspace ? <Activity key={profile.id} mode={suspended ? 'hidden' : 'visible'}><div>{children({ profile, workspace, setWorkspace: session.setWorkspace, api: session.api })}</div></Activity> : null}
      </main>
    </div>
  </div>;
}
export { weekdays, money, today, dateLabel, timeLabel } from '@/lib/format';
