import { getPublicSite, platformURL } from './site-context.ts';
export { getPublicSite, platformURL } from './site-context.ts';
export type { PublicSite } from './site-context.ts';

const reserved = new Set(['www','api','app','admin','auth','mail','support','status','staging','assets','cdn','static','help','billing','dev','test']);
export function validSiteUsername(username: string): boolean {
  return /^[a-z][a-z0-9-]{1,28}[a-z0-9]$/.test(username) && !reserved.has(username);
}

/** Use the branding decision attested by Go, never infer eligibility from a handle. */
export function publicProfileURL(username: string, canonicalURL?: string): string {
  const site = getPublicSite();
  const fallback = platformURL('/business/@' + encodeURIComponent(username));
  const candidate = canonicalURL || (site?.username === username ? site.profile_url : undefined);
  if (!candidate || !site || !validSiteUsername(username)) return fallback;
  try {
    const expected = new URL(site.apex_origin);
    expected.hostname = username + '.' + site.tenant_base_domain;
    return candidate === expected.href ? candidate : fallback;
  } catch {
    return fallback;
  }
}

/** From apex, let Go check eligibility before opening a branded booking. Keep
 * current branded sessions and retained receipt aliases on their own host. */
export function publicBookingURL(username: string, params: Record<string, string> = {}): string {
  const query = new URLSearchParams({ business: username, ...params });
  query.set('business', username);
  const site = getPublicSite();
  const origin = site?.tenant && site.username !== username ? site.apex_origin : '';
  return origin + '/booking/?' + query.toString();
}

export function absolutePublicURL(path: string): string {
  if (typeof window === 'undefined') return path;
  return new URL(path, window.location.origin).href;
}
