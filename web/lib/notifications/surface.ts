// A positive receipt requires native occlusion-aware visibility evidence, not
// just an intersecting box or a pointer hit. This is not a read receipt.
type VisibilityEntry = IntersectionObserverEntry & { isVisible?: boolean };
function visible(element: HTMLElement) {
  if (document.hidden || document.visibilityState !== 'visible' ||
      document.body.hasAttribute('data-private-hidden') || !element.isConnected) return false;
  const rect = element.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) return false;
  const hit = document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2);
  return !!hit && element.contains(hit);
}

export function observeSurface(element: HTMLElement, surfaced: () => void) {
  // Without native occlusion evidence, leave independently eligible push and
  // inbox delivery alone. Never infer visibility from geometry alone.
  if (!('IntersectionObserver' in window) || !('IntersectionObserverEntry' in window) ||
      !('isVisible' in IntersectionObserverEntry.prototype)) return () => {};
  let timer: ReturnType<typeof setTimeout> | undefined;
  let since: number | undefined;
  let done = false;
  function fresh() {
    if (!observer.takeRecords().every(qualifies)) since = undefined;
    observer.unobserve(element);
    if (!done && !document.hidden) observer.observe(element);
  }
  function qualifies(entry: VisibilityEntry) {
    return entry.isVisible === true && entry.isIntersecting && entry.intersectionRatio >= 0.5;
  }
  // Keep observing during the dwell to catch losses; require a fresh native
  // sample at confirmation, rather than relying on a cached positive event.
  const options = { threshold: [0, 0.5], trackVisibility: true, delay: 100 };
  let observer: IntersectionObserver;
  try {
    observer = new IntersectionObserver((entries: VisibilityEntry[]) => {
      if (done || document.hidden) { since = undefined; return; }
      clearTimeout(timer);
      if (!entries.every(qualifies)) since = undefined;
      const entry = entries[entries.length - 1];
      if (!entry || !qualifies(entry)) { since = undefined; return; }
      if (performance.now() - entry.time < 100 && visible(element)) {
        if (since === undefined || entry.time - since > 500) since = entry.time;
        if (entry.time - since >= 150) { stop(); surfaced(); return; }
      } else since = undefined;
      timer = setTimeout(fresh, 160);
    }, options);
  } catch { return () => {}; }
  if ((observer as IntersectionObserver & { trackVisibility?: boolean }).trackVisibility !== true) {
    observer.disconnect(); return () => {};
  }
  function visibility() {
    clearTimeout(timer); since = undefined; fresh();
  }
  function stop() {
    done = true;
    clearTimeout(timer);
    observer.disconnect();
    document.removeEventListener('visibilitychange', visibility);
  }
  fresh();
  document.addEventListener('visibilitychange', visibility);
  return stop;
}
