"use client";
import { useEffect, useRef, useSyncExternalStore } from 'react';
import { WifiOff } from 'lucide-react';
const subscribe = (notify: () => void) => {
  window.addEventListener('online', notify); window.addEventListener('offline', notify);
  return () => { window.removeEventListener('online', notify); window.removeEventListener('offline', notify); };
};
export function ConnectionStatus() {
  const online = useSyncExternalStore(subscribe, () => navigator.onLine, () => true);
  const banner = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const element = banner.current;
    if (!element) return;
    const observer = new ResizeObserver(() => document.documentElement.style.setProperty('--connection-height', element.getBoundingClientRect().height + 'px'));
    observer.observe(element);
    return () => { observer.disconnect(); document.documentElement.style.removeProperty('--connection-height'); };
  }, [online]);
  if (online) return null;
  return <div ref={banner} className="connection-banner state-enter" role="status"><WifiOff size={18} aria-hidden="true"/><span>اتصال اینترنت قطع است. تغییرات تازه پس از اتصال دریافت می‌شوند؛ برای ذخیره به اینترنت نیاز داری.</span></div>;
}
