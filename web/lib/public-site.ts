import { getPublicSite, platformURL } from './site-context.ts';
export { getPublicSite, platformURL } from './site-context.ts';
export type { PublicSite } from './site-context.ts';

const reserved = new Set(['www','api','app','admin','auth','mail','support','status','staging','assets','cdn','static','help','billing','dev','test']);
export function validSiteUsername(username: string): boolean {
  return /^[a-z][a-z0-9-]{1,28}[a-z0-9]$/.test(username) && !reserved.has(username);
}

export function publicProfileURL(username: string): string {
  const site = getPublicSite();
  if (site && validSiteUsername(username)) {
    const url = new URL(site.apex_origin);
    url.hostname = username + '.' + site.tenant_base_domain;
    return url.origin + '/';
  }
  return platformURL('/business/@' + encodeURIComponent(username));
}

/** Booking stays on the current branded origin, including retained aliases. */
export function publicBookingURL(username: string, params: Record<string, string> = {}): string {
  const query = new URLSearchParams({ business: username, ...params });
  const origin = getPublicSite()?.tenant === false && validSiteUsername(username) ? publicProfileURL(username).slice(0, -1) : '';
  return origin + '/booking/?' + query.toString();
}

export function absolutePublicURL(path: string): string {
  if (typeof window === 'undefined') return path;
  return new URL(path, window.location.origin).href;
}
