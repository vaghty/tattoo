import { readFile } from 'node:fs/promises';
import { extname, resolve, sep } from 'node:path';
import type { BrowserContext, Route } from '@playwright/test';
import type {
  Appointment, AuthProfile, BookingAvailability, BookingQuote, BookingRequest,
  BookingRequestAction, CalendarDay, CalendarSpan, CustomerBooking, ProviderHome, Workspace,
} from '../../lib/api/contract';

export type MobileActor = 'provider' | 'first' | 'second';
const mediaTypes: Record<string, string> = {
  '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css',
  '.svg': 'image/svg+xml', '.png': 'image/png', '.woff': 'font/woff',
  '.woff2': 'font/woff2', '.txt': 'text/x-component', '.json': 'application/json',
};
const minutes = (clock: string) => Number(clock.slice(0, 2)) * 60 + Number(clock.slice(3));
const clock = (n: number) => [Math.floor(n / 60), n % 60].map(part => String(part).padStart(2, '0')).join(':');
const tomorrow = (date: string) => {
  const d = new Date(date + 'T12:00:00Z');
  d.setUTCDate(d.getUTCDate() + 1);
  return d.toISOString().slice(0, 10);
};

// Shared deterministic HTTP double for the *browser* path, not backend/race evidence.
// Browser contexts remain independent. HTML, CSS and JS come from the real exported app.
export function mobileCrossRoleContract(origin: string, exportDir: string) {
  type StoredRequest = { actor: MobileActor; details: BookingRequest; bytes?: Buffer };
  const clients = new Map<MobileActor, AuthProfile>();
  const pending = new Map<MobileActor, string>();
  const requests = new Map<string, StoredRequest>();
  const bookings = new Map<string, { actor: MobileActor; data: CustomerBooking }>();
  const responseDeadline = () => new Date(Date.now() + 24 * 60 * 60_000).toISOString();
  let workspace: Workspace;
  let id = 0;
  const root = resolve(exportDir);

  function day(date: string): CalendarDay {
    const weekday = new Date(date + 'T12:00:00Z').getUTCDay();
    const intervals = workspace.document.exceptions.find(item => item.date === date)?.intervals ??
      workspace.document.week.find(item => item.day === weekday)?.intervals ?? [];
    const confirmed: Appointment[] = [];
    const occupied: { start: number; end: number; state: 'locked' | 'booked' }[] = [];
    for (const { actor, data } of bookings.values()) {
      if (data.quote.date !== date) continue;
      const start = minutes(data.quote.start);
      occupied.push({ start, end: start + data.quote.duration_minutes, state: data.status === 'held' ? 'locked' : 'booked' });
      if (data.status !== 'confirmed') continue;
      confirmed.push({
        id: data.id, client_id: actor, client_name: clients.get(actor)!.name,
        service_id: data.quote.services[0].id, service_name: data.quote.services[0].name,
        price_rial: data.quote.total_rial, starts_at: data.quote.starts_at, ends_at: data.quote.ends_at,
        status: 'confirmed', version: 1, services: data.quote.services, customer_booking: true,
      });
    }
    const spans: CalendarSpan[] = [];
    for (let m = 0; m < 1440; m += 5) {
      const row = occupied.find(item => item.start <= m && item.end > m);
      const state = row?.state ?? (intervals.some(item => minutes(item.start) <= m && minutes(item.end) > m) ? 'free' : 'closed');
      const prev = spans.at(-1);
      if (prev?.state === state) prev.end = clock(m + 5);
      else spans.push({ start: clock(m), end: clock(m + 5), state });
    }
    return { date, spans, appointments: confirmed };
  }

  function quote(offer: Pick<BookingQuote, 'duration_minutes' | 'total_rial' | 'deposit_rial'>): BookingQuote {
    const { duration_minutes, total_rial, deposit_rial } = offer;
    return {
      approval_required: true, business_id: workspace.id, username: workspace.username,
      business_name: workspace.document.name, address: workspace.document.address, workspace_version: workspace.version,
      date: '', start: '', starts_at: '', ends_at: '', duration_minutes, total_rial, deposit_rial,
      prepayment_rial: deposit_rial, guarantee_rial: '0', due_now_rial: deposit_rial,
      remaining_rial: String(Number(total_rial) - Number(deposit_rial)), mock_payment: true,
      policy_version: 'free-wallet-v1', expires_at: responseDeadline(), token: '', services: [],
    };
  }

  async function respond(route: Route, actor: MobileActor, ctx: BrowserContext) {
    const req = route.request(), url = new URL(req.url()), path = url.pathname, method = req.method();
    if (url.origin !== origin) return await route.abort('blockedbyclient');
    if (!path.startsWith('/v1/')) {
      const exportPath = path.startsWith('/business/@') ? '/business/' : path;
      const file = resolve(root, '.' + exportPath + (exportPath.endsWith('/') ? 'index.html' : ''));
      if (!file.startsWith(root + sep)) return await route.abort('blockedbyclient');
      try {
        return await route.fulfill({ contentType: mediaTypes[extname(file)] ?? 'application/octet-stream', body: await readFile(file) });
      } catch {
        return await route.fulfill({ status: 404, body: '' });
      }
    }

    const send = (json: unknown, status = 200) => route.fulfill({ status, json });
    const error = (status: number, code: string, message: string) => send({ code, message, request_id: 'mobile-fixture' }, status);
    const missing = () => error(404, 'shop.not_found', 'این مورد در دسترس نیست.');
    const forbidden = () => error(401, 'auth.session_expired', 'برای ادامه وارد شوید.');
    const realm = actor === 'provider' ? 'provider' : 'customer';
    const profile = clients.get(actor);

    if (path === '/v1/public/businesses') {
      const neighborhood = url.searchParams.get('neighborhood');
      return await send(workspace?.published && (!neighborhood || workspace.document.neighborhood === neighborhood) ? [workspace] : []);
    }
    if (workspace && path === '/v1/public/businesses/' + workspace.username) return await send(workspace);
    if (path === '/v1/public/content') return await send({ items: [], avatar_media_id: '', version: 1 });
    if (path.endsWith('/view') && path.startsWith('/v1/public/')) return await route.fulfill({ status: 204 });
    if (workspace && path.endsWith('/reviews') && path.startsWith('/v1/public/')) return await send({ count: 0, average: 0, items: [] });
    if (path === `/v1/${realm}/auth/otp/request` && method === 'POST') {
      pending.set(actor, req.postDataJSON().phone);
      return await send({ challenge_id: `test_${actor}`, test_mode: true, expires_at: responseDeadline(), resend_at: responseDeadline() }, 201);
    }
    if (path === `/v1/${realm}/auth/otp/verify` && method === 'POST') {
      const body = req.postDataJSON();
      const phone = pending.get(actor);
      if (!phone || body.code !== '123456' || body.challenge_id !== `test_${actor}`) return await forbidden();
      const logged: AuthProfile = {
        id: `fixture_${actor}`, realm, name: actor === 'provider' ? 'ارائه‌دهندهٔ آزمون' : '',
        phone, version: 1, csrf_token: `csrf_${actor}`, test_mode: true, memberships: [],
      };
      clients.set(actor, logged);
      await ctx.addCookies([{ name: `${realm}_csrf`, value: logged.csrf_token, url: origin }]);
      return await send(logged);
    }
    if (!path.startsWith(`/v1/${realm}/`) || !profile) return await forbidden();
    if (method !== 'GET' && req.headers()['x-csrf-token'] !== profile.csrf_token) return await forbidden();
    if (path === `/v1/${realm}/profile`) {
      if (method === 'PATCH') {
        clients.set(actor, { ...profile, name: req.postDataJSON().name, version: profile.version + 1 });
      }
      return await send(clients.get(actor));
    }
    if (path.endsWith('/notifications/stream')) return await route.abort('failed');
    if (path.endsWith('/notifications')) return await send({ items: [], next_cursor: '', unread_count: 0 });

    if (path === '/v1/provider/workspace') {
      if (method === 'POST') {
        const input = req.postDataJSON() as Pick<Workspace, 'document' | 'published'>;
        workspace = { id: 'biz_cross_role', version: 2, username: 'mobile-cross-role', ...input };
        workspace.document.services = workspace.document.services.map((item, index) => ({ ...item, id: `svc_fixture_${index}` }));
      }
      return await send(workspace ?? { id: '', version: 1, username: '', published: false, document: { services: [], week: [], exceptions: [] } });
    }
    if (path === '/v1/provider/home') {
      const date = url.searchParams.get('date')!;
      const daily = day(date);
      const result: ProviderHome = {
        date, generated_at: new Date().toISOString(), workspace, revision: 'cross-role',
        calendar: { date, appointments: daily.appointments ?? [], free: daily.spans.filter(item => item.state === 'free') },
        stats: { clients: 0, completed: 0, in_progress: 0, income_rial: '0', profile_views: 0 },
        summary: { total: 0, remaining: 0, completed: 0, cancelled: 0, working_minutes: 0, booked_minutes: 0, free_minutes: 0, online_bookings: 0, scheduled_rial: '0', outstanding_rial: '0' },
        week: [],
      };
      return await send(result);
    }
    if (path === '/v1/provider/calendar/range' || path === '/v1/provider/calendar') {
      const days: CalendarDay[] = [];
      const from = url.searchParams.get('from') ?? '', to = url.searchParams.get('to') ?? '';
      for (let date = from; date && date <= to && days.length < 45; date = tomorrow(date)) days.push(day(date));
      return await send({ days });
    }
    if (path === '/v1/customer/booking-requests/custom' && method === 'POST') {
      const raw = req.postDataBuffer();
      if (!raw) return await error(400, 'shop.invalid', 'درخواست معتبر نیست.');
      const form = await new globalThis.Response(new Uint8Array(raw), { headers: { 'Content-Type': req.headers()['content-type'] } }).formData();
      const note = form.get('note'), attachment = form.get('attachment');
      if (form.get('username') !== workspace.username || typeof note !== 'string' || !note.trim() || form.has('service_id')) {
        return await error(400, 'shop.invalid', 'درخواست معتبر نیست.');
      }
      const file = attachment && typeof attachment !== 'string' ? Buffer.from(await attachment.arrayBuffer()) : undefined;
      const requestID = `breq_fixture_${++id}`;
      const details: BookingRequest = {
        id: requestID, kind: 'custom', version: 1, revision: 0, state: 'requested', expires_at: responseDeadline(),
        quote: quote({ duration_minutes: 0, total_rial: '', deposit_rial: '' }),
        customer_name: profile.name, note, timeline: [],
        attachments: file ? [{ id: 'private_picture', mime: 'image/png', size_bytes: file.length }] : [],
      };
      requests.set(requestID, { actor, details, bytes: file });
      return await send({ id: requestID, version: 1 });
    }
    const split = path.split('/');
    if (split[3] === 'booking-requests') {
      if (!split[4]) {
        return await send({
          items: [...requests.values()].filter(item => (realm === 'provider' || item.actor === actor) &&
            (!url.searchParams.has('pending_custom') || item.details.state === 'requested')).reverse()
            .map(({ details }) => ({ ...details, note: undefined, attachments: undefined })),
          next_cursor: '',
        });
      }
      const item = requests.get(split[4]);
      if (!item || (realm === 'customer' && item.actor !== actor)) return await missing();
      const details = item.details;
      const suffix = split[5];
      if (!suffix && method === 'GET') return await send(details);
      if (suffix === 'attachments' && split[6] === 'private_picture' && item.bytes) {
        return await route.fulfill({ contentType: 'image/png', body: item.bytes, headers: { 'Cache-Control': 'private, no-store' } });
      }
      if (suffix === 'slots' && realm === 'customer' && details.proposal) {
        const date = url.searchParams.get('date')!;
        const result: BookingAvailability = { date, duration_minutes: details.proposal.duration_minutes, slots: [] };
        for (const entry of day(date).spans) if (entry.state === 'free') {
          for (let n = minutes(entry.start); n + result.duration_minutes <= minutes(entry.end); n += 5) {
            result.slots.push({ start: clock(n), end: clock(n + result.duration_minutes) });
          }
        }
        return await send(result);
      }
      if (suffix === 'respond' && method === 'POST') {
        const action = req.postDataJSON() as BookingRequestAction;
        if (action.version !== details.version || (realm === 'customer' && action.revision !== details.revision)) {
          return await error(409, 'booking_request.revision_changed', 'پیشنهاد عوض شده است.');
        }
        if (action.action === 'offer' && realm === 'provider' && action.duration_minutes && action.total_rial) {
          details.proposal = {
            ...quote({ duration_minutes: action.duration_minutes, total_rial: action.total_rial, deposit_rial: action.deposit_rial ?? '0' }),
            services: [{ id: details.id, name: 'سرویس اختصاصی', price_rial: action.total_rial, duration_minutes: action.duration_minutes, deposit_percent: 0, archived: false }],
          };
          details.state = 'offered';
          details.revision += 1;
        } else if (action.action === 'accept' && realm === 'customer' && details.state === 'offered' && details.proposal && action.date && action.start) {
          const start = minutes(action.start), end = start + details.proposal.duration_minutes;
          // No await between checking and storing. The double exercises UI recovery,
          // not the real database's arbitration of simultaneous transactions.
          if (!day(action.date).spans.some(span => span.state === 'free' && minutes(span.start) <= start && minutes(span.end) >= end)) {
            return await error(409, 'shop.schedule_conflict', 'این تغییر با ساعات کار یا نوبت موجود تداخل دارد. ابتدا تقویم را بررسی کنید.');
          }
          const mock = details.proposal.deposit_rial !== '0';
          const appointmentQuote: BookingQuote = {
            ...details.proposal, date: action.date, start: action.start,
            starts_at: `${action.date}T${action.start}:00+03:30`, ends_at: `${action.date}T${clock(end)}:00+03:30`,
          };
          const bookingID = `apt_fixture_${++id}`;
          bookings.set(bookingID, { actor, data: {
            id: bookingID, booking_request_id: details.id, status: mock ? 'held' : 'confirmed', quote: appointmentQuote,
            payment_mode: mock ? 'mock' : 'none', payment_status: mock ? 'pending' : 'none',
            hold_expires_at: mock ? new Date(Date.now() + 5 * 60_000).toISOString() : null, created_at: new Date().toISOString(),
          } });
          details.booking_id = bookingID;
          details.state = mock ? 'payment_pending' : 'confirmed';
        } else if (action.action === 'decline') {
          details.state = 'declined';
        } else return await error(400, 'shop.invalid', 'درخواست معتبر نیست.');
        details.version += 1;
        return await send({ id: details.id, version: details.version, booking_id: details.booking_id });
      }
    }
    if (realm === 'customer' && split[3] === 'bookings') {
      const item = bookings.get(split[4]);
      if (!item || item.actor !== actor) return await missing();
      if (!split[5]) return await send(item.data);
      if (split[5] === 'confirm' && method === 'POST' && item.data.status === 'held' && req.postDataJSON().outcome === 'success') {
        item.data = { ...item.data, status: 'confirmed', payment_status: 'simulated_succeeded', hold_expires_at: null };
        requests.get(item.data.booking_request_id!)!.details.state = 'confirmed';
        return await send(item.data);
      }
      if (split[5] === 'rating') return await send({ rating: null, version: 1, eligible: true });
      if (split[5] === 'money') return await send({ total_rial: item.data.quote.total_rial, online_rial: '0', offline_rial: '0', settlement_requested: false, available_rial: '0', payments_enabled: false, refunds_enabled: false, pending_payment: null });
    }
    return await missing();
  }

  return {
    async install(ctx: BrowserContext, actor: MobileActor) {
      await ctx.route('**/*', route => respond(route, actor, ctx));
      await ctx.routeWebSocket('**/*', socket => socket.close());
    },
  };
}
