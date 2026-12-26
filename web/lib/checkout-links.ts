/** Validate and preserve only supported checkout navigation parameters. */
export const proDurations = [1, 3, 6, 9, 12, 24] as const;
export const stableProOfferID = (value: unknown): value is string => typeof value === 'string' && /^[a-z0-9][a-z0-9_-]{0,63}$/.test(value) && value !== 'basic-free' && !value.startsWith('promo-');
const referralPattern = /^[a-z0-9][a-z0-9_-]{3,39}$/;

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
  return { offer: stableProOfferID(candidate) ? candidate : '', invite, invalidInvite: Boolean(params.getAll('ref').length) && !invite };
}

function selectionQuery(selection: Pick<CheckoutSelection, 'offer' | 'invite'>) {
  const params = new URLSearchParams();
  if (stableProOfferID(selection.offer)) params.set('offer', selection.offer);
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
