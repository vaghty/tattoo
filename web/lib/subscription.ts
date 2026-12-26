/** Public subscription contract validation. No URL grants access. */
import { proDurations } from './checkout-links.ts';

// Keep existing subscription callers on the same public helper surface.
export { checkoutReturnFromSetup, checkoutSetupURL, checkoutURL, normalizeReferral,
  opaqueResourceID, pricingURL, proDurations, readCheckoutSelection, type CheckoutSelection } from './checkout-links.ts';

const legacyVersion = 'basic-pro-2026-11-21-v1';
export const proVersion = 'basic-pro-2026-12-03-v1';
export const dynamicVersion = 'dynamic-pro-v1';
const monthPriceRial = 9_900_000n;

export type DynamicTermFields = { offer_revision: string; base_price_rial: string; display_name: string; description: string; recommended: boolean; discount_percent: number; comparison_price_rial: string; comparison_kind: 'regular' | 'annualized_monthly'; monthly_equivalent_rial: string; savings_rial: string; promotion_label?: string; promotion_ends_at?: string; sales_available: boolean };
export type PlanTerm = { id: string; plan: 'basic' | 'pro'; paid_months: number; price_rial: string } & Partial<DynamicTermFields>;
export type PlanCatalogue = { catalogue_version: string; sales_enabled: boolean; basic: PlanTerm; pro: PlanTerm[] };

function object(value: unknown): Record<string, unknown> | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? value as Record<string, unknown> : null;
}

const maxRial = 9223372036854775807n;
function rial(value: unknown): value is string {
  return typeof value === 'string' && /^(?:0|[1-9][0-9]{0,18})$/.test(value) && BigInt(value) <= maxRial && BigInt(value) % 10n === 0n;
}
function identifier(value: unknown): value is string {
  return typeof value === 'string' && /^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$/.test(value);
}
function label(value: unknown, max: number, empty = false): value is string {
  return typeof value === 'string' && value.length <= max && (empty || value.trim().length > 0);
}
function instant(value: unknown): value is string {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?Z$/.test(value)) return false;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) && new Date(parsed).toISOString().slice(0, 19) === value.slice(0, 19);
}
function parseDynamicTerms(terms: unknown[], salesEnabled: boolean): PlanCatalogue | null {
  const seen = new Set<string>();
  let basic: PlanTerm | null = null;
  const pro: PlanTerm[] = [];
  for (const candidate of terms) {
    const t = object(candidate);
    if (!t || !identifier(t.id) || !identifier(t.offer_revision) || seen.has(t.id)
      || (t.plan !== 'basic' && t.plan !== 'pro') || typeof t.paid_months !== 'number' || !Number.isSafeInteger(t.paid_months)
      || !rial(t.price_rial) || !rial(t.base_price_rial) || !rial(t.monthly_equivalent_rial) || !rial(t.savings_rial) || !rial(t.comparison_price_rial)
      || (t.comparison_kind !== 'regular' && t.comparison_kind !== 'annualized_monthly')
      || BigInt(t.base_price_rial) < BigInt(t.price_rial) || BigInt(t.base_price_rial) > 10_000_000_000n
      || !label(t.display_name, 200) || !label(t.description, 2000, true)
      || typeof t.recommended !== 'boolean' || typeof t.sales_available !== 'boolean' || (!salesEnabled && t.sales_available)
      || typeof t.discount_percent !== 'number' || !Number.isInteger(t.discount_percent) || t.discount_percent < 0 || t.discount_percent > 100
      || (t.promotion_label !== undefined && !label(t.promotion_label, 200))
      || (t.promotion_ends_at !== undefined && !instant(t.promotion_ends_at))) return null;
    const price = BigInt(t.price_rial);
    const comparison = BigInt(t.comparison_price_rial);
    if (comparison < price || comparison > 120_000_000_000n
      || (t.comparison_kind === 'regular' && t.comparison_price_rial !== t.base_price_rial)
      || (t.comparison_kind === 'annualized_monthly' && (t.plan !== 'pro' || t.paid_months !== 12))
      || BigInt(t.savings_rial) !== comparison - price
      || t.discount_percent !== (comparison === 0n ? 0 : Number((comparison - price) * 100n / comparison))
      || ((t.promotion_label === undefined) !== (t.promotion_ends_at === undefined))) return null;
    if (t.plan === 'basic') {
      if (basic || t.paid_months !== 0 || t.price_rial !== '0' || t.base_price_rial !== '0' || t.monthly_equivalent_rial !== '0' || t.savings_rial !== '0' || t.discount_percent !== 0 || t.sales_available) return null;
    } else if (t.paid_months <= 0 || t.paid_months > 24 || t.price_rial === '0'
      || BigInt(t.monthly_equivalent_rial) !== ((price / 10n + BigInt(Math.floor(t.paid_months / 2))) / BigInt(t.paid_months)) * 10n) return null;
    seen.add(t.id);
    const accepted: PlanTerm = { id: t.id, offer_revision: t.offer_revision, plan: t.plan, paid_months: t.paid_months, price_rial: t.price_rial, base_price_rial: t.base_price_rial, display_name: t.display_name, description: t.description, recommended: t.recommended, discount_percent: t.discount_percent, comparison_price_rial: t.comparison_price_rial, comparison_kind: t.comparison_kind, monthly_equivalent_rial: t.monthly_equivalent_rial, savings_rial: t.savings_rial, sales_available: t.sales_available, ...(t.promotion_label === undefined ? {} : { promotion_label: t.promotion_label }), ...(t.promotion_ends_at === undefined ? {} : { promotion_ends_at: t.promotion_ends_at }) };
    if (accepted.plan === 'basic') basic = accepted;
    else pro.push(accepted);
  }
  return basic ? { catalogue_version: dynamicVersion, sales_enabled: salesEnabled, basic, pro } : null;
}

export function parsePlanCatalogue(value: unknown): PlanCatalogue | null {
  const snapshot = object(value);
  if (!snapshot || typeof snapshot.sales_enabled !== 'boolean' || !Array.isArray(snapshot.terms)) return null;
  if (snapshot.catalogue_version === dynamicVersion) return parseDynamicTerms(snapshot.terms, snapshot.sales_enabled);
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
  return basic ? { catalogue_version: String(snapshot.catalogue_version), sales_enabled: snapshot.sales_enabled, basic, pro: pro.sort((a, b) => a.paid_months - b.paid_months) } : null;
}

const dateFormat = new Intl.DateTimeFormat('fa-IR', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Tehran' });
export function subscriptionInstant(value: string) {
  return dateFormat.format(new Date(value));
}
