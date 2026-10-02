# Provider home redesign: research, scope and implementation plan

Date: 2026-10-02. Scope: provider **home tab** (`/` and `/provider/` alias),
plus the API and notification infrastructure it requires. Other tabs keep their
existing design; calendar gains targeted navigation for home/inbox actions.

## Research and product reasoning

This is desk research plus a code/flow audit, not interviews or a usability study.
The current home repeats the calendar, has no persisted inbox, and refreshes mainly
on page visibility. Operational data already exists in PostgreSQL; no analytics
vendor or second source of truth is needed.

Sources consulted:
- [NN/g: progressive disclosure](https://www.nngroup.com/articles/progressive-disclosure/):
  expose frequent decisions and defer secondary detail. Applied as a next-appointment
  block, compact daily overview, and expandable seven-day detail.
- [NN/g: dashboard visual hierarchy](https://www.nngroup.com/articles/dashboards-preattentive/):
  support quick scanning and interpretation. Applied through stable layout, plain
  labels and semantic status, rather than decorative charts.
- [Firebase: receive web messages](https://firebase.google.com/docs/cloud-messaging/web/receive-messages):
  foreground and service-worker delivery differ; reuse the existing PWA worker.
- [Firebase: token management](https://firebase.google.com/docs/cloud-messaging/manage-tokens):
  associate registration tokens with authenticated identities, update registrations
  and plan invalid-token retirement before live delivery.
- [WebKit: installed web-app push](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/):
  request permission from a direct action; iOS home-screen installation is explained
  when needed. In-app notifications remain useful without browser push permission.

Product hypotheses: an operator should identify the next customer and next action
within seconds; appointment changes must remain recoverable after a disconnection;
financial labels must avoid mistaking scheduled work or simulated payments for
money received. These need later observation with real providers.

## Information hierarchy and copy

1. Today/date, business identity, connectivity/freshness and notification bell.
2. Next or in-progress appointment with one useful action.
3. Today: active total, remaining, completed and cancelled, with explicit meanings.
4. Agenda plus free time; actions open the matching date/appointment in the calendar.
5. Recorded income, completed-service balance, distinct booked clients and profile
   views. Seven-day detail is secondary. Empty days show useful setup/share actions.
6. Notification drawer: unread count, all/unread filters, actionable items, read/all
   controls and older items. No automatic modal interruption or marketing spam.

Use «نوبت بعدی», «برنامهٔ امروز» and «دریافتی ثبت‌شده» for utility; avoid aspirational
marketing headlines in an operational tool. Permission copy explains receiving
appointment updates. Publishing/sharing nudges appear only when relevant. Success
means booking responsiveness and daily utility, not time spent on the dashboard.

## Metric contract

All day boundaries use Asia/Tehran. One repeatable database snapshot supplies home.
- Total: confirmed + in-progress + completed appointments; excludes held/cancelled.
- Remaining: confirmed + in-progress; overdue unstarted work remains visible.
- Cancelled: formerly booked appointments, excluding failed/expired checkout holds.
- Income: actual provider-entered collected amounts completed on that day; not
  quoted service value and not mock payment amount.
- Scheduled value: service snapshot prices for active appointments of the day.
- Outstanding: positive price minus collected amount for completed services only;
  this is an unrecorded balance, not verified debt.
- Working minutes: configured intervals excluding breaks; booked minutes include
  active holds; free minutes include only future available time.
- Clients: distinct clients with active appointments that day.
- Views: distinct anonymous browser keys per business/day, not verified people.
- Week: seven explicit Tehran dates ending on the chosen day, zeros included.

## Step-by-step delivery

1. Audit existing auth, appointment writes, PWA worker and home states; freeze DTOs.
2. Add an atomic home read model with focused metric/isolation tests.
3. Add transactional durable notification generation, inbox pagination/read state,
   session-authenticated event stream and reconnect recovery.
4. Add session-bound device registration with realm-aware storage and mock fanout.
5. Implement the home layout and accessible notification drawer; wire targeted links.
6. Add explicit push opt-in, disabled/unsupported/denied states, development test
   action, safe worker click handling and optional Firebase client adapter.
7. Test database isolation/deduplication/read state, mobile/desktop states, live
   updates, notification interactions and export compatibility. Inspect screenshots.
8. Document configuration, migration and future live-delivery boundary.

## MVP architecture and boundaries

PostgreSQL is the durable inbox. Appointment transactions create notifications in
the same commit. SSE sends invalidations; clients fetch authorized snapshots and
inbox pages. Reconnect/periodic fallback recovers missed updates. Every authenticated
provider session can see the same inbox and read state; no browser token is an
identity credential. Device registrations bind to the current session family.

Development simulates delivery across registered active sessions. Firebase client
registration is optional; live backend FCM sending, retries/provider-error handling,
customer delivery and native platform adapters remain future work as requested.
A real Firebase project/VAPID configuration and installed-PWA device acceptance are
required before claiming real cross-platform push. Never send private customer
information on a lock screen. Notification click targets remain same-origin and
require ordinary session validation.

## Acceptance criteria

No horizontal overflow at 320px; keyboard-usable drawer with focus return; readable
RTL labels and reduced-motion support. No fabricated statistics, hidden stale
errors or private content after failed session revalidation. Duplicate events do
not create duplicate inbox rows; reading in one device updates others. Expired and
revoked sessions cannot register/receive authorized data. No app process is started
by automated verification and no real external notification is sent.

## Delivered implementation and operating notes

The above vertical slice is implemented in `web/components/provider/home.tsx`,
`notification-center.tsx`, `push-settings.tsx`, `api/internal/shop/home.go`, and
shop/HTTP notification modules. OpenAPI and generated TypeScript include all eight
new operations. Home data, workspace identity and metric labels share one snapshot.

Apply migrations **009_notifications.sql** and **010_home_read_indexes.sql** using
the normal migration workflow before serving this version. These extend the existing
schema; no applied migration was edited. Managed development automatically enables
the mock backend and `NEXT_PUBLIC_PUSH_MODE=mock`. See [push setup](pwa-notifications.md).
Production defaults to in-app notifications only; the mock test API is unavailable.

Notification kinds currently produced are confirmed, rescheduled and cancelled
appointments, plus explicitly requested development test notices. Other kinds can
use the same persisted title/body/target model; the UI has a generic fallback.
Expired or failed checkout holds do not generate booking-cancellation notices.

Live delivery uses a three-second server revision check and SSE invalidation hints,
with a thirty-second browser fetch fallback. Each stream rechecks authentication;
there are at most six simultaneous streams per provider per server process. Extra
sessions retain fetch access. Heartbeats run every fifteen seconds; connections
renew after ten minutes. This is lightweight near-real-time delivery, not a claim
of zero latency or a large-scale message broker. A registered device whose session
family is expired/revoked is excluded from mock fanout.

Calendar deep links focus the matching appointment or explain when it moved.
Free-time actions open a prefilled manual-booking form, never silently book.
The shared gate unmounts the home/inbox during session revalidation, including
portal dialogs, while other provider tab layouts remain intact.

Verification completed: full PostgreSQL Go suite with race detection; `go vet`;
home metric/isolation/hold tests; actual two-session SSE tests through HTTP middleware
(invalidation, read synchronization and revoked-session closure); client/worker
unit tests; development helper tests. The Next production build and generated-contract/static-export checks pass.
All 18 browser regressions pass, covering home at 320/390/1280px, inbox
filtering/pagination/read/navigation, live refresh, private-portal removal, mock
notification creation and the earlier customer booking flow. Mobile home and inbox
screenshots were inspected. Browser journeys use fixture HTTP responses;
Firebase credential/device acceptance and real external sends are not claimed.

The landing footer also includes the founder-supplied eNamad seal with origin-only
referrer policy and a safe new-tab verification link. This is the supplied badge,
not an independently audited trust-status claim.
