"use client";

import { createContext, lazy, Suspense, useContext, useEffect, useState, type ReactNode } from 'react';
import { ArrowLeft, Check, RefreshCw } from 'lucide-react';
import { useSession } from '@/components/auth/session-provider';
import { MarketingButton } from './action';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { Loading } from '@/components/ui/loading';
import type { AuthProfile } from '@/lib/api/contract';
import { customerEntry, errorEntry, guestEntry, pendingEntry, startURL, type MarketingEntry } from '@/lib/marketing-entry';

type MarketingState = { entry: MarketingEntry; profile: AuthProfile | null; publicHref: string; workspaceError: boolean; retry: () => void };
const Context = createContext<MarketingState | null>(null);
const ProfileMenu = lazy(() => import('@/components/auth/profile-menu').then(module => ({ default: module.ProfileMenu })));

export function MarketingSession({ children }: { children: ReactNode }) {
  const provider = useSession('provider'), customer = useSession('customer');
  const [providerView, setProviderView] = useState<typeof import('@/lib/provider-marketing-entry') | null>(null);
  const [viewFailed, setViewFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    if (provider.status !== 'authenticated' || providerView) return;
    let active = true;
    import('@/lib/provider-marketing-entry').then(view => { if (active) setProviderView(view); })
      .catch(() => { if (active) setViewFailed(true); });
    return () => { active = false; };
  }, [provider.status, providerView, attempt]);
  useEffect(() => { void provider.session.ensure(); }, [provider.session]);
  useEffect(() => { if (provider.status === 'anonymous') void customer.session.ensure(); }, [provider.status, customer.session]);
  useEffect(() => {
    if (provider.status === 'authenticated' && !provider.suspended) void provider.session.workspace();
  }, [provider.session, provider.status, provider.profile?.id, provider.suspended]);

  let entry = pendingEntry, profile: AuthProfile | null = null, publicHref = '', workspaceError = false;
  let retry = () => { void provider.session.ensure(true); };
  if (provider.status === 'error' && !provider.suspended) entry = errorEntry;
  else if (provider.status === 'authenticated' && !provider.suspended && provider.profile) {
    entry = providerView ? providerView.providerEntry(provider.workspace) : viewFailed ? errorEntry : pendingEntry;
    profile = provider.profile;
    workspaceError = Boolean(provider.error);
    retry = () => {
      if (viewFailed) { setViewFailed(false); setAttempt(value => value + 1); }
      void provider.session.workspace(true);
    };
    if (providerView && !provider.error && provider.workspace?.published && provider.workspace.username) publicHref = providerView.publicProfileURL(provider.workspace.username, provider.workspace.public_url, provider.workspace.public_subdomain);
  } else if (provider.status === 'anonymous' && !provider.suspended) {
    retry = () => { void customer.session.ensure(true); };
    if (customer.status === 'error' && !customer.suspended) entry = errorEntry;
    else if (customer.status === 'authenticated' && !customer.suspended && customer.profile) { entry = customerEntry; profile = customer.profile; }
    else if (customer.status === 'anonymous' && !customer.suspended) entry = guestEntry;
  }
  return <Context.Provider value={{ entry, profile, publicHref, workspaceError, retry }}>{children}</Context.Provider>;
}

function useMarketing() {
  const value = useContext(Context);
  if (!value) throw new Error('MarketingSession is required');
  return value;
}

export function StartLink({ children, intent = 'setup' }: { children?: ReactNode; intent?: 'setup' | 'workspace' }) {
  const { entry, retry } = useMarketing();
  const guest = entry.kind === 'guest';
  const label = guest ? children ?? (intent === 'workspace' ? 'ورود به برنامهٔ کاری' : entry.label) : entry.label;
  const href = guest && intent === 'workspace' ? '/login/' : entry.href;
  return <>
    {entry.kind === 'pending' ? <MarketingButton className="mkt-entry-pending" data-marketing-primary disabled><Loading label={entry.label} size="sm" layout="inline"/></MarketingButton>
      : entry.kind === 'error' ? <MarketingButton data-marketing-primary onClick={retry}>تلاش دوباره<RefreshCw size={18} aria-hidden="true"/></MarketingButton>
      : <a className="mkt-action" data-slot="button" data-marketing-primary href={href}>{label}<ArrowLeft size={18} aria-hidden="true"/></a>}
    <noscript><style>{'.mkt-entry-pending{display:none!important}'}</style><a className="mkt-noscript-start" href={startURL}>ساخت صفحهٔ کسب‌وکار</a></noscript>
  </>;
}

export function MarketingAccount() {
  const { entry, profile, retry } = useMarketing();
  return <div className="mkt-account">
    <ThemeToggle/>
    <noscript><style>{'.mkt-account .theme-toggle,.mkt-account-pending{display:none!important}'}</style></noscript>
    {entry.kind === 'pending' ? <span className="mkt-account-pending"><Loading label="بررسی حساب…" size="sm" layout="inline"/></span>
      : entry.kind === 'error' ? <button className="mkt-login" onClick={retry}>بررسی حساب<RefreshCw size={16} aria-hidden="true"/></button>
      : profile ? <><a className="mkt-workspace-link" href={profile.realm === 'provider' ? '/' : '/wallet/'}>{profile.realm === 'provider' ? 'دفتر من' : 'نوبت‌های من'}</a><Suspense fallback={<a className="mkt-account-fallback" href={profile.realm === 'provider' ? '/provider/account/' : '/account/'}>حساب من</a>}><ProfileMenu knownProfile={profile} profileLoading={false}/></Suspense></>
      : <a className="mkt-login" href="/login/">ورود کسب‌وکار<ArrowLeft size={16} aria-hidden="true"/></a>}
  </div>;
}

