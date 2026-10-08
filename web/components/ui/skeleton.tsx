import type { CSSProperties } from 'react';
type SkeletonProps = { label?: string; variant?: 'list' | 'profile' | 'form' | 'grid'; rows?: number; className?: string; minHeight?: CSSProperties['minHeight'] };

/** Stable, decorative geometry; the status is announced once, never per bar. */
export function Skeleton({ label = 'در حال دریافت اطلاعات…', variant = 'list', rows = 3, className, minHeight }: SkeletonProps) {
 return <div className={`loading-skeleton loading-skeleton-${variant} ${className ?? ""}`} style={{ minHeight }} role="status" aria-live="polite">
  <span className="sr-only">{label}</span>
  <div aria-hidden="true" className="skeleton-shapes">
   {variant === 'profile' ? <div className="skeleton-identity"><i/><div><b/><b/></div></div> : null}
   {Array.from({ length: Math.min(12, Math.max(1, rows)) }, (_, i) => i).map(row => <div className="skeleton-row" key={row}><b/><b/><b/></div>)}
  </div>
 </div>;
}
