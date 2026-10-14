"use client";
import { createContext, useContext, useEffect, useState } from 'react';

const LiveContext = createContext({ revision: 0, connected: false, online: true });
export const useProviderLive = () => useContext(LiveContext);

// One invalidation stream per authenticated workspace, shared by inbox and pages.
export function ProviderLive({ enabled, children }: { enabled: boolean; children: React.ReactNode }) {
  const [state, setState] = useState({ revision: 0, connected: false, online: true });
  useEffect(() => {
    if (!enabled) return;
    let stream: EventSource | null = null, timer: ReturnType<typeof setTimeout> | undefined;
    let connectedOnce = false;
    const refresh = () => {
      if (document.hidden || timer) return;
      timer = setTimeout(() => { timer = undefined; setState(previous => ({ ...previous, revision: previous.revision + 1 })); }, 150);
    };
    const connect = () => {
      stream?.close(); stream = null;
      setState(previous => ({ ...previous, connected: false, online: navigator.onLine }));
      if (document.hidden || !navigator.onLine || !('EventSource' in window)) return;
      stream = new EventSource('/v1/provider/notifications/stream');
      stream.onopen = () => { setState(previous => ({ ...previous, connected: true })); if (connectedOnce) refresh(); connectedOnce = true; };
      stream.addEventListener('invalidate', refresh);
      stream.addEventListener('session-expired', () => { stream?.close(); stream = null; window.dispatchEvent(new Event('barbers-provider-revalidate')); });
      stream.onerror = () => setState(previous => ({ ...previous, connected: false }));
    };
    const visibility = () => { if (document.hidden) { stream?.close(); stream = null; clearTimeout(timer); timer = undefined; } else { connect(); refresh(); } };
    const online = () => { connect(); refresh(); };
    const offline = () => { stream?.close(); stream = null; setState(previous => ({ ...previous, connected: false, online: false })); };
    const message = (event: MessageEvent) => { if (event.data?.type === 'barbers-notification') refresh(); };
    const interval = setInterval(() => { if (navigator.onLine) refresh(); }, 30000);
    connect();
    document.addEventListener('visibilitychange', visibility);
    window.addEventListener('online', online); window.addEventListener('offline', offline);
    window.addEventListener('barbers-notifications-refresh', refresh);
    navigator.serviceWorker?.addEventListener('message', message);
    return () => {
      stream?.close(); clearInterval(interval); clearTimeout(timer);
      document.removeEventListener('visibilitychange', visibility);
      window.removeEventListener('online', online); window.removeEventListener('offline', offline);
      window.removeEventListener('barbers-notifications-refresh', refresh);
      navigator.serviceWorker?.removeEventListener('message', message);
    };
  }, [enabled]);
  return <LiveContext.Provider value={state}>{children}</LiveContext.Provider>;
}
