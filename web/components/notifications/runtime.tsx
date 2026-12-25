"use client";
import dynamic from 'next/dynamic';
import { usePathname, useSearchParams } from 'next/navigation';
import { Suspense, useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useSession, type Session, type SessionAPI } from '@/components/auth/session-provider';
import { csrf } from '@/lib/api/session-cookie';
import { RequestError, type Realm } from '@/lib/api/client';
import { reachabilityEvent, siteOnline } from '@/lib/browser-request';
import { getPublicSite } from '@/lib/site-context';
import { openNotificationStream } from '@/lib/provider-notification-stream';
import { createInboxTracker, emptyNoticePage, foregroundRealm, toastMax, type NoticePage, type Notice } from '@/lib/notifications/in-app';
import { initialNotificationSnapshot as initial, publishNotifications, type InAppSnapshot } from './context';
import { createForegroundReceipts } from '@/lib/notifications/foreground-receipts';
import { storedInstallationID } from '@/lib/notifications/installation';

const Toasts = dynamic(() => import('./toasts').then(mod => mod.InAppToasts), { ssr: false });
const toastChoiceKey = (realm: Realm) => 'vaghty-in-app-toasts-' + realm;
function localToastChoice(realm: Realm) {
  try { return localStorage.getItem(toastChoiceKey(realm)) !== 'off'; } catch { return true; }
}
const idle = () => {};
// Only this leaf reads search params; the static export can prerender the
// rest of the app, including the public landing and booking shells.
function ForegroundRoute({ select }: { select: (realm: Realm | null) => void }) {
  const path = usePathname();
  const search = useSearchParams();
  useLayoutEffect(() => {
    select(foregroundRealm(path || '/', new URLSearchParams(search.toString()), Boolean(getPublicSite()?.tenant)));
  }, [path, search, select]);
  return null;
}

function readInbox(api: SessionAPI, realm: Realm, signal: AbortSignal) {
  return api.call<NoticePage>('/v1/' + realm + '/notifications?unread=0', { signal, fresh: true });
}

