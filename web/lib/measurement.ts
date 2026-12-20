// Local schema only. No listeners, transport, identifiers, persistence or clock access.
const attempt = ['started', 'rejected', 'conflict', 'unknown', 'recovered', 'abandoned'] as const;
const outcomes = {
  discovery: ['started', 'profile_opened'],
  profile: ['started', 'booking_started', 'consultation_started'],
  booking: [...attempt, 'confirmed', 'expired', 'cancelled'],
  consultation: [...attempt, 'submitted', 'image_rejected'],
  proposal: [...attempt, 'accepted', 'declined', 'expired'],
  onboarding: [...attempt, 'registered', 'sales_closed'],
  subscription: [...attempt, 'activated', 'pending', 'failed'],
  calendar: ['started', 'first_appointment'],
} as const;

type Route = keyof typeof outcomes;
type ProductInput = {
  [R in Route]: [consent: boolean, route: R, outcome: typeof outcomes[R][number], elapsedMs: number,
    device: 'mobile' | 'desktop' | 'other', locale: 'fa' | 'other',
    network: 'online' | 'offline', business: 'salon' | 'tattoo' | 'unknown']
}[Route];

function knownRoute(value: unknown): value is Route {
  return typeof value === 'string' && Object.hasOwn(outcomes, value);
}

function durationBucket(ms: number) {
  if (!Number.isFinite(ms) || ms < 0) return null;
  if (ms < 1000) return '<1s';
  if (ms < 10000) return '1–9s';
  if (ms < 60000) return '10–59s';
  if (ms < 300000) return '1–4m';
  return '5m+';
}

// Check current opt-in for each sample. Never forward a source object or raw timing.
export function productSample(...input: ProductInput) {
  const [consent, route, outcome, elapsedMs, device, locale, network, business] = input;
  if (input.length !== 8 || consent !== true || !knownRoute(route)) return null;
  const allowed: readonly string[] = outcomes[route];
  if (!allowed.includes(outcome) ||
      !['mobile', 'desktop', 'other'].includes(device) ||
      !['fa', 'other'].includes(locale) ||
      !['online', 'offline'].includes(network) ||
      !['salon', 'tattoo', 'unknown'].includes(business)) return null;
  const duration = durationBucket(elapsedMs);
  if (!duration) return null;
  return Object.freeze({ channel: 'product', route, outcome, duration, device, locale, network, business });
}

export function operationalSample(consent: boolean, route: Route, outcome: 'started' | 'ready' | 'failed', elapsedMs: number) {
  if (arguments.length !== 4 || consent !== true || !knownRoute(route) ||
      !['started', 'ready', 'failed'].includes(outcome)) return null;
  const duration = durationBucket(elapsedMs);
  if (!duration) return null;
  return Object.freeze({ channel: 'operational', route, outcome, duration });
}
