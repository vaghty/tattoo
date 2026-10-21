"use client";

import { useEffect } from "react";

export default function PWA() {
  useEffect(() => {
    const theme = () => {
      const color = getComputedStyle(document.documentElement).getPropertyValue('--background').trim();
      document.querySelectorAll('meta[name="theme-color"]').forEach(meta => meta.setAttribute('content', color));
    };
    theme();
    const observer = new MutationObserver(theme);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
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
    return () => { observer.disconnect(); document.removeEventListener('visibilitychange', check); };
  }, []);
  return null;
}
