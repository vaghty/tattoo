"use client";
import { useEffect, useRef, useState } from 'react';

// The existing authenticated stream emits invalidations, never private payloads.
export function useCalendarLive(onChange: () => void) {
 const callback = useRef(onChange); callback.current = onChange;
 const [live, setLive] = useState(false);
 useEffect(() => {
  let stream: EventSource | null = null, timer: ReturnType<typeof setTimeout> | undefined, connected = false;
  const refresh = () => { if (document.hidden || timer) return; timer = setTimeout(() => { timer = undefined; callback.current(); }, 150); };
  const connect = () => {
   stream?.close(); stream = null; setLive(false);
   if (document.hidden || !navigator.onLine || !('EventSource' in window)) return;
   stream = new EventSource('/v1/provider/notifications/stream');
   stream.onopen = () => { setLive(true); if (connected) refresh(); connected = true; };
   stream.addEventListener('invalidate', refresh);
   stream.addEventListener('session-expired', () => { stream?.close(); stream = null; setLive(false); window.dispatchEvent(new Event('barbers-provider-revalidate')); });
   stream.onerror = () => setLive(false);
  };
  const poll = setInterval(() => { if (navigator.onLine) refresh(); }, 30000);
  const visibility = () => { if (document.hidden) { stream?.close(); stream = null; setLive(false); clearTimeout(timer); timer = undefined; } else { connect(); refresh(); } };
  const online = () => { connect(); refresh(); };
  const offline = () => { stream?.close(); stream = null; setLive(false); };
  const message = (event: MessageEvent) => { if (event.data?.type === 'barbers-notification') refresh(); };
  connect(); document.addEventListener('visibilitychange', visibility); window.addEventListener('online', online); window.addEventListener('offline', offline); window.addEventListener('barbers-notifications-refresh', refresh); navigator.serviceWorker?.addEventListener('message', message);
  return () => { clearInterval(poll); stream?.close(); clearTimeout(timer); document.removeEventListener('visibilitychange', visibility); window.removeEventListener('online', online); window.removeEventListener('offline', offline); window.removeEventListener('barbers-notifications-refresh', refresh); navigator.serviceWorker?.removeEventListener('message', message); };
 }, []);
 return live;
}
