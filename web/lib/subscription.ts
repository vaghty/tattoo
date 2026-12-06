/** Public subscription contract validation. No URL grants access. */
import { proDurations } from './checkout-links.ts';

// Keep existing subscription callers on the same public helper surface.
export { checkoutReturnFromSetup, checkoutSetupURL, checkoutURL, normalizeReferral,
  opaqueResourceID, pricingURL, proDurations, readCheckoutSelection, type CheckoutSelection } from './checkout-links.ts';

const legacyVersion = 'basic-pro-2026-11-21-v1';
export const proVersion = 'basic-pro-2026-12-03-v1';
const monthPriceRial = 9_900_000n;

export type PlanTerm = { id: string; plan: 'basic' | 'pro'; paid_months: number; price_rial: string };
export type PlanCatalogue = { sales_enabled: boolean; basic: PlanTerm; pro: PlanTerm[] };

function object(value: unknown): Record<string, unknown> | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? value as Record<string, unknown> : null;
}

export function parsePlanCatalogue(value: unknown): PlanCatalogue | null {
  const snapshot = object(value);
  if (!snapshot || typeof snapshot.sales_enabled !== 'boolean' || !Array.isArray(snapshot.terms)) return null;
  const legacy = snapshot.catalogue_version === legacyVersion;
  if ((!legacy && snapshot.catalogue_version !== proVersion) || (legacy && snapshot.sales_enabled)) return null;
  const expected = new Map<string, number>([['basic-free', 0]]);
  if (legacy) expected.set('pro-monthly-v1', 1);
  else {
    for (const months of proDurations) {
      if (months !== 24 || snapshot.terms.length === proDurations.length + 1) {
        expected.set(`pro-${months}m-v1`, months);
      }
    }
  }
  if (snapshot.terms.length !== expected.size) return null;
  let basic: PlanTerm | null = null;
  const pro: PlanTerm[] = [];
  for (const candidate of snapshot.terms) {
    const term = object(candidate);
    if (!term || typeof term.id !== 'string') return null;
    const months = expected.get(term.id);
    if (months === undefined) return null;
    const plan = months === 0 ? 'basic' : 'pro';
    if (term.plan !== plan || term.paid_months !== months || term.price_rial !== String(monthPriceRial * BigInt(months))) return null;
    const accepted = { id: term.id, plan, paid_months: months, price_rial: term.price_rial } satisfies PlanTerm;
    if (months === 0) basic = accepted;
    else pro.push(accepted);
    expected.delete(term.id);
  }
  return basic ? { sales_enabled: snapshot.sales_enabled, basic, pro: pro.sort((a, b) => a.paid_months - b.paid_months) } : null;
}

const dateFormat = new Intl.DateTimeFormat('fa-IR', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Tehran' });
export function subscriptionInstant(value: string) {
  return dateFormat.format(new Date(value));
}
