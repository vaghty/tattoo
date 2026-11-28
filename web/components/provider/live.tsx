"use client";
import { siteOnline, reachabilityEvent } from '@/lib/browser-request';
import { openNotificationStream } from '@/lib/provider-notification-stream';
import { createContext, useContext, useEffect, useState } from 'react';

const LiveContext = createContext({ revision: 0, connected: false, online: true });
export const useProviderLive = () => useContext(LiveContext);

// One invalidation stream per authenticated workspace, shared by inbox and pages.
export function ProviderLive({ enabled, children }: { enabled: boolean; children: React.ReactNode }) {
  const [state, setState] = useState({ revision: 0, connected: false, online: true });
  useEffect(() => {
    if (!enabled) return;
    let closeStream: (() => void) | undefined, timer: ReturnType<typeof setTimeout> | undefined;
    let connectedOnce = false;
    const refresh = () => {
      if (document.hidden || timer) return;
      timer = setTimeout(() => { timer = undefined; setState(previous => ({ ...previous, revision: previous.revision + 1 })); }, 150);
    };
    const connect = () => {
      closeStream?.(); closeStream = undefined;
      setState(previous => ({ ...previous, connected: false, online: siteOnline() }));
      if (document.hidden || !siteOnline()) return;
      closeStream = openNotificationStream(
        () => { setState(previous => ({ ...previous, connected: true })); if (connectedOnce) refresh(); connectedOnce = true; },
        refresh,
        () => { setState(previous => ({ ...previous, connected: false })); window.dispatchEvent(new Event('barbers-provider-revalidate')); },
        () => setState(previous => ({ ...previous, connected: false })),
      );
    };
    const visibility = () => { if (document.hidden) { closeStream?.(); closeStream = undefined; clearTimeout(timer); timer = undefined; } else { connect(); refresh(); } };
    const online = () => { connect(); refresh(); };
    const offline = () => { closeStream?.(); closeStream = undefined; setState(previous => ({ ...previous, connected: false, online: false })); };
    const message = (event: MessageEvent) => { if (event.data?.type === 'barbers-notification') refresh(); };
    const interval = setInterval(() => { if (siteOnline()) refresh(); }, 30000);
    connect();
    document.addEventListener('visibilitychange', visibility);
    const reachability = () => { if (siteOnline()) online(); else offline(); };
    window.addEventListener(reachabilityEvent, reachability);
    window.addEventListener('online', online); window.addEventListener('offline', offline);
    window.addEventListener('barbers-notifications-refresh', refresh);
    navigator.serviceWorker?.addEventListener('message', message);
    return () => {
      closeStream?.(); clearInterval(interval); clearTimeout(timer);
      document.removeEventListener('visibilitychange', visibility);
      window.removeEventListener(reachabilityEvent, reachability); window.removeEventListener('online', online); window.removeEventListener('offline', offline);
      window.removeEventListener('barbers-notifications-refresh', refresh);
      navigator.serviceWorker?.removeEventListener('message', message);
    };
  }, [enabled]);
  return <LiveContext.Provider value={state}>{children}</LiveContext.Provider>;
}
