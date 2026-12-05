"use client";

import { useEffect, useState } from "react";

export default function PWA() {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    setReady(true);
    try { sessionStorage.removeItem('vaghty-offline-resumed'); } catch { /* Storage can be disabled. */ }
    if (process.env.NODE_ENV !== 'production' || !navigator.serviceWorker) return;
    // Branded hosts serve the same worker's generic offline/push fallback,
    // but do not expose the apex route cache or its warm-up runtime.
    if (!/^(?:vaghty\.com|localhost|127\.0\.0\.1|\[::1\])$/.test(location.hostname)) {
      void navigator.serviceWorker.register('/sw.js').catch(() => {});
      return;
    }
    const timer = setTimeout(() => {
      const script = document.createElement('script');
      script.src = '/offline-runtime.js';
      document.head.append(script);
    }, 850);
    return () => clearTimeout(timer);
  }, []);
  return ready ? null : <aside id="startup-recovery" hidden suppressHydrationWarning role="status">
    آماده‌سازی صفحه طول کشیده است. <a href="">بارگذاری دوباره</a>
  </aside>;
}
