// The API exchanges plain JSON. A 204 response has no value to copy.
export function copyJSON<T>(value: T): T {
  if (value === null || typeof value !== 'object') return value;
  return typeof structuredClone === 'function' ? structuredClone(value) : JSON.parse(JSON.stringify(value));
}

export function commandKey(): string {
  if (typeof crypto.randomUUID === 'function') return crypto.randomUUID();
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 15) | 64;
  bytes[8] = (bytes[8] & 63) | 128;
  const hex = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
  return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join('-');
}

// Keep the deadline active while the response body is being read. Removing the
// parent listener on completion matters for long-lived screens with many reads.
export function requestDeadline(timeoutMs: number, parent?: AbortSignal | null) {
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (parent?.aborted) abort();
  else parent?.addEventListener('abort', abort, { once: true });
  const timer = setTimeout(abort, timeoutMs);
  return {
    controller,
    close() {
      clearTimeout(timer);
      parent?.removeEventListener('abort', abort);
    },
  };
}

// Some phones report no internet when their OS connectivity service is
// unreachable even though this origin works. A recent same-origin response
// can confirm access while that hint is false.
let reachableUntil = 0;
export const reachabilityEvent = 'vaghty-reachability';
export function siteOnline() {
  return typeof navigator === 'undefined' || navigator.onLine !== false || Date.now() < reachableUntil;
}
export function confirmReachability(confirmed: boolean) {
  const hadProof = reachableUntil > 0;
  const previous = siteOnline();
  reachableUntil = confirmed ? Date.now() + 45000 : 0;
  if (navigator.onLine === false && (hadProof !== confirmed || previous !== siteOnline())) window.dispatchEvent(new Event(reachabilityEvent));
}
