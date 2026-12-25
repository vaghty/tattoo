"use client";
import { LoadingPanel } from '@/components/ui/loading';
import { Skeleton } from '@/components/ui/skeleton';
import { useCallback, useEffect, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { useRouter } from 'next/navigation';
import { Bell, CalendarDays, CheckCheck, ChevronLeft, Info, MessageCircle, Smartphone, Wallet } from 'lucide-react';
import { Dialog, DialogContent, DialogTitle, DialogDescription, DialogTrigger } from '@/components/ui/dialog';
import { RequestError, type Realm } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { SessionAPI } from '@/components/auth/session-provider';
import { useInAppNotifications } from '@/components/notifications/context';
import { notificationDestination, noticeTone, type NoticePage } from '@/lib/notifications/in-app';
import './notifications.css';

const notificationTime = new Intl.DateTimeFormat('fa-IR', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Tehran' });
const noticeIcon = { booking: CalendarDays, discussion: MessageCircle, general: Info, payment: Wallet };
const SettingsModule = dynamic(() => import('./notification-settings').then(module => module.NotificationSettings), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌سازی تنظیمات اعلان…" size="sm" minHeight={80}/> });
function AccountPreferences({api,realm}:{api:SessionAPI;realm:Realm}) {
  const [activated,setActivated]=useState(false);
  return activated?<SettingsModule api={api} realm={realm} kind="account"/>:<section className="push-settings" aria-labelledby="preference-settings-title">
    <h3 id="preference-settings-title">ترجیحات اعلان حساب</h3><p>ترجیحات اختیاری حساب، جدا از اجازهٔ اعلان این دستگاه.</p>
    <div className="push-settings-actions"><button type="button" onClick={()=>setActivated(true)}>تنظیم ترجیحات حساب</button></div>
  </section>;
}

// The push/Firebase config module loads only after the user asks for this device.
function PushSettings({ api, realm }: { api: SessionAPI; realm: Realm }) {
  const [activated, setActivated] = useState(false);
  return activated ? <SettingsModule api={api} realm={realm} kind="device"/> : <section className="push-settings" aria-labelledby="push-settings-title">
    <div className="push-settings-heading"><Smartphone size={18}/><h3 id="push-settings-title">اعلان این دستگاه</h3></div>
    <p>برای بررسی و ثبت این دستگاه، تنظیمات اعلان را باز کن.</p>
    <div className="push-settings-actions"><button type="button" onClick={() => setActivated(true)}>افزودن دستگاه</button></div>
  </section>;
}

export function NotificationCenter({ api, realm = 'provider' }: { api: SessionAPI; realm?: Realm }) {
  const router = useRouter();
  const live = useInAppNotifications();
  const current = live.realm === realm ? live : null;
  const [open, setOpen] = useState(false);
  const [unread, setUnread] = useState(false);
  const [page, setPage] = useState<NoticePage | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(false);
  const generation = useRef(0);
  const mounted = useRef(false);
  const initialPage = current && !current.loading ? current.page : null;
  const data = unread ? page : page ? {
    ...page,
    items: [...(initialPage?.items ?? []), ...page.items.filter(item => !initialPage?.items.some(existing => existing.id === item.id))],
  } : initialPage;
  const count = current?.page.unread_count ?? data?.unread_count ?? 0;
  const refresh = current?.refresh;
  const load = useCallback(async (before = '') => {
    const own = ++generation.current;
    setLoading(true);
    setError(null);
    try {
      const query = new URLSearchParams();
      if (unread) query.set('unread', '1');
      if (before) query.set('before', before);
      const result = await api.call<NoticePage>('/v1/' + realm + '/notifications?' + query, { fresh: true });
      if (mounted.current && own === generation.current) setPage(previous => before && previous ?
        { ...result, items: [...previous.items, ...result.items.filter(item => !previous.items.some(old => old.id === item.id))] } : result);
    } catch (e) {
      if (mounted.current && own === generation.current && e instanceof Error && e.name !== 'AbortError') {
        setError(e);
        if (e instanceof RequestError && (e.status === 401 || e.status === 403)) { setPage(null); setOpen(false); }
      }
    } finally { if (mounted.current && own === generation.current) setLoading(false); }
  }, [api, realm, unread]);

  useEffect(() => { mounted.current = true; return () => { mounted.current = false; generation.current++; }; }, []);
  const hasLive = Boolean(current);
  useEffect(() => {
    // Quiet contexts such as payment still allow an explicit inbox action.
    if (open && (unread || !hasLive)) void load();
  }, [open, unread, hasLive, load, current?.revision]);

  async function mark(ids: string[], all = false, href?: string) {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      if (current) await current.mark(ids, all);
      else await api.call('/v1/' + realm + '/notifications/read', { method: 'POST', body: { ids, all } });
      if (!mounted.current) return;
      if (href) {
        setOpen(false);
        router.push(notificationDestination(href, realm));
        return;
      }
      if (unread || !current) await load();
      else refresh?.();
    } catch (e) {
      if (mounted.current && e instanceof Error) {
        setError(e);
        if (e instanceof RequestError && (e.status === 401 || e.status === 403)) { setPage(null); setOpen(false); }
        else if (href) { setOpen(false); router.push(notificationDestination(href, realm)); }
      }
    } finally { if (mounted.current) setBusy(false); }
  }

  const issue = error ?? current?.error ?? null;
  const retry = () => { api.invalidate(); if (unread || !current) void load(); else refresh?.(); };
  return <Dialog open={open} onOpenChange={state => { setOpen(state); if (state) refresh?.(); }}>
    <DialogTrigger asChild>
      <button type="button" className="dh-notification-button" aria-label={`اعلان‌ها${count ? `، ${count.toLocaleString('fa-IR')} خوانده‌نشده` : ''}`}>
        <Bell size={21} aria-hidden="true"/>
        {count > 0 ? <span aria-hidden="true">{count > 99 ? '۹۹+' : count.toLocaleString('fa-IR')}</span> : null}
        {issue ? <i aria-label="ارتباط اعلان‌ها قطع است"/> : null}
      </button>
    </DialogTrigger>
    <DialogContent className="dh-inbox">
      <header><DialogTitle>اعلان‌ها</DialogTitle><DialogDescription>نوبت‌ها، گفت‌وگوها و تغییرات حسابت، یک‌جا.</DialogDescription></header>
      <div className="dh-inbox-toolbar">
        <div className="dh-switch" aria-label="نمایش اعلان‌ها">
          <button type="button" aria-pressed={!unread} disabled={busy} onClick={() => { if (unread) { generation.current++; setPage(null); setUnread(false); setLoading(false); setError(null); } }}>همه</button>
          <button type="button" aria-pressed={unread} disabled={busy} onClick={() => { if (!unread) { generation.current++; setPage(null); setUnread(true); setError(null); } }}>خوانده‌نشده</button>
        </div>
        <button type="button" className="dh-text-button" disabled={busy || !count} onClick={() => void mark([], true)}><CheckCheck size={17} aria-hidden="true"/><span>خواندن همه</span></button>
      </div>
      <RequestState error={issue} retry={retry}/>
      {(!current || current.loading || loading) && !data ? <Skeleton label="در حال دریافت اعلان‌ها…"/> : null}
      {data && !data.items.length ? <div className="dh-inbox-empty">
        <Bell size={28} aria-hidden="true"/><h3>{unread ? 'همه را دیده‌ای' : 'هنوز اعلانی نداری'}</h3>
        <p>{unread ? 'اعلان‌های تازه اینجا نمایش داده می‌شوند.' : 'از اتفاق‌های تازهٔ حسابت اینجا باخبر می‌شوی.'}</p>
      </div> : null}
      <ul className="dh-notice-list">{data?.items.map(item => {
        const Icon = noticeIcon[noticeTone(item.kind)];
        return <li key={item.id} className={item.read_at ? 'is-read' : 'is-unread'}>
          <button type="button" disabled={busy} className="dh-notice" onClick={() => void mark([item.id], false, item.href || (realm === 'provider' ? '/' : '/account/'))}>
            <span className="dh-notice-icon"><Icon size={19} aria-hidden="true"/></span>
            <span className="dh-notice-copy"><strong dir="auto">{item.title}</strong><span dir="auto">{item.body}</span><time dateTime={item.created_at}>{notificationTime.format(new Date(item.created_at))}</time></span>
            <ChevronLeft size={16} aria-hidden="true"/>{!item.read_at ? <span className="sr-only">خوانده‌نشده</span> : null}
          </button>
        </li>;
      })}</ul>
      {data?.next_cursor ? <Button className="dh-load-more" variant="outline" type="button" disabled={loading || busy} onClick={() => void load(data.next_cursor)}>{loading ? 'در حال دریافت…' : 'اعلان‌های بیشتر'}</Button> : null}
      <div className="dh-push">
        {current ? <section className="push-settings dh-in-app-settings"><h3>اعلان داخل برنامه</h3><p>این تنظیم در این مرورگر برای همهٔ حساب‌های {realm === 'provider' ? 'ارائه‌دهنده' : 'مشتری'} مشترک است. اعلان‌ها در صندوق می‌مانند.</p>
          <div className="push-settings-actions"><button type="button" role="switch" aria-checked={current.toastEnabled} onClick={() => current.toggleToasts(!current.toastEnabled)}>
            <Bell size={17} aria-hidden="true"/> نمایش اعلان فوری در برنامه: {current.toastEnabled ? 'روشن' : 'خاموش'}
          </button></div>
        </section> : null}
        <AccountPreferences api={api} realm={realm}/>
        <PushSettings api={api} realm={realm}/>
      </div>
    </DialogContent>
  </Dialog>;
}
