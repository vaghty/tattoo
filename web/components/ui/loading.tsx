import type { CSSProperties, ReactNode } from 'react';
const cn = (...values: (string | false | undefined)[]) => values.filter(Boolean).join(' ');

export type LoadingProps = {
  label?: string;
  size?: 'sm' | 'md' | 'lg';
  layout?: 'inline' | 'stack';
  align?: 'start' | 'center' | 'end';
  className?: string;
  hideLabel?: boolean;
};

/** CSS-only, server-renderable status. No canvas, network request or JS timer. */
export function Loading({ label = 'در حال آماده‌سازی…', size = 'md', layout = 'stack', align = 'center', className, hideLabel = false }: LoadingProps) {
  return <span role="status" aria-live="polite" aria-atomic="true" className={cn('loading-status', `loading-size-${size}`, `loading-layout-${layout}`, `loading-align-${align}`, className)}>
    <span className="loading-spinner" aria-hidden="true" />
    <span className={hideLabel ? 'sr-only' : undefined}>{label}</span>
  </span>;
}

/** Use for initial/lazy content; minHeight reserves space to avoid layout jumps. */
export function LoadingPanel({ minHeight = 160, ...props }: LoadingProps & { minHeight?: CSSProperties['minHeight'] }) {
  return <div className="loading-panel" style={{ minHeight }}><Loading {...props}/></div>;
}

/** Retains content during refresh; blocking is explicit, never the default. */
export function LoadingLayer({ pending, children, blocking = false, position = 'top', label = 'در حال به‌روزرسانی…', className }: {
  pending: boolean; children: ReactNode; blocking?: boolean; position?: 'top' | 'center' | 'bottom'; label?: string; className?: string;
}) {
  return <div className={cn('loading-region', className)}>
    <div aria-busy={pending} inert={pending && blocking ? true : undefined}>{children}</div>
    {pending ? <div className={cn('loading-layer', `loading-position-${position}`, blocking && 'loading-blocking')}>
      <Loading label={label} size="sm" layout="inline" className="loading-pill"/>
    </div> : null}
  </div>;
}

export function SessionLoading() {
  return <main id="main" className="session-loading">
    <img src="/logo.svg" alt="" width={52} height={52}/>
    <h1 className="sr-only">وقتی</h1>
    <span className="sr-only" role="status">در حال آماده‌سازی…</span>
    <div className="session-skeleton" aria-hidden="true"><i/><i/><i/></div>
    <noscript>برای ورود به دفترت، جاوااسکریپت را فعال کن. <a href="/landing/">دربارهٔ وقتی</a></noscript>
  </main>;
}
