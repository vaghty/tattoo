"use client";
import dynamic from 'next/dynamic';
import { usePathname, useSearchParams } from 'next/navigation';
import { Suspense, useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useSession, type Session, type SessionAPI } from '@/components/auth/session-provider';
import { csrf } from '@/lib/api/auth';
import { RequestError, type Realm } from '@/lib/api/client';
import { reachabilityEvent, siteOnline } from '@/lib/browser-request';
import { getPublicSite } from '@/lib/site-context';
import { openNotificationStream } from '@/lib/provider-notification-stream';
import { createInboxTracker, emptyNoticePage, foregroundRealm, toastMax, type NoticePage } from '@/lib/notifications/in-app';
import { initialNotificationSnapshot as initial, publishNotifications, type InAppSnapshot } from './context';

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
  const principal = status === 'authenticated' && !selected?.suspended ? selected?.profile?.id : null;
  const scope = realm && principal ? realm + ':' + principal : '';
  const [snapshot, setSnapshot] = useState<InAppSnapshot>(initial);
  const refresh = useRef(idle);
  const preference = useRef({ scope: "", enabled: true });
  const state = snapshot.scope === scope && scope ? snapshot : initial;

  useEffect(() => {
    // Discovery or business links can open as guest. Don't make an additional
    // profile request without a realm cookie; if there is one, do not block
    // the public route on the check. The signed profile, not the cookie flag,
    // is what grants inbox reads.
    if (realm && session && status === 'unknown' && csrf(realm)) void session.ensure();
  }, [realm, session, status]);

  useEffect(() => {
    if (!realm || !scope || !session) return;
    const scopedRealm = realm;
    const scopedSession = session;
    const tracker = createInboxTracker();
    const lifespan = new AbortController();
    preference.current = { scope, enabled: localToastChoice(realm) };
    let stream: (() => void) | undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let reading: AbortController | undefined;
    let queued = false;
    let hasPage = false;
    let connectedBefore = false;
    const allowed = () => !lifespan.signal.aborted && !document.hidden && siteOnline();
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
        const page = await readInbox(scopedSession.api, scopedRealm, controller.signal);
        if (!allowed() || controller.signal.aborted) return;
        const fresh = tracker.reconcile(page.items);
        hasPage = true;
        patch(value => ({
          ...value,
          page,
          loading: false,
          error: null,
          toasts: preference.current.enabled && fresh.length ? [...fresh, ...value.toasts].slice(0, toastMax) : value.toasts,
        }));
      } catch (error) {
        if (controller.signal.aborted || !(error instanceof Error) || error.name === 'AbortError') return;
        // Don't display the old inbox after authorization was rejected.
        if (error instanceof RequestError && (error.status === 401 || error.status === 403)) {
          hasPage = false;
          patch(value => ({ ...value, page: emptyNoticePage, toasts: [], error, loading: false }));
        } else patch(value => ({ ...value, error, loading: false }));
      } finally {
        if (reading === controller) reading = undefined;
        if (queued) { queued = false; queue(); }
      }
    }

    function disconnect() {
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
  }, [realm, scope, session]);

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
  const toggleToasts = useCallback((on: boolean) => {
    if (!scope || !realm) return;
    preference.current = { scope, enabled: on };
    setSnapshot(previous => previous.scope !== scope ? previous : { ...previous, toastEnabled: on, toasts: on ? previous.toasts : [] });
    try { localStorage.setItem(toastChoiceKey(realm), on ? 'on' : 'off'); } catch { /* private browsing can disable storage */ }
  }, [realm, scope]);

  const refreshCurrent = useCallback(() => refresh.current(), []);
  useLayoutEffect(() => {
    publishNotifications({ ...state, refresh: refreshCurrent, dismiss, mark, toggleToasts });
  }, [state, refreshCurrent, dismiss, mark, toggleToasts]);

  return <>
    <Suspense fallback={null}><ForegroundRoute select={setRealm}/></Suspense>
    {state.realm && state.toastEnabled && state.toasts.length ?
      <Toasts realm={state.realm} notices={state.toasts} dismiss={dismiss} onOpen={id => { dismiss(id); void mark([id]).catch(idle); }}/> : null}
  </>;
}
