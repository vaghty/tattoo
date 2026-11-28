"use client";
import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import { confirmReachability, reachabilityEvent, requestDeadline, siteOnline } from '@/lib/browser-request';
const subscribe = (notify: () => void) => {
  window.addEventListener('online', notify); window.addEventListener('offline', notify);
  window.addEventListener(reachabilityEvent, notify);
  return () => { window.removeEventListener(reachabilityEvent, notify); window.removeEventListener('online', notify); window.removeEventListener('offline', notify); };
};
export function ConnectionStatus() {
  const online = useSyncExternalStore(subscribe, siteOnline, () => true);
  const [unreachable, setUnreachable] = useState(false);
  useEffect(() => {
    let pending: AbortController | undefined;
    let next: ReturnType<typeof setTimeout>;
    let generation = 0;
    async function check() {
      const own = ++generation;
      clearTimeout(next);
      pending?.abort();
      if (document.hidden || navigator.onLine !== false) {
        confirmReachability(false);
        setUnreachable(false);
        return;
      }
      const probe = requestDeadline(8000);
      pending = probe.controller;
      try {
        const response = await fetch('/logo.svg', { method: 'HEAD', credentials: 'omit', cache: 'no-store', redirect: 'error', signal: pending.signal });
        if (own === generation) {
          const reachable = response.ok && !!response.headers.get('Content-Type')?.includes('image/svg+xml');
          confirmReachability(reachable);
          setUnreachable(!reachable);
        }
      } catch {
        if (own === generation) {
          confirmReachability(false);
          setUnreachable(true);
        }
      }
      finally {
        probe.close();
        if (own === generation) next = setTimeout(check, 30000);
      }
    }
    void check();
    window.addEventListener('online', check);
    window.addEventListener('offline', check);
    document.addEventListener('visibilitychange', check);
    return () => {
      generation++; clearTimeout(next); pending?.abort();
      window.removeEventListener('online', check);
      window.removeEventListener('offline', check);
      document.removeEventListener('visibilitychange', check);
    };
  }, []);
  const banner = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const element = banner.current;
    if (!element) return;
    const measure = () => document.documentElement.style.setProperty('--connection-height', element.getBoundingClientRect().height + 'px');
    measure();
    const observer = typeof ResizeObserver === 'function' ? new ResizeObserver(measure) : null;
    if (observer) observer.observe(element);
    else window.addEventListener('resize', measure);
    return () => {
      observer?.disconnect();
      window.removeEventListener('resize', measure);
      document.documentElement.style.removeProperty('--connection-height');
    };
  }, [online, unreachable]);
  if (online || !unreachable) return null;
  return <div ref={banner} className="connection-banner state-enter" role="status"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
    <path d="m3 3 18 18M5 12a11 11 0 0 1 3-2m3 5a5 5 0 0 0-3 1M2 8a15 15 0 0 1 3-2m5-1a15 15 0 0 1 12 3m-7 2a11 11 0 0 1 4 2"/><circle cx="12" cy="20" r="1"/>
  </svg><span>ارتباط با وقتی برقرار نشد. تغییرات تازه پس از اتصال دریافت می‌شوند؛ برای ذخیره به اینترنت نیاز داری.</span></div>;
}
