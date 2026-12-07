"use client";

import { useEffect, useRef, useState, type ComponentType, type ReactNode } from 'react';
import { MarketingButton } from './marketing/action';
import { Loading } from '@/components/ui/loading';

type DemoState =
  | { kind: 'static' | 'loading' | 'error' }
  | { kind: 'ready'; Component: ComponentType };

export function DeferredProductDemo({ children }: { children: ReactNode }) {
  const container = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const [hydrated, setHydrated] = useState(false);
  const [state, setState] = useState<DemoState>({ kind: 'static' });

  useEffect(() => {
    setHydrated(true);
    const reveal = () => setState(current => current.kind === 'static' ? { kind: 'loading' } : current);
    const revealFromHash = () => { if (window.location.hash === '#demo') reveal(); };
    revealFromHash();
    window.addEventListener('hashchange', revealFromHash);

    const connection = (navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } }).connection;
    const manual = connection?.saveData || ['slow-2g', '2g'].includes(connection?.effectiveType ?? '');
    const observer = !manual && 'IntersectionObserver' in window ? new IntersectionObserver(entries => {
      if (!entries.some(entry => entry.isIntersecting)) return;
      // Do not remove the manual trigger if the user has just tabbed to it.
      if (trigger.current && trigger.current === document.activeElement) return;
      observer?.disconnect();
      reveal();
    }, { rootMargin: '200px' }) : null;
    if (container.current) observer?.observe(container.current);
    return () => { observer?.disconnect(); window.removeEventListener('hashchange', revealFromHash); };
  }, []);

  useEffect(() => {
    if (state.kind !== 'loading') return;
    let active = true;
    import('./product-demo')
      .then(module => { if (active) setState({ kind: 'ready', Component: module.ProductDemo }); })
      .catch(() => { if (active) setState({ kind: 'error' }); });
    return () => { active = false; };
  }, [state.kind]);

  function activate() {
    // The trigger is replaced while loading. Keep keyboard navigation at
    // this same landmark without moving the viewport or jumping on approach.
    container.current?.focus({ preventScroll: true });
    setState(current => current.kind === 'static' || current.kind === 'error'
      ? { kind: 'loading' } : current);
  }

  return <div ref={container} className="deferred-demo" id="demo" data-demo-state={state.kind}
    role="region" aria-label="پیش‌نمایش تعاملی نوبت‌دهی" tabIndex={-1}>
    {state.kind === 'ready' ? <state.Component/> : <>
      <div aria-busy={state.kind === 'loading'}>{children}</div>
      {hydrated && <div className="mkt-demo-loader">
        {state.kind === 'error' ? <>
          <p role="alert">پیش‌نمایش آماده نشد.</p>
          <MarketingButton variant="outline" onClick={activate}>تلاش دوبارهٔ پیش‌نمایش</MarketingButton>
        </> : state.kind === 'loading' ? <Loading label="در حال آماده‌سازی پیش‌نمایش…" size="sm" layout="inline"/>
          : <MarketingButton ref={trigger} variant="outline" onClick={activate}>امتحان رزرو نمونه</MarketingButton>}
      </div>}
      <noscript className="mkt-demo-noscript">برای امتحان رزرو نمونه، جاوااسکریپت را فعال کن.</noscript>
    </>}
  </div>;
}
