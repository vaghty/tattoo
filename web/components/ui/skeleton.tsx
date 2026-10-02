type SkeletonProps = { label?: string; variant?: 'list' | 'profile' | 'form' | 'grid' };

/** Stable, decorative geometry; the status is announced once, never per bar. */
export function Skeleton({ label = 'در حال دریافت اطلاعات…', variant = 'list' }: SkeletonProps) {
 return <div className={`loading-skeleton loading-skeleton-${variant}`} role="status" aria-live="polite" aria-busy="true">
  <span className="sr-only">{label}</span>
  <div aria-hidden="true" className="skeleton-shapes">
   {variant === 'profile' ? <div className="skeleton-identity"><i/><div><b/><b/></div></div> : null}
   {[0,1,2].map(row => <div className="skeleton-row" key={row}><b/><b/><b/></div>)}
  </div>
 </div>;
}