export function InAppNotificationController() {
  const [realm, setRealm] = useState<Realm | null>(null);
  const provider = useSession('provider');
  const customer = useSession('customer');
  const selected = realm === 'provider' ? provider : realm === 'customer' ? customer : null;
  const session: Session | undefined = selected?.session;
  const status = selected?.status;
  const principal = status === 'authenticated' ? selected?.profile?.id : null;
  const scope = realm && principal && !selected?.suspended ? realm + ':' + principal : '';
  const continuity = useRef<ReturnType<typeof createInboxTracker> | null>(null);
  const receipts = useRef<ReturnType<typeof createForegroundReceipts> | null>(null);
  const [snapshot, setSnapshot] = useState<InAppSnapshot>(initial);
  const refresh = useRef(idle);
  const [unconfirmed, setUnconfirmed] = useState('');
  const pendingReads = useRef(new Set<string>());
  useLayoutEffect(() => {
    pendingReads.current = new Set();
    setUnconfirmed('');
  }, [scope]);
  const preference = useRef({ scope: "", enabled: true });
  const state = snapshot.scope === scope && scope ? snapshot : initial;

  useEffect(() => {
    // Discovery or business links can open as guest. Don't make an additional
    // profile request without a realm cookie; if there is one, do not block
    // the public route on the check. The signed profile, not the cookie flag,
    // is what grants inbox reads.
    if (realm && session && status === 'unknown' && csrf(realm)) void session.ensure();
  }, [realm, session, status]);

  // A visibility/network pause tears down reads, toasts and the connection,
  // not the same verified account's bounded, in-memory seen identifiers.
  useLayoutEffect(() => {
    if (!session || !principal) { continuity.current = null; return; }
    const tracker = createInboxTracker();
    continuity.current = tracker;
    const forget = () => {
      const current = session.getSnapshot();
      if (current.status !== 'authenticated' || current.profile?.id !== principal) tracker.reset();
    };
    forget();
    return session.subscribe(forget);
  }, [session, principal]);

  useEffect(() => {
    const checkpoint = continuity.current;
    if (!checkpoint || !realm || !scope || !session || !principal) return;
    const tracker = checkpoint;
    const scopedRealm = realm;
    const scopedSession = session;
    const lifespan = new AbortController();
    preference.current = { scope, enabled: localToastChoice(realm) };
    let stream: (() => void) | undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let reading: AbortController | undefined;
    let queued = false;
    let hasPage = false;
    let connectedBefore = false;
    const allowed = () => {
      if (lifespan.signal.aborted || document.hidden || !siteOnline()) return false;
      const current = scopedSession.getSnapshot();
      return current.status === 'authenticated' && !current.suspended && current.profile?.id === principal;
    };
    const currentOwner = () => {
      if (!allowed()) return null;
      const scope = scopedSession.api.commandScope(), cookie = csrf(scopedRealm);
      return scope && cookie ? { scope, csrf: cookie } : null;
    };
    const foregroundReceipts = createForegroundReceipts(scopedSession.api, scopedRealm, currentOwner, () => {
      try { return storedInstallationID(); } catch { return null; }
    });
    receipts.current = foregroundReceipts;
    const patch = (fn: (value: InAppSnapshot) => InAppSnapshot) => {
      if (!lifespan.signal.aborted) setSnapshot(previous => previous.scope === scope ? fn(previous) : previous);
    };
    setSnapshot({ ...initial, realm, scope, online: siteOnline(), toastEnabled: preference.current.enabled });

    function queue() {
      if (!allowed()) return;
      if (reading) { queued = true; return; }
      if (!timer) {
        timer = setTimeout(() => {
          timer = undefined;
          patch(value => ({ ...value, revision: value.revision + 1 }));
          void load();
        }, 150);
      }
    }

    async function load() {
      if (reading || !allowed()) return;
      const controller = new AbortController();
      reading = controller;
      if (!hasPage) patch(value => ({ ...value, loading: true, error: null }));
      try {
        const ownerAtRead = currentOwner();
        const page = await readInbox(scopedSession.api, scopedRealm, controller.signal);
        if (!allowed() || controller.signal.aborted) return;
        const fresh = tracker.reconcile(page.items);
        foregroundReceipts.offer(fresh, ownerAtRead);
        hasPage = true;
        const seen = new Set(page.items.filter(item => item.read_at).map(item => item.id));
        setUnconfirmed(id => seen.has(id) || !page.unread_count ? '' : id);
        patch(value => ({
          ...value,
          page,
          loading: false,
          error: null,
          toasts: preference.current.enabled && page.unread_count
            ? [...fresh, ...value.toasts.filter(item => !seen.has(item.id))].slice(0, toastMax) : [],
        }));
      } catch (error) {
        if (!allowed() || controller.signal.aborted || !(error instanceof Error) || error.name === 'AbortError') return;
        // Don't display the old inbox after authorization was rejected.
        if (error instanceof RequestError && (error.status === 401 || error.status === 403)) {
          tracker.reset();
          hasPage = false;
          patch(value => ({ ...value, page: emptyNoticePage, toasts: [], error, loading: false }));
        } else patch(value => ({ ...value, error, loading: false }));
      } finally {
        if (reading === controller) reading = undefined;
        if (queued) { queued = false; queue(); }
      }
    }

    function disconnect() {
      foregroundReceipts.cancel();
      stream?.(); stream = undefined;
      clearTimeout(timer); timer = undefined;
      reading?.abort(); queued = false;
      patch(value => ({ ...value, connected: false, online: siteOnline(), toasts: [] }));
    }

    function connect() {
      if (!allowed()) return;
      patch(value => ({ ...value, online: true }));
      if (stream) return;
      stream = openNotificationStream(
        () => {
          patch(value => ({ ...value, connected: true }));
          if (connectedBefore) queue();
          connectedBefore = true;
        },
        queue,
        () => {
          stream = undefined;
          tracker.reset();
          patch(value => ({ ...value, connected: false, toasts: [] }));
          scopedSession.suspend();
          scopedSession.api.invalidate();
          void scopedSession.ensure(true);
        },
        () => patch(value => ({ ...value, connected: false })),
        scopedRealm,
      );
    }

    const visibility = () => {
      if (!allowed()) disconnect();
      else { connect(); queue(); }
    };
    const storage = (event: StorageEvent) => {
      if (event.key !== toastChoiceKey(scopedRealm)) return;
      preference.current = { scope, enabled: localToastChoice(scopedRealm) };
      patch(value => ({ ...value, toastEnabled: preference.current.enabled, toasts: preference.current.enabled ? value.toasts : [] }));
    };
    const workerMessage = (event: MessageEvent) => {
      if (event.data?.type === 'barbers-notification' && (!event.data.realm || event.data.realm === scopedRealm)) queue();
    };
    const interval = setInterval(queue, 30000);
    refresh.current = queue;
    connect();
    void load();
    document.addEventListener('visibilitychange', visibility);
    window.addEventListener('online', visibility);
    window.addEventListener('offline', visibility);
    window.addEventListener(reachabilityEvent, visibility);
    window.addEventListener('storage', storage);
    window.addEventListener('barbers-notifications-refresh', queue);
    navigator.serviceWorker?.addEventListener('message', workerMessage);
    return () => {
      lifespan.abort();
      foregroundReceipts.close();
      if (receipts.current === foregroundReceipts) receipts.current = null;
      disconnect();
      refresh.current = idle;
      clearInterval(interval);
      document.removeEventListener('visibilitychange', visibility);
      window.removeEventListener('online', visibility);
      window.removeEventListener('offline', visibility);
      window.removeEventListener(reachabilityEvent, visibility);
      window.removeEventListener('storage', storage);
      window.removeEventListener('barbers-notifications-refresh', queue);
      navigator.serviceWorker?.removeEventListener('message', workerMessage);
    };
  }, [realm, scope, session, principal]);

  const dismiss = useCallback((id: string) => {
    setSnapshot(previous => previous.scope !== scope || !previous.toasts.some(item => item.id === id) ? previous :
      { ...previous, toasts: previous.toasts.filter(item => item.id !== id) });
  }, [scope]);
  const mark = useCallback(async (ids: string[], all = false) => {
    if (!scope || !realm || !session) return;
    try {
      await session.api.call('/v1/' + realm + '/notifications/read', { method: 'POST', body: { ids, all } });
    } finally { refresh.current(); }
  }, [scope, realm, session]);
  const openNotice = useCallback(async (id: string) => {
    const pending = pendingReads.current;
    if (pending.has(id)) return;
    pending.add(id);
    try {
      await mark([id]);
      if (pending !== pendingReads.current) return;
      dismiss(id);
      setUnconfirmed(previous => previous === id ? '' : previous);
    } catch (error) {
      if (pending !== pendingReads.current) return;
      dismiss(id);
      if (error instanceof RequestError && (error.status === 401 || error.status === 403)) return;
      // The write may already have reached the server. Reconcile via GET only.
      setUnconfirmed(id);
    } finally { pending.delete(id); }
  }, [dismiss, mark]);
  const toggleToasts = useCallback((on: boolean) => {
    if (!scope || !realm) return;
    preference.current = { scope, enabled: on };
    setSnapshot(previous => previous.scope !== scope ? previous : { ...previous, toastEnabled: on, toasts: on ? previous.toasts : [] });
    try { localStorage.setItem(toastChoiceKey(realm), on ? 'on' : 'off'); } catch { /* private browsing can disable storage */ }
  }, [realm, scope]);

  const surface = useCallback((notice: Notice) => receipts.current?.surface(notice), []);
  const refreshCurrent = useCallback(() => refresh.current(), []);
  useLayoutEffect(() => {
    publishNotifications({ ...state, refresh: refreshCurrent, dismiss, mark, toggleToasts });
  }, [state, refreshCurrent, dismiss, mark, toggleToasts]);

  return <>
    <Suspense fallback={null}><ForegroundRoute select={setRealm}/></Suspense>
    {state.realm && state.toastEnabled && (state.toasts.length || unconfirmed) ?
      <Toasts realm={state.realm} notices={state.toasts} dismiss={dismiss} onOpen={openNotice} onSurface={surface} uncertain={!!unconfirmed} acknowledge={() => setUnconfirmed('')}/> : null}
  </>;
}
