"use client";
import { useSyncExternalStore } from 'react';
import { WifiOff } from 'lucide-react';
const subscribe = (notify: () => void) => {
  window.addEventListener('online', notify); window.addEventListener('offline', notify);
  return () => { window.removeEventListener('online', notify); window.removeEventListener('offline', notify); };
};
export function ConnectionStatus() {
  const online = useSyncExternalStore(subscribe, () => navigator.onLine, () => true);
  if (online) return null;
  return <div className="connection-banner state-enter" role="status"><WifiOff size={18} aria-hidden="true"/><span>اتصال اینترنت قطع است. تغییرات تازه پس از اتصال دریافت می‌شوند؛ برای ذخیره به اینترنت نیاز داری.</span></div>;
}
