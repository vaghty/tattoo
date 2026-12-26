/** Public subscription contract validation. No URL grants access. */
import { parseLegacyPlanCatalogue } from './subscription-legacy.ts';

// Keep existing subscription callers on the same public helper surface.
export { checkoutReturnFromSetup, checkoutSetupURL, checkoutURL, normalizeReferral,
  opaqueResourceID, pricingURL, proDurations, readCheckoutSelection, type CheckoutSelection } from './checkout-links.ts';

export { proVersion } from './subscription-legacy.ts';
import { dynamicVersion } from './catalogue-version.ts';
export { dynamicVersion } from './catalogue-version.ts';

export type DynamicTermFields = { offer_revision: string; base_price_rial: string; display_name: string; description: string; recommended: boolean; discount_percent: number; comparison_price_rial: string; comparison_kind: 'regular' | 'annualized_monthly'; monthly_equivalent_rial: string; savings_rial: string; promotion_label?: string; promotion_ends_at?: string; sales_available: boolean };
export type PlanTerm = { id: string; plan: 'basic' | 'pro'; paid_months: number; price_rial: string } & Partial<DynamicTermFields>;
export type PlanCatalogue = { catalogue_version: string; sales_enabled: boolean; basic: PlanTerm; pro: PlanTerm[]; as_of?: string; next_known_change_at?: string | null };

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
  if (snapshot?.catalogue_version === dynamicVersion) {
    if (typeof snapshot.sales_enabled !== 'boolean' || !Array.isArray(snapshot.terms) || !instant(snapshot.as_of) || (snapshot.next_known_change_at!==null&&!instant(snapshot.next_known_change_at))) return null;
    const parsed=parseDynamicTerms(snapshot.terms,snapshot.sales_enabled);
    if(!parsed)return null;
    const asOf=Date.parse(snapshot.as_of),next=snapshot.next_known_change_at===null?Infinity:Date.parse(snapshot.next_known_change_at);
    if(next<=asOf||parsed.pro.some(t=>t.promotion_ends_at&&(Date.parse(t.promotion_ends_at)<=asOf||next>Date.parse(t.promotion_ends_at))))return null;
    return {...parsed,as_of:snapshot.as_of,next_known_change_at:snapshot.next_known_change_at};
  }
  return parseLegacyPlanCatalogue(value);
}

export { subscriptionInstant } from './subscription-instant.ts';
