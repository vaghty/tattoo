/** Public contract validation and allowlisted checkout navigation. No URL grants access. */
const legacyVersion = 'basic-pro-2026-11-21-v1';
export const proVersion = 'basic-pro-2026-12-03-v1';
export const proDurations = [1, 3, 6, 9, 12, 24] as const;
const launchOfferIDs = new Set<string>(proDurations.map(months => `pro-${months}m-v1`));
const monthPriceRial = 9_900_000n;
const referralPattern = /^[a-z0-9][a-z0-9_-]{3,39}$/;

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

export function normalizeReferral(value: string): string {
  const normalized = value.trim().toLowerCase();
  return referralPattern.test(normalized) ? normalized : '';
}

export function opaqueResourceID(value: unknown): value is string {
  return typeof value === 'string' && /^[A-Za-z][A-Za-z0-9_-]{1,100}$/.test(value);
}

type Search = { getAll(name: string): string[] };
export type CheckoutSelection = { offer: string; invite: string; invalidInvite: boolean };
const one = (params: Search, name: string) => {
  const candidates = params.getAll(name);
  return candidates.length === 1 ? candidates[0] : '';
};

export function readCheckoutSelection(params: Search): CheckoutSelection {
  const candidate = one(params, 'offer');
  const invite = normalizeReferral(one(params, 'ref'));
  return { offer: launchOfferIDs.has(candidate) ? candidate : '', invite, invalidInvite: Boolean(params.getAll('ref').length) && !invite };
}

function selectionQuery(selection: Pick<CheckoutSelection, 'offer' | 'invite'>) {
  const params = new URLSearchParams();
  if (launchOfferIDs.has(selection.offer)) params.set('offer', selection.offer);
  const invite = normalizeReferral(selection.invite);
  if (invite) params.set('ref', invite);
  return params;
}

export function checkoutURL(selection: Pick<CheckoutSelection, 'offer' | 'invite'> = { offer: '', invite: '' }) {
  const query = selectionQuery(selection);
  return '/provider/subscription/' + (query.size ? '?' + query.toString() : '');
}

// The return trip to public pricing must not discard an active checkout invite.
export function pricingURL(selection: Pick<CheckoutSelection, 'invite'>) {
  const invite = normalizeReferral(selection.invite);
  return '/pricing/' + (invite ? '?' + new URLSearchParams({ ref: invite }).toString() : '');
}

export function checkoutSetupURL(selection: CheckoutSelection) {
  const query = selectionQuery(selection);
  query.set('return', 'pro');
  return '/provider/setup/?' + query.toString();
}

export function checkoutReturnFromSetup(params: Search) {
  return one(params, 'return') === 'pro' ? checkoutURL(readCheckoutSelection(params)) : '';
}

const dateFormat = new Intl.DateTimeFormat('fa-IR', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Tehran' });
export function subscriptionInstant(value: string) {
  return dateFormat.format(new Date(value));
}
