"use client";
import dynamic from 'next/dynamic';
// The canvas engine loads only while an indicator is mounted.
const Orb = dynamic(() => import('thinking-orbs').then(module => module.ThinkingOrb), {
  ssr: false, loading: () => <span className="orb-placeholder" />,
});
export function LoadingOrb({ label = 'در حال آماده‌سازی…', compact = false }: { label?: string; compact?: boolean }) {
  return <div className={`loading-orb${compact ? ' loading-orb-compact' : ''}`} role="status" aria-live="polite">
    <span className="loading-orb-canvas" aria-hidden="true"><Orb state="breathing" size={compact ? 20 : 64} theme="light" color="#ca2a02" aria-hidden="true" /></span><span>{label}</span>
  </div>;
}
export function SessionLoading() {
  return <main id="main" className="session-loading" aria-busy="true"><img src="/logo.svg" alt="" width={52} height={52} /><h1 className="sr-only">وقتی</h1><LoadingOrb label="یک لحظه، در حال آماده‌سازی وقتی…" /><noscript>برای ورود به دفترت، جاوااسکریپت را فعال کن. <a href="/landing/">دربارهٔ وقتی</a></noscript></main>;
}
