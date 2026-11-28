"use client";

import { useEffect, useState } from "react";

export default function PWA() {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    setReady(true);
    try { sessionStorage.removeItem('vaghty-offline-resumed'); } catch { /* Storage can be disabled. */ }
    let registration: ServiceWorkerRegistration | undefined;
    let lastChecked = Date.now();
    const check = () => {
      if (document.visibilityState !== 'visible' || !navigator.onLine || Date.now() - lastChecked < 3600000) return;
      lastChecked = Date.now();
      void registration?.update().catch(() => {});
    };
    if (process.env.NODE_ENV === "production" && "serviceWorker" in navigator) {
      navigator.serviceWorker.register("/sw.js").then(value => { registration = value; }).catch(() => {
        console.warn("Offline support is unavailable.");
      });
    }
    document.addEventListener('visibilitychange', check);
    return () => { document.removeEventListener('visibilitychange', check); };
  }, []);
  return ready ? null : <aside id="startup-recovery" hidden suppressHydrationWarning role="status">
    آماده‌سازی صفحه طول کشیده است. <a href="">بارگذاری دوباره</a>
  </aside>;
}
