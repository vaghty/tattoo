"use client";

import { useEffect, useRef, useState, type ComponentType, type ReactNode } from 'react';
import { MarketingButton } from './marketing/action';
import { Loading } from '@/components/ui/loading';

export function DeferredProductDemo({ children }: { children: ReactNode }) {
  const container = useRef<HTMLDivElement>(null);
  const [visible, setVisible] = useState(false);
  const [Demo, setDemo] = useState<ComponentType | null>(null);
  const [error, setError] = useState(false), [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const reveal = () => { if (window.location.hash === '#demo') setVisible(true); };
    reveal(); window.addEventListener('hashchange', reveal);
    const connection = (navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } }).connection;
    const manual = connection?.saveData || ['slow-2g', '2g'].includes(connection?.effectiveType ?? '');
    const observer = !manual && 'IntersectionObserver' in window ? new IntersectionObserver(entries => {
      if (entries.some(entry => entry.isIntersecting)) { setVisible(true); observer?.disconnect(); }
    }, { rootMargin: '200px' }) : null;
    if (container.current) observer?.observe(container.current);
    return () => { observer?.disconnect(); window.removeEventListener('hashchange', reveal); };
  }, []);
  useEffect(() => {
    if (!visible || Demo) return;
    let active = true;
    import('./product-demo').then(module => { if (active) setDemo(() => module.ProductDemo); })
      .catch(() => { if (active) setError(true); });
    return () => { active = false; };
  }, [visible, Demo, attempt]);
  return <div ref={container} className="deferred-demo" id="demo" aria-busy={visible && !Demo && !error}>
    {Demo ? <Demo/> : <>{children}
      <div className="mkt-demo-loader">{error ? <><p role="alert">پیش‌نمایش آماده نشد. دوباره امتحان کن.</p><MarketingButton variant="outline" onClick={() => { setError(false); setAttempt(value => value + 1); }}>تلاش دوبارهٔ پیش‌نمایش</MarketingButton></>
        : visible ? <Loading label="در حال آماده‌سازی پیش‌نمایش…" size="sm" layout="inline"/>
        : <MarketingButton variant="outline" onClick={() => setVisible(true)}>امتحان رزرو نمونه</MarketingButton>}</div>
      <noscript>برای امتحان رزرو نمونه، جاوااسکریپت را فعال کن.</noscript>
    </>}
  </div>;
}
