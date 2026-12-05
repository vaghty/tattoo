import type { Realm } from '../api/client';
import { bookingReceiptRealm } from '../booking-receipt-query.ts';

export type Notice = {
  id: string;
  kind: string;
  title: string;
  body: string;
  href: string;
  created_at: string;
  read_at: string | null;
};

export type NoticePage = { items: Notice[]; unread_count: number; next_cursor: string };

export const toastMax = 3;
export const emptyNoticePage: NoticePage = { items: [], unread_count: 0, next_cursor: '' };
const publicBusiness = /^\/business\/@[a-z][a-z0-9_-]{2,29}\/?$/;
const safeID = /^[a-zA-Z0-9_-]{1,120}$/;
const reviewID = /^cmt_[a-zA-Z0-9_-]{1,76}$/;
const notificationID = /^[1-9][0-9]{0,18}$/;
const providerPages = new Set([
  '/provider/account/', '/provider/calendar/', '/provider/profile/', '/provider/services/',
  '/provider/hours/', '/provider/clients/', '/provider/setup/', '/provider/money/',
  '/provider/offers/', '/provider/reports/', '/provider/campaigns/', '/provider/subscription/',
]);
const customerPages = new Set(['/wallet/', '/account/', '/discover/', '/offers/']);

export function foregroundRealm(pathname: string, search: URLSearchParams, tenant: boolean): Realm | null {
  // Branded hosts may carry a short-lived booking grant, not an apex account session.
  if (tenant) return null;
  const path = pathname === '/' ? pathname : pathname.replace(/\/?$/, '/');
  if (path === '/' || path.startsWith('/provider/')) return 'provider';
  if (path === '/booking/') return bookingReceiptRealm(search);
  // Payment has its own authenticated status polling; keep its recovery UI
  // independent of general inbox traffic and toasts.
  if (customerPages.has(path) || path.startsWith('/business/')) return 'customer';
  return null;
}

export function notifiedReview(value: string | null | undefined) {
  return typeof value === 'string' && reviewID.test(value) ? value : undefined;
}

export function notificationDestination(value: string, realm: Realm) {
  const fallback = realm === 'provider' ? '/' : '/account/';
  // Restrict both origin and feature parameters. Inbox content is data, never
  // a grant to invoke a route or start a payment. Visible GETs still check ownership.
  if (typeof value !== 'string' || value.length > 512 || !value.startsWith('/') || value.startsWith('//') || /[\\\s\u0000-\u001f]/.test(value)) return fallback;
  try {
    const url = new URL(value, 'https://local.invalid');
    if (url.origin !== 'https://local.invalid' || url.username || url.password) return fallback;
    const path = url.pathname;
    const getId = (name: string, prefix = '') => {
      const id = url.searchParams.get(name);
      return id && safeID.test(id) && id.startsWith(prefix) ? id : '';
    };
    const q = new URLSearchParams();
    if (path === '/booking/') {
      const id = getId('id', 'apt_');
      const request = getId('request', 'breq_');
      const requestedRealm = url.searchParams.get('realm');
      if (id && (!requestedRealm || requestedRealm === realm)) {
        q.set('realm', realm);
        q.set('id', id);
      } else if (realm === 'customer' && (request || url.searchParams.get('request') === 'list')) {
        q.set('request', request || 'list');
      } else return fallback;
    } else if (path === '/payment/') {
      const id = getId('id', 'pay_');
      const requestedRealm = url.searchParams.get('realm');
      if (!id || (requestedRealm && requestedRealm !== realm)) return fallback;
      q.set('realm', realm);
      q.set('id', id);
    } else if (realm === 'provider' && path === '/') {
      return '/';
    } else if (realm === 'provider' && providerPages.has(path)) {
      if (path === '/provider/calendar/') {
        const date = url.searchParams.get('date');
        const appointment = getId('appointment');
        const request = getId('request', 'breq_');
        if (date && /^\d{4}-\d{2}-\d{2}$/.test(date)) q.set('date', date);
        if (appointment) q.set('appointment', appointment);
        if (request || url.searchParams.get('request') === 'list') q.set('request', request || 'list');
      } else if (path === '/provider/profile/') {
        const review = notifiedReview(url.searchParams.get('review'));
        if (review) q.set('review', review);
      }
    } else if (realm === 'customer' && customerPages.has(path)) {
      return path;
    } else if (realm === 'customer' && publicBusiness.test(path)) {
      const review = notifiedReview(url.searchParams.get('review'));
      if (review) q.set('review', review);
    } else return fallback;
    return path + (q.size ? '?' + q.toString() : '');
  } catch {
    return fallback;
  }
}

// Only compare snapshots that belong to one verified principal. The initial
// head becomes the baseline; replays, read-state changes and an old unread
// backlog do not become new interruptions. No payload or cursor is persisted.
export function createInboxTracker() {
  let initialized = false;
  const seen = new Set<string>();
  return {
    reset() { initialized = false; seen.clear(); },
    reconcile(items: readonly Notice[]) {
      const fresh: Notice[] = [];
      for (const item of items) {
        if (!notificationID.test(item.id) || seen.has(item.id)) continue;
        seen.add(item.id);
        if (initialized && !item.read_at) fresh.push(item);
      }
      initialized = true;
      // The unfiltered head has 30 rows, including read items. Retain several
      // snapshots to cover multiple quick refreshes and server replay.
      while (seen.size > 240) seen.delete(seen.values().next().value!);
      return fresh;
    },
  };
}

export function noticeTone(kind: string) {
  if (kind.startsWith('review.')) return 'discussion';
  if (/payment|settlement/.test(kind)) return 'payment';
  if (/appointment|booking_request|booking/.test(kind)) return 'booking';
  return 'general';
}
