/** Trusted, public-only site context injected by Go when tenant routing is on. */
export type PublicSite = {
  apex_origin: string;
  tenant_base_domain: string;
  request_origin: string;
  tenant: boolean;
  business_id?: string;
  username?: string;
  subdomain?: string;
  tenant_origin?: string;
  profile_url?: string;
  booking_url?: string;
};

export function getPublicSite(): PublicSite | null {
  if (typeof document === 'undefined') return null;
  try {
    const value = JSON.parse(document.getElementById('vaghty-site')?.textContent ?? 'null') as PublicSite | null;
    if (!value || typeof value.apex_origin !== 'string' || typeof value.tenant_base_domain !== 'string' || typeof value.tenant !== 'boolean') return null;
    const apex = new URL(value.apex_origin);
    if (!['https:', 'http:'].includes(apex.protocol) || apex.origin !== value.apex_origin || apex.hostname !== value.tenant_base_domain || apex.username || apex.password) return null;
    return value;
  } catch { return null; }
}

export function platformURL(path: string): string {
  return (getPublicSite()?.apex_origin ?? '') + path;
}