function EntryHelper() {
  const { entry, workspaceError, retry } = useMarketing();
  if (entry.kind === 'error') return <p className="mkt-entry-helper" role="alert">{entry.helper}</p>;
  if (workspaceError) return <p className="mkt-entry-helper" role="status">صفحه‌ات دریافت نشد؛ دفترت همچنان در دسترس است. <button onClick={retry}>بررسی دوبارهٔ صفحه</button></p>;
  return <p className="mkt-entry-helper">{entry.helper}</p>;
}

export function MarketingHeroCopy() {
  const { entry, publicHref } = useMarketing();
  return <>
    <p className="mkt-category">نوبت‌دهی آنلاین برای سالن‌ها و استودیوهای تتو</p>
    <h1>{entry.headline.join(' ')}</h1>
    <p className="mkt-lead">{entry.lead}</p>
    <div className="mkt-actions"><StartLink/>{publicHref ? <a className="mkt-text-link" href={publicHref}>دیدن صفحهٔ من<ArrowLeft size={18} aria-hidden="true"/></a> : <a className="mkt-text-link" href="#demo">رزرو نمونه را امتحان کن<ArrowLeft size={18} aria-hidden="true"/></a>}</div>
    {entry.kind === 'guest' || entry.kind === 'pending' ? <ul className="mkt-hero-points"><li><Check size={16} aria-hidden="true"/>فعال‌سازی با اشتراک</li><li><Check size={16} aria-hidden="true"/>مشتری بدون نصب برنامه رزرو می‌کند</li></ul> : <EntryHelper/>}
    {entry.kind === 'customer' ? <a className="mkt-provider-entry" href={startURL}>صفحهٔ کسب‌وکارت را بساز</a> : null}
  </>;
}

export function MarketingStart() {
  const { entry } = useMarketing();
  const published = entry.kind === 'published', customer = entry.kind === 'customer';
  const provider = !['pending', 'error', 'guest', 'customer'].includes(entry.kind);
  const steps = customer ? [
    { title: 'سالن یا استودیو پیدا کن', text: 'صفحهٔ کسب‌وکارها و سبک کارشان را ببین.', href: '/discover/' },
    { title: 'خدمت و زمان را انتخاب کن', text: 'جزئیات و قیمت را پیش از تأیید رزرو مرور کن.', href: '/discover/' },
    { title: 'نوبتت را دنبال کن', text: 'وضعیت نوبت و رسیدت در حساب خودت در دسترس است.', href: '/wallet/' },
  ] : published ? [
    { title: 'نمونه‌کارت را تازه کن', text: 'عکس‌ها و خدماتت را در صفحهٔ خودت به‌روز نگه دار.', href: '/provider/profile/' },
    { title: 'لینکت را به مشتری‌ها بده', text: 'از ابزار معرفی صفحه، لینک و کد QR خودت را بردار.', href: '/provider/profile/' },
    { title: 'برنامه‌ات را ببین', text: 'نوبت‌های آنلاین و دستی را در تقویمت دنبال کن.', href: '/provider/calendar/' },
  ] : [
    { title: 'کسب‌وکارت را معرفی کن', text: 'نام و نشانی را بنویس.' },
    { title: 'خدمات و ساعت کاری را بچین', text: 'دست‌کم یک خدمت، قیمت و مدت آن و یک بازهٔ کاری مناسب را وارد کن.' },
    { title: 'صفحه را منتشر کن و لینکت را بده', text: 'پیش‌نمایش را مرور کن؛ وقتی آماده بودی خودت منتشرش کن و لینک را در بیو یا پیام بفرست.' },
  ];
  return <>
    <div className="mkt-section-heading"><h2>{customer ? 'نوبت بعدی، با انتخاب تو.' : published ? 'صفحه‌ات را زنده نگه دار.' : 'صفحه‌ات را در سه قدم آماده کن.'}</h2><p>{customer ? 'از پیدا کردن سبک دلخواهت تا دیدن رسید نوبت، مسیر در دست خودت است.' : published ? 'مشتری‌ها سبک کارت را ببینند، وقت آزاد پیدا کنند و دوباره برگردند.' : provider ? entry.helper : 'با شمارهٔ موبایل شروع کن. پیش‌نویس به‌خودی‌خود منتشر نمی‌شود.'}</p></div>
    <ol className="mkt-steps">{steps.map((step, index) => <li key={step.title}><span aria-hidden="true">{(index + 1).toLocaleString('fa-IR')}</span><h3>{'href' in step ? <a href={step.href!}>{step.title}<ArrowLeft size={16} aria-hidden="true"/></a> : step.title}</h3><p>{step.text}</p></li>)}</ol>
    <StartLink/>
  </>;
}

export function MarketingClosing() {
  const { entry } = useMarketing();
  const guest = ['guest', 'pending', 'error'].includes(entry.kind);
  return <><div><p>{guest ? 'برای نوبت بعدی' : 'همان جایی که کار تو ادامه دارد.'}</p><h2>{guest ? 'صفحه‌ات را بساز و لینک رزرو را بده.' : entry.headline.join(' ')}</h2></div><div><StartLink/><EntryHelper/></div></>;
}
