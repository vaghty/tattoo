import { getPublicSite, platformURL } from './site-context.ts';
export { getPublicSite, platformURL } from './site-context.ts';
export type { PublicSite } from './site-context.ts';

const reserved = new Set(['www','api','app','admin','auth','mail','support','status','staging','assets','cdn','static','help','billing','dev','test']);
export function validSiteUsername(username: string): boolean {
  return /^[a-z][a-z0-9-]{1,28}[a-z0-9]$/.test(username) && !reserved.has(username);
}

/** Validate an attested label against the exact platform origin and bare root. */
export function trustedTenantProfileURL(candidate?: string, label?: string): string | undefined {
  const site = getPublicSite();
  if (!candidate || !site || !label || !validSiteUsername(label)) return;
  const expected = new URL(site.apex_origin);
  expected.hostname = label + '.' + site.tenant_base_domain;
  return candidate === expected.href ? candidate : undefined;
}

/** Use Go's branding decision, never infer eligibility from a username or URL. */
export function publicProfileURL(username: string, canonicalURL?: string, publicSubdomain?: string): string {
  const site = getPublicSite();
  const fallback = platformURL('/business/@' + encodeURIComponent(username));
  const matchingSite = site?.username === username ? site : undefined;
  const candidate = canonicalURL ?? matchingSite?.profile_url;
  const label = publicSubdomain ?? matchingSite?.subdomain ?? username;
  return trustedTenantProfileURL(candidate, label) ?? fallback;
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
