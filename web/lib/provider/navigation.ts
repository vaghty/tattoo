import { PROVIDER_REQUESTS_HREF, PROVIDER_REPORTS_HREF, PROVIDER_SERVICES_HREF, PROVIDER_SERVICES_LABEL, PROVIDER_SETUP_HREF } from './links.ts';

export type ProviderNavigationMode = 'legacy' | 'salon' | 'tattoo' | 'locked';

const items = {
  today: { key: 'today', href: '/', label: 'امروز' },
  requests: { key: 'requests', href: PROVIDER_REQUESTS_HREF, label: 'درخواست‌های نوبت' },
  calendar: { key: 'calendar', href: '/provider/calendar/', label: 'تقویم' },
  services: { key: 'services', href: PROVIDER_SERVICES_HREF, label: PROVIDER_SERVICES_LABEL },
  profile: { key: 'profile', href: '/provider/profile/', label: 'صفحهٔ من' },
  account: { key: 'account', href: '/provider/account/', label: 'حساب و تنظیمات' },
  setup: { key: 'setup', href: PROVIDER_SETUP_HREF, label: 'ویرایش صفحهٔ کسب‌وکار' },
  history: { key: 'history', href: '/provider/calendar/history/', label: 'تاریخچهٔ نوبت‌ها' },
  clients: { key: 'clients', href: '/provider/clients/', label: 'مشتری‌ها' },
  hours: { key: 'hours', href: '/provider/hours/', label: 'ساعت کاری' },
  reports: { key: 'reports', href: PROVIDER_REPORTS_HREF, label: 'گزارش‌ها' },
  offers: { key: 'offers', href: '/provider/offers/', label: 'پیشنهادها و تخفیف‌ها' },
  wallet: { key: 'wallet', href: '/provider/money/', label: 'کیف پول' },
  subscription: { key: 'subscription', href: '/provider/subscription/', label: 'اشتراک من' },
  messaging: { key: 'messaging', href: '/provider/campaigns/', label: 'پیامک' },
} as const;

export type ProviderNavigationKey = keyof typeof items;
type NavLink = typeof items[ProviderNavigationKey];
type Group = { readonly title: string; readonly links: readonly NavLink[]; readonly accountSwitcher?: boolean };
type Menu = { readonly primary: readonly NavLink[]; readonly settings: readonly Group[] };
const group = (title: string, links: readonly NavLink[], accountSwitcher = false): Group => ({ title, links, accountSwitcher });

const account = group('حساب و صفحه', [items.account, items.setup], true);
const salonManage = [items.requests, items.history, items.clients, items.hours, items.services, items.reports, items.offers] as const;
const legacy: Menu = {
  primary: [items.today, items.calendar, items.services, items.profile],
  settings: [account, group('مدیریت کسب‌وکار', salonManage), group('مالی و ارتباط', [items.wallet, items.subscription, items.messaging])],
};
const salon: Menu = {
  primary: [items.today, items.calendar, items.services, items.account],
  settings: [account, group('مدیریت کسب‌وکار', salonManage), group('اشتراک', [items.subscription])],
};
// Do not add a questionnaire destination until its route and authorization
// exist. Neither typed menu is mounted before the server provides capabilities.
const tattoo: Menu = {
  primary: [items.requests, items.calendar, items.account],
  settings: [account, group('مدیریت کسب‌وکار', [items.profile, items.requests, items.history, items.clients, items.hours, items.reports]), group('اشتراک', [items.subscription])],
};
const locked: Menu = {
  primary: [items.account, items.subscription],
  settings: [group('حساب و اشتراک', [items.account, items.subscription], true)],
};
const none: Menu = { primary: [], settings: [] };

// UI hints, never authorization. Typed mode must be selected by a current
// server projection. The existing app explicitly uses legacy mode until then.
export function providerNavigation(mode: ProviderNavigationMode): Menu {
  switch (mode) {
    case 'legacy': return legacy;
    case 'salon': return salon;
    case 'tattoo': return tattoo;
    case 'locked': return locked;
    default: return none;
  }
}
export function providerDestination(mode: ProviderNavigationMode, key: ProviderNavigationKey): NavLink | null {
  const nav = providerNavigation(mode);
  return nav.primary.find(link => link.key === key) ??
    nav.settings.flatMap(g => g.links).find(link => link.key === key) ?? null;
}
export function activePrimaryRoute(mode: ProviderNavigationMode, active: string): ProviderNavigationKey | null {
  const nav = providerNavigation(mode).primary;
  const exact = nav.find(link => link.href === active);
  if (exact) return exact.key;
  if (mode === 'locked' || nav.length === 0) return null;
  if ((active.startsWith('/provider/calendar/') || active === items.hours.href) && nav.some(link => link.key === 'calendar')) return 'calendar';
  if (mode === 'legacy') return 'profile';
  return nav.some(link => link.key === 'account') ? 'account' : null;
}

// A missing, old, or observation-only response never paints a typed menu.
// Even a valid enforced-mode hint is not authority for any action.
export function selectProviderNavigationMode(input: unknown, typedEnabled: boolean): ProviderNavigationMode | null {
  if (!typedEnabled) return 'legacy';
  if (!input || typeof input !== 'object') return null;
  const { version, mode, business_type, provider_state } = input as Record<string, unknown>;
  if (version !== 'scheduling-access-v1' || mode !== 'enforce') return null;
  if (business_type !== 'salon' && business_type !== 'tattoo') return null;
  if (provider_state === 'allowed') return business_type;
  if (provider_state === 'subscription_required') return 'locked';
  return null;
}
