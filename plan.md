# Historical launch plan — 26 September 2026

This is an archived planning snapshot, not the current task list, API inventory,
implementation status or commercial contract. Its unchecked boxes describe the
September baseline; they do not mean those features are still absent. Retired
commission, guarantee-fee, penalty and deferred wallet/campaign requirements below
are preserved only as history and must not be implemented from this document.

Current authority for this standalone app is [free-wallet-sms.md](docs/free-wallet-sms.md):
`free-wallet-v1` means no commission, booking fee or customer penalty. Historical
transaction/quote snapshots remain unchanged; old quotes cannot create new bookings.
The supported release scope is one owner and one scheduling resource per business,
with separate provider and customer identities. Multi-staff scheduling and chat are
outside v1.0. Wallet, booking and consent-based paid SMS implementations already
exist; live vendor acceptance remains required.

Use the [v1.0 contract and scope](docs/v1.0/README.md),
[current task ledger](docs/v1.0/state.json) and
[verification contracts](docs/v1.0/verification.md) for new work. Parent-workspace
paths cited below are historical references, not prerequisites for a fresh clone.


## 19. MVP launch execution plan — endpoint inventory first

**Historical planning update: 2026-09-26.** This was the proposed execution plan for the Go API and matching frontend at that date. It refined sections 13–17 of the [historical proposal](proposal.md). The sections below record the September proposal and are superseded by the current local contract linked above.

### 19.1 Endpoints that existed on 26 September 2026

Verified in `api/main.go`; there are no booking, identity, payment, notification, or provider endpoints yet.

| Method | Route | Actual behavior |
|---|---|---|
| GET, HEAD | `/v1/health` | Process liveness; no dependency checks. Go's GET pattern also accepts HEAD. |
| GET, HEAD | `/v1/ready` | Checks Postgres and Redis with a bounded timeout; returns 503 on failure. |
| Any unmatched API request | `/v1/*` | JSON 404 fallback, not a business endpoint. |
| GET, HEAD | Existing exported file/directory paths under `/` | Serves `web/out` in development or `/app/public` in the image; missing paths return 404. Includes manifest, `/sw.js`, icons, fonts, and offline page. |
| Other methods | Non-API paths | 405. |

### 19.2 Historical proposed launch endpoint inventory

Everything in this table is **new**, except health/readiness above. Paths follow [chapter 52](../docs/backend/52-endpoint-catalog.md) where defined. Rows marked **extension** fill explicit gaps in that broad catalog; reconcile them with the local OpenAPI contract in Step 1 before implementation. This is the complete launch surface, not a commitment to implement every endpoint from the parent platform.

Conventions:

- All routes below start with `/v1`. `{realm}` expands to **two separate route registrations**, `customer` and `provider`, with separate authentication audiences. It is not an arbitrary realm accepted from a client.
- `I` means an idempotency key is mandatory. Require it on booking mutations even where the older endpoint catalog omits it. `V` means `If-Match` version checking. All private routes require ownership or tenant permission checks, including reads and notification acknowledgments.
- Customer scope means the authenticated customer's own records. Provider scope means a verified membership in the requested business/location, never trust a client-supplied tenant ID alone. Admin scope requires a separate principal, second factor, restricted access, reason, and audit.
- POST endpoints creating resources return 201; accepted asynchronous work returns 202 with a status resource; reads/updates return 200 or 204 as specified in OpenAPI. Failed guards return stable domain error codes, not successful-looking responses.

| Feature | Methods and paths | Caller and contract | Step |
|---|---|---|---|
| Sign-in | `POST /{realm}/auth/otp/request`; `POST /{realm}/auth/otp/verify` | Public but realm-specific; challenge ID, normalized phone, attempt/cooldown limits; no account enumeration. Provider auth is an extension to the abbreviated catalog. | 3 |
| Session | `POST /{realm}/auth/refresh`; `POST /{realm}/auth/logout` | Realm session; rotation/revocation; logout also detaches the installation binding. | 3 |
| Account | `GET /{realm}/profile`; `PATCH /{realm}/profile` | Own account; V on edit. Provider profile route is an extension. | 3 |
| Discovery | `GET /public/catalog/search`; `GET /public/catalog/neighbourhoods` | Published businesses only; bounded filters and cursor pagination. | 4 |
| Public page | `GET /public/businesses/{slug}`; `GET /public/businesses/{slug}/services` | Published, non-private DTOs; no client notes, national codes, or banking data. | 4 |
| Slots | `GET /public/businesses/{slug}/availability` | Service IDs, one practitioner, bounded date interval; availability is advisory until committed. | 5 |
| Business | `POST /provider/businesses`; `GET /provider/businesses/{id}`; `PATCH /provider/businesses/{id}` | Ownership on creation; member-only read/edit; V. GET/PATCH are extensions; publish/unpublish via validated status field. | 4 |
| Service templates | `GET /provider/service-templates` | Extension: small read-only list of common service names; no automatic price publication. | 4 |
| Services | `GET /provider/services`; `POST /provider/services`; `GET /provider/services/{id}`; `PATCH /provider/services/{id}`; `DELETE /provider/services/{id}` | Catalog permission; V for edits/archive; deletion archives referenced services. Item routes clarify catalog shorthand. | 4 |
| Deposit settings | `GET /provider/services/{id}/deposit-policy`; `PATCH /provider/services/{id}/deposit-policy` | Pricing permission; V; same service use case and validation as service editing. | 4 |
| Hours | `GET /provider/locations/{id}/hours`; `PATCH /provider/locations/{id}/hours` | Schedule permission; V; weekly intervals and breaks. | 4 |
| Dated exceptions | `GET /provider/locations/{id}/exceptions`; `POST /provider/locations/{id}/exceptions`; `PATCH /provider/locations/{id}/exceptions/{exceptionId}`; `DELETE /provider/locations/{id}/exceptions/{exceptionId}` | Extension: special opening hours/closures; V; return impacted bookings, never silently cancel them. | 4 |
| Quote | `POST /customer/bookings/quote` | Server-priced service snapshot, chosen deposit, policy version, expiry; does not reserve capacity. | 5 |
| Booking | `POST /customer/bookings`; `GET /customer/bookings`; `GET /customer/bookings/{id}` | Customer; I on create; creates hold or completes zero-deposit confirmation through the same state machine. | 5 |
| First visit | `POST /customer/bookings/{id}/first-visit` | Customer declaration only; I; attribution is server-derived and immutable. | 5 |
| Confirmation | `POST /customer/bookings/{id}/confirm` | Customer; I; server verifies capture or legitimate zero-deposit path; client cannot assert payment success. | 6 |
| Payment | `POST /customer/payments/intent`; `GET /customer/payments/{id}`; `POST /customer/payments/{id}/verify` | Own booking/payment; I on POST; intent returns approved PSP redirect URL, GET returns authoritative progress. | 6 |
| PSP events | `POST /webhooks/psp/{provider}` | Vendor verification/signature where supported; persist and deduplicate event; always inquire with PSP before capture recognition. | 6 |
| PSP browser return | `GET /payments/{provider}/return` | Extension: opaque correlated payment reference; queues verification then redirects to a fixed same-origin result screen. Final method must match selected PSP contract. Never marks paid from URL parameters. | 6 |
| Cancellation preview | `POST /{realm}/bookings/{id}/cancellation-quote` | Extension: read-only calculation despite POST; outcome/policy/version token shown before cancellation. | 7 |
| Cancellation | `POST /{realm}/bookings/{id}/cancel` | I; customer owns booking, provider has permission; validate accepted preview against current outcome before committing. | 7 |
| Reschedule | `POST /{realm}/bookings/{id}/reschedule` | I, V; atomic move; provider variant is an extension; preserve payments, attribution, and canonical cancellation clock. | 7 |
| Customer credit | `GET /customer/wallet` | Own ledger-derived compensation credit only at launch; no gift cards, top-ups or general stored-value product. | 7 |
| Refund progress | `GET /customer/refunds/{id}` | Extension: own refund, obligation vs submitted vs settled status; linked from booking detail. | 7 |
| Provider diary | `GET /provider/today`; `GET /provider/calendar`; `GET /provider/bookings/{id}` | Calendar permission, bounded date range; detail route is an extension. | 8 |
| Manual appointment | `POST /provider/bookings` | I; same capacity rules; client may have no app account; no fabricated verified identity. | 8 |
| Arrival | `PATCH /provider/bookings/{id}` | I, V; allowlisted transition to `in_progress` at valid time; not arbitrary status/money editing. | 8 |
| Completion | `POST /provider/bookings/{id}/checkout` | I; records actual service amount, balance method and receipt; triggers settlement, does not immediately pay out. | 8 |
| No-show | `POST /provider/bookings/{id}/no-show`; `POST /customer/bookings/{id}/no-show-objection` | I; grace/challenge/objection guards. Objection route is an extension; provider initiation is not immediate forfeiture. | 8 |
| Customer records | `GET /provider/clients`; `POST /provider/clients`; `PATCH /provider/clients/{id}`; `GET /provider/clients/{id}/history` | Tenant-only minimal contact, private note, booking history; V on edits; item PATCH clarifies catalog shorthand. | 8 |
| Final balance | `POST /provider/bookings/{id}/settlement-request`; `GET /customer/settlements/{id}`; `POST /customer/settlements/{id}/pay` | I on POST; exact remaining amount, customer-visible request; GET is an extension. | 8 |
| Financial identity | `POST /provider/kyc/submit`; `GET /provider/kyc/status`; `POST /provider/kyc/bank-account` | Owner permission, protected PII; new bank account suspends eligibility pending match. | 9 |
| Wallet | `GET /provider/wallet`; `GET /provider/wallet/transactions`; `GET /provider/wallet/receivables` | Finance permission; ledger-derived pending/available/owed balances. | 9 |
| Payout status | `GET /provider/payouts`; `GET /provider/payouts/{id}` | Extension: scheduled payout progress. No instant payout product at launch. | 9 |
| Disputes | `POST /customer/bookings/{id}/disputes`; `GET /customer/disputes/{id}` | Extension: I on create; freezes only relevant unpaid booking funds; support resolution is audited. | 9 |
| Inbox | `GET /{realm}/notifications`; `POST /{realm}/notifications/{id}/read`; `POST /{realm}/notifications/{id}/ack` | Extension: durable inbox with cursor/unread count; idempotent read/receipt markers; receipt is distinct from read. | 10 |
| Push installations | `POST /{realm}/devices`; `DELETE /{realm}/devices/{id}` | Authenticated upsert/remove own installation; provider variant and DELETE are extensions. Caller cannot choose a recipient user ID. | 10–11 |
| Preferences | `GET /{realm}/notification-preferences`; `PATCH /{realm}/notification-preferences` | Customer routes exist in catalog; provider variants extend it. Marketing opt-out and quiet hours; browser permission is separate. | 10 |
| Live updates | `GET /{realm}/realtime` | Extension: authenticated WebSocket upgrade; notification IDs and invalidations, replay cursor, origin check; REST remains write authority. | 10 |
| SMS receipts | `POST /webhooks/sms/{provider}` | Vendor authentication and deduplication; delivery updates only. | 3, 10 |
| Admin session | `POST /admin/auth/otp/request`; `POST /admin/auth/otp/verify`; `POST /admin/auth/mfa/verify`; `POST /admin/auth/refresh`; `POST /admin/auth/logout` | Extension: pre-provisioned admin principals only; OTP establishes a challenge session, second factor required before issuing an admin-audience session; restricted network, canonical lifetimes and audited enrollment/recovery procedure. | 9 |
| Support reads | `GET /admin/businesses`; `GET /admin/businesses/{id}`; `GET /admin/ledger/journals`; `GET /admin/reconciliation/{date}`; `GET /admin/audit-log` | Audited admin; reason required for cross-tenant access. | 9, 12 |
| Support recovery | `POST /admin/refunds/{id}/retry`; `GET /admin/dead-letters`; `POST /admin/dead-letters/{id}/replay` | I on POST; retry existing obligations/jobs only; cannot invent money movements. | 9, 12 |
| Dispute operations | `GET /admin/disputes`; `POST /admin/disputes/{id}/resolve` | Extension: I, reason/evidence; constrained domain resolution with compensating journals, no editable balances. | 9 |
| Provider safety | `POST /admin/businesses/{id}/suspend` | I; audited reason; prevents new exposure/bookings without erasing existing obligations. | 12 |

Do not add provider-side impersonation, a generic database editor, public notification sending, or an endpoint that marks payments successful. Health aliases, public version, Google OAuth, all messaging/media/social endpoints, instant payouts, and platform-wide configuration screens are deferred. Before coding, compare this subset with the parent catalog and record intentional omissions and extensions; the parent catalog describes a larger platform, not currently running code.

## 20. Evidence, scope, and decisions

### 20.1 Historical inspected baseline — 26 September 2026

| Layer | Evidence | Implication for the plan |
|---|---|---|
| API | `api/main.go`, `api/main_test.go`, `api/go.mod` | One standard-library Go server, pgx pool, Redis connection, shutdown/timeouts and routing tests. No domain schema or business handlers. Keep this foundation. |
| Frontend | `web/app`, `web/components/product-demo.tsx`, `web/lib/demo.ts`, `web/package.json`, `web/next.config.ts` | Static-export Next.js, Persian RTL, local demo quotes/slots/messages. Demo computations must not become authoritative financial or availability logic. |
| PWA | `web/app/pwa.tsx`, `web/public/sw.js`, manifest and offline page | Production-only service worker, offline navigation fallback. No push subscription, background message handler, or notification inbox. |
| Runtime | Root `Dockerfile`, `compose.yaml`, `.env.example`, README | One app image plus private Postgres and disposable Redis. App port currently binds publicly; HTTPS is not provided by Compose. |
| Deployment drift | `web/deploy/nginx.host.conf`, scripts and CSP snippet | Nginx currently serves static files without proxying `/v1`; release script expects a `web` service/version shape and pages not matching this app. Existing CSP does not allow Firebase connectivity. Treat these as unfinished integration, not a working full-stack release. |
| Validation drift | `web/package.json` vs file inventory | `yarn verify` points to absent `scripts/verify-export.mjs`. No actual browser E2E script exists here. Plan their repair before relying on these gates. |
| Source control | `git status --short` | Workspace `.git` is not a usable Git repository here. Establish actual repository/branch tracking during execution; no clean Git status or diff is claimed. |

This was a source/document review, not a runtime audit. Builds, tests, Docker, PSP, Firebase, SMS, production DNS, and live delivery were not executed or verified during this planning task.

### 20.2 Historical launch boundary — superseded

**Launch loop:** a real provider publishes a priced service → a real customer discovers it or follows a direct link → verified login → valid slot and server quote → real deposit capture or legitimate no-deposit confirmation → notification/reminder → attendance/completion → remaining balance → commission/escrow accounting → eligible bank payout. Cancellation, refund, dispute, failure recovery, and reconciliation must also close successfully.

Keep the first release to one owner/practitioner and one location per business, fixed-price services, sequential multi-service bookings with one practitioner, simple neighbourhood search, a minimal provider diary/client note, and customer booking history. Store real business/location/practitioner IDs so later staffing does not require changing booking identity. This is a pilot scope, not a paid seat restriction; preserve `CANON.subscription.per_seat_pricing`.

**Included:** OTP auth, catalog and hours, concurrent booking safety, payment and ledger, cancellations/refunds, rescheduling, manual appointments, no-show challenge, final settlement, KYC/payout/dispute, durable notifications, foreground updates, Firebase background push, transactional SMS fallback, HTTPS, backup and support recovery.

**Deferred deliberately:** customer–barber chat, barber–barber chat, uploaded portfolio/social posts/stories, reviews, favourites, campaigns, SMS-credit purchasing, advertisements, consultation pricing, multi-staff scheduling UI, groups/waitlists, loyalty, subscriptions, stored value products, instant payouts, retail, AI, GraphQL, and additional data stores. Use initials or existing neutral artwork instead of opening an upload pipeline. Hide these unavailable controls or clearly retain them only inside the labelled demo. These are later complete slices, not partially working launch features.

A paid booking alone is not launch success. A zero-deposit demo alone is not payment readiness. An FCM send accepted by Firebase is not proof the person received or read it.

### 20.3 Historical decisions — not the current open-decision register

| Decision | Proposed small default | Evidence/owner required before execution proceeds |
|---|---|---|
| PSP, refund, payout, ownership verification | One domestic provider adapter with sandbox and production credentials; no multi-vendor orchestration initially. | Product/operations select vendor and confirm current API, reconciliation export, idempotency/inquiry, refund/payout and KYC capabilities before Steps 6/9. `CANON` OPEN-3 remains unresolved. |
| Tax and custody arrangement | Implement versioned canonical calculations behind explicit configuration. | Qualified local review of `CANON` OPEN-2 and merchant/custody arrangement before live money; this plan does not supply a tax determination. |
| SMS | One transactional OTP/reminder provider, authenticated delivery callbacks, spend limits and balance alert. | Verify templates, credentials, receipts and real Iranian network delivery before Step 3 production enablement. |
| Public pages | Static `/business/?slug=...` page fetching published data; customer/provider/result shells are fixed exported routes. | Accept client-rendered provider pages for pilot. Per-provider SEO/SSR is deferred; do not assume unknown `[slug]` paths can appear in a static export. |
| In-app realtime | One authenticated WebSocket hub inside Go, backed by durable inbox and HTTP recovery. | Follows `CANON.realtime.transport`; no second realtime service, SSE transport, or Redis-only history. |
| Firebase registration | Pin compatible browser/Admin SDKs using their verified current registration contract. Prefer the documented FID model if supported by the chosen releases. | Spike existing service-worker integration and sender/receiver compatibility in Step 11; do not mix legacy token and FID registration APIs for one installation. |
| Launch operations | One host, host Nginx TLS termination, Go serving static files and APIs, private Compose dependencies. | Domain/DNS access, certificate issuance, backup destination and accountable on-call/support owner before Step 12. |
| Policy details not fixed by CANON | Versioned, explicit configuration for hold TTL, quote TTL, booking window, reminders, delivery-ack timeout, retry backoff and retention. | Resolve against chapters and selected PSP before affected slice; do not invent financial constants or silently change canonical rules. |

The local standalone context overrides copying the parent multi-module architecture. Preserve canonical realm, money, transaction and booking invariants. Parent documents contain some historical disagreements (for example auth-method lists vs messenger updates); web OTP avoids that conflict. If implementation needs a disputed behavior, record and resolve it before coding that behavior. Do not import Telegram login behavior into this web app implicitly.

## 21. Small clean architecture and data ownership

Keep one deployable Go application and one Postgres database. Keep Redis only for bounded disposable acceleration/rate limits; do not add Kafka, a service mesh, generic repositories, CQRS infrastructure, a DI framework, or another database. A small worker loop runs in the same binary and claims durable Postgres jobs. External calls always use deadlines and occur outside database transactions.

Proposed organization, created incrementally only when the first slice needs each part:

```text
api/
  main.go                       # configuration, wiring, HTTP server, worker lifecycle
  internal/httpapi/             # routing, auth/CSRF middleware, DTOs, error mapping
  internal/identity/            # OTP, realm principals, sessions, membership guards
  internal/catalog/             # business, service, schedule and discovery use cases
  internal/booking/             # availability, holds, lifecycle and attendance
  internal/money/               # integer-Rial calculations, journals, payment/refund/payout
  internal/notification/        # durable inbox, delivery policy, reminders
  internal/postgres/            # explicit SQL, transactional store implementations
  internal/integration/         # selected PSP, SMS, Firebase, KYC adapter if separate
  internal/jobs/                # leases, retries, expiry, reconciliation and dispatch
  migrations/                   # ordered, immutable-after-application SQL migrations
  openapi.yaml                  # launch HTTP contract
web/
  app/                          # static route shells and existing landing page
  components/                   # reused accessible UI, feature forms and status views
  lib/api/                      # one typed client, auth/errors/idempotency handling
  public/sw.js                  # one service worker: offline + Firebase background delivery
```

Dependency rule: transport → use cases → domain rules and narrowly defined ports; Postgres and external adapters implement those ports; `main.go` wires them. Use interfaces only at actual I/O/testing boundaries. Pure money, interval and state-machine rules know nothing about HTTP, Firebase or pgx. A use case owns the transaction and passes one shared transaction-bound store to booking, ledger and outbox writes; do not let independent repositories commit half a use case.

| Data family | Minimum persisted records and constraints |
|---|---|
| Identity | Separate customer/provider/admin principals; hashed OTP challenges and refresh/session material; memberships; token audience/session revocation. Never one generic user record that bypasses realm isolation. |
| Supply | Businesses, location/practitioner, priced services, hours, dated exceptions; foreign keys and tenant scope; version columns; archive instead of deleting booked services. |
| Booking | Bookings, immutable service/price/deposit/policy/origin snapshot, status events, hold expiry, first-visit declaration and original start/cancellation basis. Database GiST exclusion over practitioner and half-open time range for `held`, `confirmed`, `in_progress`. |
| Money | Payment attempts/PSP references, balanced append-only journals and entries, refunds, settlement requests, payout attempts, disputes and KYC facts. Unique external references and unique journal operation keys; wallet derived from ledger. |
| Delivery | Transactional outbox/jobs, notifications, per-channel delivery attempts, installation bindings, preferences; unique event/recipient/kind and reminder booking/version keys. |
| Operations | Scoped idempotency keys with request hash and saved response, audit entries, reconciliation runs/issues; retention and access controls. |

Postgres owns all durable facts. Identity and money safety must survive a Redis flush. Where rate-limit safety depends on Redis, fail closed for OTP abuse control during outage or use a durable fallback; never silently remove limits. Keep existing readiness dependency semantics until an explicit change is tested.

API contract: integer-Rial strings on the wire, `int64` arithmetic and integer database columns, checked overflow and canonical rounding; UTC RFC3339 timestamps and `timestamptz`; Jalali/Asia-Tehran and Toman only at display boundaries. Use prefixed public IDs, cursor pagination, stable error codes, bounded bodies/ranges, and optimistic version checks. Document exact DTOs and permissions before connecting each UI. Generate or validate TypeScript types from the same OpenAPI contract; avoid a second handwritten financial model in the browser.

### 21.1 Frontend design direction — a small, lively appointment app

**Decision:** retain the existing Barbers Fire identity. `web/app/globals.css`, the supplied `web/public/logo.svg`, and the Fire patterns in `../ui/vaghty-design-system.html` govern this app. The sibling frontend has a newer Fire design document, but some parent rules still describe dark/azure, Flutter-only provider screens and localStorage sessions. Those historical instructions do not replace this explicitly requested web provider MVP, its local palette, or Go-issued HttpOnly cookies. Do not import the sibling app, its theme catalogue or its mock data.

| Design decision | Minimal launch treatment |
|---|---|
| Palette | Keep action `#CA2A02`, canvas `#FAF7F6`, surface `#FFFFFF`, text `#201B18`, border `#E7DED9`, confirmed text `#0B572F`. Add warning/danger semantic pairs from the Fire reference only when needed. Status always has text/icon as well as colour. |
| Type | Self-hosted Vazirmatn for forms, money, dates and body; existing Lalezar for short page headings. Product body/input 16px, secondary labels 14px; never reuse the demo's miniature 8–11px labels for real transactions. No new fonts. |
| Layout | Persian RTL, light theme first, thumb-friendly bottom navigation, one primary action per decision. Mobile single column; desktop retains the same flows with a readable width and optional summary column. No phone-frame decoration around the real app. |
| Shape | Existing Button/Dialog foundation; service rows, generous slot buttons, compact status chips, receipt rows and a simple appointment agenda. Use existing radius/spacing tokens; no new component library or general dashboard kit. |
| Playfulness | Selection ticks, responsive slot highlighting, a small confirmation check and friendly Persian copy. A confirmed appointment can say «نوبتت رزرو شد». Pending payment says «در حال بررسی پرداخت». No confetti, invented scarcity, noisy background motion or celebration before server confirmation. |
| Motion | Reuse the installed Motion package only for a useful interaction; prefer CSS for colour/press changes. Approximately 160–240ms for selection/sheet transitions from the design reference. Honour reduced motion, never delay navigation or block a form submission for animation. |
| Accessibility | At least 44px targets, visible focus, labelled fields, focus-managed Dialog, one `#main`, announced errors/status changes, keyboard operation and 200% zoom. Safe-area and keyboard space keep the sticky action above the mobile keyboard. |
| Copy and locale | Persian-first launch, Toman display from exact Rial strings, clear unit labels, Tehran/Jalali dates; isolate phone/IBAN/reference strings with LTR direction. Keep strings/formatters centralized for later English, but do not add a translation platform or language selector now. |

Two recurring compositions carry the product, using familiar service and appointment vocabulary:

```text
Customer                              Provider
Business name + address               Today + date + notifications
Services -> day/time -> review        Next appointment + status
Selected service rows                 Chronological appointment list
Price + deposit + cancellation        Add appointment / open detail
Sticky next/confirm action            Today | Calendar | Clients | My page
Discover | My bookings | Account       Money/settings inside My page
```

Labels describe the launch scope: notifications use a bell/inbox, not a Messages tab suggesting chat. Keep chat, story rings, reviews, upload buttons and advertising controls out of real account screens. Preserve the labelled landing demo separately if useful. Confirmation/detail pages use calm receipts and a clear next action; cancellation/refund pages use precise amounts and status rather than playful copy.

### 21.2 Route and API map — fixed shells, real records

All entries below are proposed exported pages, not existing routes. A query ID identifies the resource; API ownership checks remain authoritative. Use a fixed shell plus client fetch for changing data; do not introduce unknown dynamic `[id]` paths, Next server actions, middleware auth or a Node runtime. Wrap query-reading client components in Suspense where required by the production build. [Next static SPA guidance](https://nextjs.org/docs/app/guides/single-page-applications), [query/Suspense guidance](https://nextjs.org/docs/messages/missing-suspense-with-csr-bailout).

| Page / navigation destination | API families from §19; minimum complete interaction |
|---|---|
| `/` | Existing landing; real discover/provider-start links only after release gates. Demo remains explicitly labelled. |
| `/login/?realm=customer|provider&next=...` | Realm OTP/session; resume an allowlisted same-origin destination after verification. |
| `/discover/` | Public search/neighbourhoods; compact filters, result list and useful empty state. |
| `/business/?slug=...` | Public profile/services; selected services, direct link, address and booking entry. |
| `/book/?slug=...` | Public availability + customer quote/create/first-visit/confirm + payment intent; one short services/time/review flow, not separate wizard infrastructure. |
| `/bookings/`; `/booking/?id=...` | Customer list/detail, cancel/reschedule, refund/credit, no-show objection and dispute form/status. Keep recovery in the same detail screen. |
| `/payment/?id=...` | Payment status/verify; shared result presentation for deposit and final balance, with link back to booking. |
| `/settlement/?id=...` | Customer settlement read/pay; exact remaining amount and receipt; reuses payment result. |
| `/account/` | Customer profile, compensation-credit view, preferences and logout. No general wallet/top-up product. |
| `/provider/` | Today response; next appointment, unpaid items and add appointment. |
| `/provider/calendar/?date=...` | Calendar and manual-booking form; agenda/day navigation, no drag/drop or heavy scheduler library. |
| `/provider/booking/?id=...` | Detail, arrival, checkout, no-show, cancel/reschedule and settlement request; one shared booking detail presentation with authorized actions. |
| `/provider/clients/?id=...` | Client list and optional detail panel; create/edit/history/private note. |
| `/provider/setup/` | Resumable business creation, profile/services/deposit policy/hours/exceptions/publish; also the My page editing destination after onboarding. |
| `/provider/money/?payout=...` | Wallet/transactions/receivables, KYC status/form/bank account and payout list/detail; sections rather than another dashboard. |
| `/provider/account/` | Provider profile/preferences/logout; explicit separate realm session. |
| `/notifications/?realm=customer|provider` | Correct realm inbox/read/ack; in-app and OS links resolve to the correct protected detail page. |
| `/admin/login/`; `/admin/` | Separate OTP/MFA and restricted support list/detail panels for the existing admin APIs; no public navigation entry. Static shell is not a security boundary. |

Use query parameters for shareable filters/date/record IDs, never phone, OTP, banking data, session credentials or trusted attribution flags. Back/forward restores navigation state, then refreshes availability/quote before allowing a command. An unpublished or unauthorized resource has a neutral unavailable state and a safe back action; it must not leave stale private content visible.

### 21.3 Small frontend integration boundary and changeability

- **Structure:** thin route pages compose `components/customer`, `components/provider` and shared `components/ui`; add folders only when used. `lib/api` owns generated contract types, one fetch wrapper and small feature functions. `lib/format` owns money/date/phone formatting; booking draft state stays inside the booking flow. No copy of backend pricing or state-transition logic in React.
- **State:** ordinary React state/reducers for forms and the booking draft; a small realm session context for identity/bootstrap. Start with explicit resource hooks and targeted refresh after mutations, not a custom global cache or Redux. Ignore/abort stale reads when selections, account or routes change; Effects must clean up sockets, subscriptions and timers. [React request-race guidance](https://react.dev/reference/react/useEffect).
- **Authentication contract:** `/profile` responses must include the current principal and authorized business/location/practitioner membership IDs needed for bootstrap; provider setup must resume after a fresh login, not depend on a creation response saved in a tab. Detail responses expose permitted actions/versions; these guide the UI while the server still enforces guards. Specify CSRF-token acquisition through existing auth/bootstrap responses in Step 1, plus pre-auth Origin protection. No additional bootstrap endpoint is needed.
- **Transport:** same-origin `/v1`; one refresh in flight per realm; send credentials/CSRF and preserve command keys. Parse stable error codes into field errors or a recovery action. Cancelled HTTP requests do not prove cancelled server operations. Do not auto-retry a payment with a fresh intent/key after timeout.
- **Precision:** money remains integer strings in API types; format via exact integer operations and convert only bounded UI inputs. Never parse arbitrary Rial values into floating-point `Number` for totals. Show server-supplied totals/refund outcomes/policy text and versions. Server expiry times drive countdowns; clock display never decides slot ownership.
- **Recovery:** keep only an opaque operation key and returned resource ID, namespaced by realm/principal, in sessionStorage if needed to resume a redirect; no tokens, profiles, private notes, KYC or financial payload snapshots. Reuse that logical key with its exact request, or fetch the known resource/status before another command. Clear account-bound state on logout/realm change, abort outstanding loads and discard their late results. Server data is authoritative after restart.
- **Minimal dependencies:** keep Next, React, Tailwind, existing Radix Button/Dialog, Lucide and local fonts. Add only Firebase/browser testing/contract tooling when their step needs it. Native labelled inputs and small validation helpers first; no calendar engine, chart kit, rich-text editor, theme builder or generic form framework.
- **Performance:** keep landing/public shell static; lazy-load Firebase after capability/consent flow and isolate admin code from customer/provider imports. Fetch independent reads together; do not waterfall every row. Bound lists using API cursors and one active resource/poll per visible screen. Stop timers on unmount; reconnect/focus refresh without polling hidden tabs continuously. Define measured bundle budgets from the Step 1 baseline; initial launch target is p75 LCP ≤2.5s, INP ≤200ms and CLS ≤0.1 on the agreed pilot profile, with field verification after launch, not a claimed result.
- **Future changes:** semantic tokens allow palette updates; typed API functions allow endpoint evolution; fixed page shells can later receive SSR without rewriting feature components. Add a query-cache library only if repeated invalidation complexity justifies it. Introduce staffing, chat and media as separately completed slices. Do not build their abstractions, switches or empty tabs now.

**One reusable state vocabulary:** loading, empty, ready, submitting, confirmed, recoverable error, unavailable/forbidden, session expired and offline. Add pending/unknown external outcome where money is involved. Offline never queues booking, money or profile commands for later silent execution. Inputs can remain visible in memory, but submission requires reconnection and revalidation. A read-only inbox acknowledgment may be optimistic; bookings, payments, payouts, refunds and publication require server acknowledgment.

## 22. Ordered implementation steps and exit gates

Historical checklist only. The boxes were left unchecked by the September planning task and do not track subsequent implementation. Execute current dependency-ready cards from [the v1.0 ledger](docs/v1.0/state.json). The remaining text in this section records the original proposed sequence and acceptance gates.

### Step 1 — Freeze the contract and restore a reproducible baseline

**Backend and shared work**

- [ ] Establish the correct repository/branch and record existing edits without overwriting them. Keep work inside `barbers/`; parent code is reference only.
- [ ] Turn §19 into the local OpenAPI contract with auth, errors, DTOs, state changes, idempotency and callback contracts. Mark extensions and omissions relative to chapter 52.
- [ ] Record the decisions in §20.3, exact environment-variable names and secret ownership. Align the declared Go version with the build toolchain; pin approved dependencies and image versions deliberately.
- [ ] Repair the missing export verification script and make release commands target this app, not the larger sibling frontend.
- [ ] Capture baseline results: `go test ./...`, `go vet ./...`, `yarn typecheck`, `yarn build`, then repaired `yarn verify`. Add browser test tooling when the first actual flow exists.

**Frontend integration — execute with this backend step**

- [ ] Inventory the fixed routes in §21.2 and record each screen/action against §19's existing proposed endpoints; write request/response examples including failures before component work. Add membership IDs, allowed actions, CSRF bootstrap, hold expiry, currency strings and async status links to the contract where the screens require them.
- [ ] Define the token aliases, app shell, primary navigation and reusable state vocabulary from §21.1. Keep the landing layout separate; do not refactor the entire demo before shipping a real slice.
- [ ] Establish generated TypeScript contract checks and export verification for the exact page list. Add Playwright with customer/provider contexts against this app's Go-served export when Step 3 lands.

**Frontend proof:** screen/action/API matrix has no invented route or dead CTA; production static build can render shells without a user, live API or secret at build time. Record baseline JS/CSS sizes and the 320px/mobile/desktop layouts.

**Done:** fresh checkout can reproducibly build; all failures are understood; one API contract maps every launch action to a screen and use case. No claim that unrun commands passed.

### Step 2 — Database, transaction boundary and durable work

**Backend and shared work**

- [ ] Add a small migration command/path with migration version tracking and locking; run migrations once as a release task, not opportunistically from every request/replica.
- [ ] Introduce shared transaction execution, request IDs, structured redacted logs, consistent errors and server-side validation. Create identity/idempotency/audit/outbox foundations; add feature tables only in their owning steps.
- [ ] Persist idempotency by realm, actor, operation and logical key with request hash, in-flight state and stored result. Same key/body replays; changed body conflicts; concurrent identical commands cannot both execute.
- [ ] Add leased Postgres jobs with bounded attempts/backoff, retry time, terminal failure, replay audit and shutdown handling. Use database time for leases. Workers must tolerate duplicate delivery and crashes after remote success.

**Frontend integration — execute with this backend step**

- [ ] Add the single typed fetch wrapper: credentials, CSRF, bounded reads, request ID, field errors, `If-Match`, cursor handling and stable command key. Reserve server-derived request IDs for support rather than exposing database errors.
- [ ] Implement a small shared form/status pattern with inline validation, submit lock and a recoverable failure banner. A 202 links to a status resource; a timeout says outcome unknown rather than failed/succeeded.
- [ ] Map 401 to one realm refresh then login; 403/404 to safe unavailable state; 409 to conflict recovery; 412 to reload/compare; 429 to server retry timing; 5xx/offline to a safe retry. Avoid automatic retries for deterministic validation failures.

**Frontend proof:** fixtures exercise error states, then real API tests prove repeated clicks/refresh do not create a second command. A failed save retains safe in-memory inputs and never displays a saved toast.

**Done:** restart preserves queued work; two workers cannot simultaneously own a live lease; killed workers recover through lease expiry; duplicate logical writes return one result. Migration from empty database and from previous version works against real Postgres.

### Step 3 — Real customer/provider login and authorization

**Backend and shared work**

- [ ] Add phone normalization including Persian/Arabic digits; real OTP SMS request/verify with canonical expiry, attempt and resend limits. Store protected OTP material, not plaintext; mocks are test/local-only and production startup rejects mock credentials/mode.
- [ ] Implement separate customer/provider principals and audiences, canonical session lifetimes, refresh rotation/reuse handling, revoke/logout. Use secure HttpOnly realm-specific cookies with narrowly scoped paths and explicit SameSite policy; no session tokens in localStorage.
- [ ] Add CSRF token/origin protection to state-changing cookie-authenticated requests, authentication rate limits and generic login errors. PSP callbacks use independent vendor validation, not browser CSRF rules.
- [ ] Build login, refresh, account and logout screens; preserve a safe same-origin return path to interrupted booking. Central client handles expired sessions without reissuing financial commands with fresh idempotency keys.

**Frontend integration — execute with this backend step**

- [ ] Build `/login/` with an explicit customer/provider choice, phone input, single accessible OTP input supporting paste/autofill, resend countdown from server expiry and edit-phone action. Keep the intended booking selection in safe draft state; do not reserve a slot during login by accident.
- [ ] Bootstrap session via the correct realm profile, then show only that realm's navigation. Provider without a business goes to setup; provider with membership resumes setup/Today. Separate account pages provide supported profile edits and logout; verified phone is read-only until a proper change-phone flow exists.
- [ ] Preserve allowlisted return paths, clear private screen data on logout/account change, and coordinate cross-tab logout without broadcasting secrets. Show loading before session resolution to prevent an unauthorized-content flash.

**Frontend proof:** customer and provider can independently sign in, reload and resume; OTP errors/expiry and SMS outage are actionable; switching/logging out cannot display the previous account's booking, notes or notifications.

**Done:** real SMS login works; expired/reused OTP fails; customer credentials fail provider routes and vice versa; two tenants cannot read/edit one another; logout revokes session and installation association. SMS outage presents retry state, never fake login success.

### Step 4 — Provider publishes a genuinely bookable catalog

**Backend and shared work**

- [ ] Build resumable provider setup: name/address/neighbourhood, coordinates where needed, services from editable templates or custom entries, fixed prices/durations/deposit policies, weekly hours/breaks and dated exceptions.
- [ ] Create one location/practitioner per business for the pilot; explicit ownership/membership on every command/query. Publishing requires complete valid public data and at least one service/hours combination.
- [ ] Build public `/business/?slug=...`, neighbourhood discovery, service selection and direct share link. Use indexed Postgres filters; no search cluster. Ensure archived/unpublished services cannot be newly booked.
- [ ] Defer upload UI; never accept unrestricted external image fetch URLs. Keep demo routes/content visibly distinct from real business data.

**Frontend integration — execute with this backend step**

- [ ] `/provider/setup/` contains short saveable sections: business details → services → working hours → publish. Use the current membership to reload progress. Standard service titles are editable; price, duration and deposit settings remain explicit. KYC is a later Money section, not onboarding friction.
- [ ] Reuse a service editor Dialog, weekly-hours rows and date-exception form. For 412 show the latest server version and preserve the unsaved draft for comparison; no silent overwrite. Explain affected appointments before an hours/closure change.
- [ ] `/discover/` uses neighbourhood/filter controls and cursor results; `/business/` shows real public profile, service rows, address/hours and share link. Initials replace missing photos. No mock ratings or empty story/message tabs.

**Frontend proof:** a provider publishes through the form and another browser discovers the real service; save/reload/edit/archive and empty/unpublished states work. The share link preserves direct-link attribution through login and booking without trusting client labels.

**Done:** provider A publishes and edits; a separate customer device sees persisted updates; provider B cannot change A's records; reload preserves setup. Financial KYC does not gate publication or booking.

### Step 5 — Availability, quote and concurrency-safe booking

**Backend and shared work**

- [ ] Compute full contiguous duration for selected services, with opening exceptions, breaks, buffers, lead time and booking horizon. Use actual occupied ranges and server time, not `web/lib/demo.ts` slots.
- [ ] Quote entirely on server: snapshot total, deposit floor, chosen amount, fee, policy version and attribution. Respect zero floor and optional above-floor payment; fee depends on actual deposit selection. Reject stale quote/service versions with a refreshed quote requiring acceptance.
- [ ] Persist trusted catalog/direct-link origin; accept first-visit declaration only from customer. Absent declaration cannot become commission by default; serialize first-charge eligibility for the business/customer pair.
- [ ] Create booking plus holds/status events/idempotency/outbox atomically. Enforce overlap in Postgres using `btree_gist`/exclusion as appropriate; one shared implementation for online and manual booking.
- [ ] Expire holds through the durable worker and recheck expiry under lock before payment confirmation. An expired row must be transitioned before the slot becomes reusable; do not put a moving `now()` condition into the exclusion index.
- [ ] Connect real quote/slot/booking UI with loading, unavailable, retry and conflict-alternative states. Finish zero-deposit confirmation without opening a gateway.

**Frontend integration — execute with this backend step**

- [ ] `/book/` reuses service selection, a compact Jalali day strip and accessible slot grid, then a receipt-style review. Selection changes invalidate the old slot/quote; an old response cannot overwrite the new selection. Preserve non-sensitive selections through Back/login, then revalidate.
- [ ] Review displays service total, deposit floor, chosen deposit, guarantee fee, due now, remaining balance and cancellation conditions from the server. Use a simple amount input plus floor/full choices instead of a complex slider. Ask first-visit declaration with no preselected answer. Specify an optional declaration in quote/create input so zero-deposit create can confirm atomically without racing a later first-visit request; the separate declaration endpoint is for an existing unconfirmed booking. Send it before confirmation/commission evaluation; an omitted answer never implies a first visit.
- [ ] Keep one primary action: choose time, review, confirm without payment or continue to payment. Hold countdown comes from server expiry; a conflict offers real alternatives and never invents availability. Existing hold/booking resumes by ID after refresh.
- [ ] Add `/bookings/` and `/booking/` now so zero-deposit confirmation has a permanent destination and real history, not just a transient success dialog.

**Frontend proof:** two browsers contest a slot, one succeeds and the other recovers; no-deposit completes end to end. Back/date changes, expired hold, stale price and an unverified session cannot confirm old data.

**Done:** parallel requests for one slot produce exactly one occupying booking; a restart cannot lose it. Full duration must fit; quote tampering fails; price edits cannot change existing snapshots; zero-deposit booking is confirmed and no guarantee fee is charged when nothing is paid.

### Step 6 — Real payment capture and balanced ledger

**Backend and shared work**

- [ ] Implement pure integer-Rial price/fee/VAT/commission primitives and balanced journals first, using canonical configuration and policy versions. Enforce unique operation posting and prevent unbalanced journal persistence.
- [ ] Implement the selected PSP adapter for intent, query verification, refund and payout/status as supported. Establish merchant/reference/amount/currency matching, authenticated callbacks, replay defense and bounded request timeouts.
- [ ] Persist a payment operation before external invocation. Call PSP outside transactions. Apply authoritative verification under booking/payment locks: capture journal, booking confirmation, idempotency result and outbox commit together.
- [ ] Treat timeout as unknown, not failed. Query/reconcile original reference before retrying a money-moving call; use deterministic provider idempotency where supported. If no safe inquiry/dedup exists, block blind retries and route to reconciliation.
- [ ] Resolve late capture after expired/reassigned hold without resurrecting a terminal booking or stealing capacity: record captured liability, create full refund obligation, notify customer and alert support.
- [ ] Build gateway redirect/result page with pending verification, confirmed, failed and refund-pending states. On refresh/customer return without cookie, reauthenticate and retrieve own payment status. Callback query flags never prove payment.

**Frontend integration — execute with this backend step**

- [ ] Review's payment action creates one intent and navigates only to its server-approved PSP destination. Disable duplicate taps while retaining the logical command key; no payment mutation runs merely from a render Effect.
- [ ] `/payment/?id=...` fetches/requests verification, then polls status with bounded backoff while visible. Present checking, captured/confirmed, declined, unknown and refund-pending distinctly. After the polling limit show Check again plus booking/support link, not an endless spinner or a new charge button.
- [ ] Show success/confirmation motion only after booking detail confirms the appointment. Display a durable receipt/reference; an amount captured for an expired hold shows refund progress instead. A logged-out PSP return reauthenticates then resumes the same payment.

**Frontend proof:** refresh, double click, offline return, forged `success` query, delayed callback and lost cookie cannot fabricate confirmation or charge twice. Customer can leave the result page and later recover the exact state from booking history.

**Done:** sandbox capture persists one balanced journal and one confirmation despite repeated callbacks, double clicks, lost redirect and process crash. Wrong amount/reference is rejected. Unknown outcome stays reconcilable. Live capture remains blocked until PSP/tax/custody decisions close.

### Step 7 — Cancellation, refunds and rescheduling close the failure loop

**Backend and shared work**

- [ ] Implement a pure cancellation resolver using original snapshot and canonical tiers; refund every amount above floor in every tier. Business cancellation returns deposit/fee and records business-funded compensation; platform cannot fund it implicitly.
- [ ] Separate preview from confirmation; revalidate preview when time or booking version changes. Commit cancellation, release slot, refund obligation/journals, compensation obligation and notifications atomically.
- [ ] Dispatch refund asynchronously and track requested/submitted/unknown/succeeded/failed. Use cumulative captured-minus-refunded bounds and inquiry before ambiguous retries. UI says pending until original-method return is verified.
- [ ] Move appointments atomically; a conflict leaves the old slot and money untouched. Preserve original price/origin and apply chapter 19's cancellation-clock rule; supersede old reminder jobs.

**Frontend integration — execute with this backend step**

- [ ] On either realm's booking detail, open a cancellation Dialog that fetches the preview and shows refunded amount, retained amount/fee and timing before a separate final confirmation. Include accepted preview/version; changed costs require renewed acceptance.
- [ ] Show refund requested/submitted/returned/needs attention in booking detail, backed by refund status, with compensation credit linked to Account where applicable. Never use a generic success toast to imply funds reached the bank.
- [ ] Reschedule reuses the slot picker with old/new appointment summaries. Retain the original booking on failure; explain any policy/cancellation-clock change before committing. Refresh booking list, detail and provider calendar after success.

**Frontend proof:** cancel preview can be dismissed without mutation; stale preview is replaced safely; failed refunds remain visible; failed moves preserve the original appointment. Every state has a route back to the appointment and support.

**Done:** test each cancellation boundary, zero floor, partial/full deposit, provider fault, above-floor refund, duplicate cancel and delayed refund. A failed PSP refund remains an actionable liability, not a deleted booking. Reschedule-vs-booking and cancel-vs-capture races reconcile correctly.

### Step 8 — Close the provider's working day

**Backend and shared work**

- [ ] Build Today/calendar, next appointment, manual booking, minimal client history/private note, arrival, checkout and remaining-balance views. Manual booking supports a client without an account; it never creates a verified customer implicitly.
- [ ] Record cash/on-site balance payment as an explicit receipt; do not represent offline cash as PSP capture. Alternatively issue a customer settlement request paid through the same PSP verification path. Prevent concurrent cash receipt and online payment from over-collecting.
- [ ] Keep original booking amount separate from on-site actual amount; changes do not retroactively alter original-basis commission/guarantee. Completed bookings are immutable; corrections are compensating records.
- [ ] Enforce no-show grace, customer challenge and objection window. Provide objection in the authenticated customer screen and a safe login link in SMS; never charge solely because a timer fired.

**Frontend integration — execute with this backend step**

- [ ] Build provider Today from its composed response; Calendar is a bounded day agenda with date navigation. Add manual appointment from a small form using the same services/slots; select/create a client without demanding an app account. No drag/drop scheduling.
- [ ] `/provider/booking/` shows permitted next actions: start, complete, request balance, cancel/move or no-show challenge. Checkout separates original total, actual amount, prior deposit and outstanding balance; choose cash/on-site receipt or online request, with explicit confirmation of what is recorded.
- [ ] `/settlement/` shows the customer's exact balance and reuses the PSP path. Client list/detail supports contact/history/private note with visible saving/error state. No-show challenge and objection deadlines are visible on both appropriate booking views; object via authenticated customer action.

**Frontend proof:** a provider runs a day from the phone UI, including walk-in and online appointment; customer pays a balance or sees the correct cash receipt. Conflicting balance submissions refresh authoritative status; private notes never reach customer/public views.

**Done:** one customer appointment and one phone/walk-in appointment complete through the real UI. Provider sees correct paid/remaining amount; customer sees receipt. Invalid/early transitions fail; no-show challenge survives restart; private notes never appear publicly or to another tenant.

### Step 9 — KYC, dispute window, settlement and bank payout

**Backend and shared work**

- [ ] Implement national-code/Sheba validation and real ownership inquiry; encrypt/protect financial identifiers and audit access. Payout eligibility is derived at the money boundary; neither admin nor a boolean override can bypass it.
- [ ] After completion, recognize correct escrow/payable/revenue/commission entries, including direct-link/repeat exemptions and commission receivables without platform payment. Mature funds only after the canonical dispute window.
- [ ] Provide customer dispute submission and minimal admin case review; freeze only related booking funds. Support resolution invokes constrained domain rules and compensating records, never edits historical journals.
- [ ] Run scheduled payout jobs from available balance net of receivables, reserve funds atomically, invoke PSP and reconcile bank status. Retry/reconcile unknown outcomes without duplicate transfer. Bank-account changes require re-verification.
- [ ] Build provider wallet/payout progress and minimal authenticated support views for refunds, disputes, reconciliation and dead-letter replay. Admin access uses a separate approved identity path with mandatory second factor; never provider credentials promoted in-place.
- [ ] Add daily PSP-to-ledger and custody reconciliation, including captures/refunds/payouts, unmatched references and pending liabilities. Alert and pause affected payout processing for unexplained mismatches.

**Frontend integration — execute with this backend step**

- [ ] `/provider/money/` uses four clear server balances: pending, available, paid-out history and owed commission, with transaction rows. Explain why funds are held and when eligible; do not imply a withdrawal action or instant payout endpoint exists.
- [ ] Put KYC/Sheba form and progress in the same page, with LTR input isolation, redacted saved data and rejection correction. Account change explicitly explains re-verification. Customer booking detail includes dispute submission and case status within the permitted window.
- [ ] `/admin/login/` completes OTP then MFA; `/admin/` is a plain restricted operational list/detail shell, not a dashboard project. Use existing business, reconciliation, journal, dispute, refund retry, job replay and audit APIs; require reason and confirmation for recovery/suspension actions.

**Frontend proof:** server eligibility controls available actions; pending payout is not labelled paid; full financial identifiers are not cached. Real customer dispute/provider wallet/support resolution agree, and a provider session cannot load admin data.

**Done:** verified provider receives an actual payout in the controlled launch rehearsal; unverified/mismatched provider cannot. Disputed funds cannot mature; duplicate jobs cannot pay twice; ledger and PSP/bank records reconcile. A successful deposit with no operational payout path does not pass this gate.

### Step 10 — Durable in-app notifications and reminders

**Backend and shared work**

- [ ] Persist notifications from committed outbox events: booking confirmation/change/cancel, attendance challenge, reminder, payment/refund status, settlement request and payout status. Recipient and tenant are derived server-side.
- [ ] Build customer/provider bell, unread count, inbox and safe detail links. Store read separately from delivery acknowledgment. Foreground toasts are projections of durable records, not the only copy of an event.
- [ ] Add one authenticated WebSocket hub with origin validation, bounded connections/queues, ping/pong, event IDs and replay cursor. REST remains the business write channel; reconnect/history endpoints recover missed updates after process restart or a replay gap.
- [ ] Configure streaming-aware Go deadlines: the current global write timeout cannot silently terminate long-lived connections. If realtime fails, bounded inbox polling/focus refresh keeps the UI correct.
- [ ] Schedule reminders in Postgres with booking/version dedupe and last-moment eligibility checks. Cancel/reschedule supersedes old jobs; skip past appointments after outage. No notifications from historical imports if import is later introduced.
- [ ] Route by `CANON.notification.channel_order`: in-app/push, then a linked reachable bot if available, then transactional SMS for eligible urgent events. No bot integration is needed for the pilot; mark it unavailable instead of inventing bot identities. Transactional messages do not consume marketing credits.

**Frontend integration — execute with this backend step**

- [ ] Add one bell/unread badge in each realm shell and the shared `/notifications/` page, with booking/payment/refund/payout links. Mark read only on intentional viewing; receipt ack is separate. A toast supports a link but never hides the durable event.
- [ ] Bind one WebSocket subscription per active realm shell; use event IDs to deduplicate and refetch affected detail/list resources. On reconnect recover the cursor gap through HTTP; show a quiet connection status only when relevant. HTTP mutations stay the only business write path.
- [ ] Put quiet hours/preferences in Account. No marketing/promotional switches for an unlaunched campaign feature. On missed realtime, focus refresh/bounded inbox polling restores the same data; stop handlers and clear unread state on logout.

**Frontend proof:** another device's change updates the correct screen; reconnect/reload retains inbox; delayed events cannot revert newer booking state. Read/unread and customer/provider isolation work across tabs without duplicate toasts.

**Done:** two devices see one logical event; reload/reconnect restores inbox; acknowledging another user's event fails; restart does not lose a reminder; cancelled/rescheduled appointments do not generate stale reminders. An unavailable push channel cannot block booking commit.

### Step 11 — Firebase background push and PWA proposal update

**Product commitment:** the installed PWA and supported ordinary desktop/mobile browsers receive background system notifications when permission and platform support allow it. The app also provides its own durable foreground inbox/toasts. This does not require Firebase Auth, Firestore, Firebase Hosting or Firebase In-App Messaging; Go/Postgres remain authoritative.

- [ ] Create separate Firebase staging/production projects or clearly isolated app configurations. Enable required messaging/registration APIs, register the web app, configure web VAPID credentials, and grant the Go sender only necessary messaging permissions. Mount server credentials outside the image/repository; prefer workload identity where available. Public Firebase configuration and public VAPID key are browser configuration, not sender credentials. [Firebase web setup](https://firebase.google.com/docs/cloud-messaging/web/get-started).
- [ ] Pin mutually compatible Firebase browser and Go Admin SDK releases. Current docs recommend Firebase Installation IDs (FIDs), with registration-token APIs marked deprecated; choose one supported mode during the spike and persist `registration_kind` plus the identifier. Do not assume an old `getToken` tutorial matches a newly pinned SDK. [Firebase registration management](https://firebase.google.com/docs/cloud-messaging/manage-tokens), [Go sender examples](https://firebase.google.com/docs/cloud-messaging/send/admin-sdk).
- [ ] Extend the existing `/sw.js` into the **single** root-scoped offline/messaging worker. Validate explicit service-worker registration support in the selected SDK; if its integration requires a renamed worker, migrate the root registration once rather than registering competing workers. Bundle the worker appropriately for that SDK. Preserve the existing offline document fallback and prohibition on caching private API data. Firebase documents foreground/background handlers and reuse of an existing worker. [Receive messages](https://firebase.google.com/docs/cloud-messaging/web/receive-messages).
- [ ] Add an explanatory Enable notifications action after meaningful user engagement. Feature-detect push support, request permission from that click, and handle unsupported, denied and revoked states without repeated prompting. Ordinary iOS browsing is not equivalent to an installed Home Screen app; show installation guidance where applicable and verify on actual supported versions. [WebKit Home Screen Web Push](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/).
- [ ] Register the current installation through authenticated `/{realm}/devices`; store binding, registration kind/value, environment, capability, permission state and timestamps. Treat submitted identifiers as untrusted routing data, not identity proof; verify registration possession during enrollment (challenge/ack bound to the session) before activating delivery. Shared browsers/account changes revoke the old principal association; logout must detach it server-side even if browser cleanup fails.
- [ ] Add one Firebase adapter to the durable delivery pipeline. Send only event/notification IDs, generic Persian title/body and a same-origin destination; no phone, private note, national ID or detailed payment data on the lock screen. Fetch protected details after login. Use message expiry aligned with relevance; never collapse distinct business events accidentally.
- [ ] Foreground handler refreshes the canonical inbox and deduplicates by notification ID against WebSocket updates. Background notifications have one display owner: either SDK automatic display or explicit service-worker display for the chosen payload mode, never both. Click focuses an existing window or opens a validated same-origin route, then checks authorization afresh.
- [ ] Record accepted, acknowledged, read, retriable failure and permanent failure distinctly. Refresh bindings at app startup/registration change; remove invalid registrations and age out inactive ones according to documented policy. For `INVALID_ARGUMENT`, validate payload before assuming registration is invalid. [Registration cleanup](https://firebase.google.com/docs/cloud-messaging/manage-tokens).
- [ ] Keep fallback deadlines in the server's durable jobs. Unacknowledged time-critical push falls through to reachable bot/SMS policy, with dedupe and cost limits; a successful Firebase API call is not a delivery receipt. Do not depend on service-worker background execution to guarantee acknowledgment. Monitor delivery on target Iranian networks rather than promising universal reach.
- [ ] Update HTTPS/CSP to allow only the exact Firebase registration/messaging endpoints required by the pinned SDK and `wss:` same-origin realtime; prefer bundled scripts. Keep `worker-src 'self'`, no private caches, and validate actual network requests under the enforced policy.

**Frontend integration — execute with this backend step**

- [ ] Add Enable notifications in Account and optionally after the first confirmed booking, not on page load. States: unsupported, install needed, not requested, allowed, denied/revoked and registration failed; explain the next useful action without nagging.
- [ ] Extend the existing production PWA registration with one messaging worker and lazy-loaded Firebase client. Bind the authenticated installation only after permission and required registration verification; no Firebase identity replaces Go login.
- [ ] Foreground messages update the same inbox/toast path as WebSocket. Background click routes to the fixed page and ID after fresh auth; validate origin/realm. For an old-account notification, never fetch or display its private data under the new session.
- [ ] Offer an update-ready prompt at a safe point; do not force service-worker activation/reload while payment, checkout or unsaved edits are active. Generic offline screen offers reconnect and never implies an offline booking was queued.

**Frontend proof:** real devices receive one visible notification for one event; denied permission still leaves booking usable and inbox accessible. Test Home Screen installation, background click, account switch, app update, unsupported browser and Firebase outage with the Step 11 backend delivery evidence.

**Done:** prove foreground toast+inbox, background notification, click-to-correct-screen, permission refusal, offline catch-up, refreshed installation, logout/account switch, invalid registration, duplicate delivery, expired reminder and Firebase outage. Test desktop Chrome/Edge/Firefox and supported Safari, Android browser/installed PWA, and an actual iOS/iPadOS Home Screen installation. Record exact OS/browser versions and unsupported combinations; use SMS/inbox for gaps. Browser automation alone does not prove cloud push on real devices.

### Step 12 — HTTPS deployment, recovery and operational readiness

**Backend and shared work**

- [ ] Use one production origin: `https://vaghty.com` → host Nginx → loopback-bound Go app port → private Postgres/Redis. Go serves exported frontend plus `/v1`. Proxy WebSocket upgrades with bounded idle/read settings. Redirect HTTP/www canonically, preserving approved callback routing.
- [ ] Replace conflicting static-only/release assumptions in `web/deploy/`. Deploy one versioned app image with matching frontend/API, migration stage, readiness wait and release identity. Do not publish only new static files while leaving an incompatible API running.
- [ ] Obtain/renew a valid certificate, test renewal and alert expiry. Trust forwarded headers only from configured proxy; if Cloudflare is used, validate origin TLS and restrict proxy trust. Start HSTS after HTTPS works; include subdomains/preload only once domain coverage is verified.
- [ ] Block direct public app/DB/Redis access; enforce request/body limits, exact origin rules and CSRF. Same-origin production needs no wildcard CORS. Development uses a deliberate local proxy or exact development origin policy, never a production wildcard.
- [ ] Cache only immutable public assets; no-store private API/payment/auth responses, network-only private navigations with generic offline fallback. Ensure service worker/manifest updates are not pinned indefinitely and SPA fallbacks do not turn unknown APIs into HTML 200.
- [ ] Configure off-host encrypted Postgres backup, retention, and a rehearsed restore; back up required configuration separately from secrets. Define recovery objectives with operations. Verify compatible app rollback with expand-first migrations; do not roll back money by destructive schema changes.
- [ ] Monitor process/readiness, job age, hold expiry lag, payment/refund/payout unknown outcomes, reconciliation differences, SMS balance and delivery failures, certificate expiry and disk. Keep logs correlated and redacted; no OTP/session/PSP secrets or full financial identifiers.
- [ ] Document recovery actions for stuck payments, refund failure, payout uncertainty, notification outage and database restore. Restrict and audit recovery endpoints; no raw production SQL as the normal money repair path.

**Frontend integration — execute with this backend step**

- [ ] Verify every fixed page and its query-string deep link through production HTTPS, including SMS/push links, PSP return after logout, and browser Back. Unknown files/API paths remain real 404s; routing must not disguise errors as a homepage.
- [ ] Validate cookies/CSRF, WSS, Firebase requests and PSP navigation under the actual proxy/CSP. Inspect private pages/API caches, local/session storage and exported HTML for leaked customer data or secrets.
- [ ] Check 320px and typical mobile/desktop widths, zoom, long Persian names, keyboard/focus/announcements, safe-area/soft keyboard and reduced motion. Review actual screenshots of login, service/slot selection, review, pending payment, confirmation, provider Today and Money.
- [ ] Record bundle deltas and browser performance on the agreed slower-device/network profile. Fix unnecessary shared imports, repeated requests and layout shifts before adding optimization dependencies; isolated Firebase/admin code must not burden the landing page.

**Frontend proof:** a fresh installed PWA and an ordinary browser finish the same live API flow through the release image. Old and new app versions fail safely on incompatible contracts and preserve recovery links; cached shell never exposes private data after logout.

**Done:** clean staging deployment serves frontend/API over valid HTTPS; auth survives redirects, WebSocket works through proxy, push registration succeeds under CSP, restart recovers durable jobs, backup restores to a separate database, and prior compatible image can be redeployed. No production deployment is performed as part of this plan-writing task.

### Step 13 — Controlled launch and proof of a closed transaction

**Backend and shared work**

- [ ] Run the automated matrix in §23, then conduct one real provider/customer rehearsal with approved live credentials and genuine service delivery. Do not fake completed appointments to demonstrate payout.
- [ ] Evidence chain: published business/service → customer OTP → catalog attribution/first-visit declaration → quote/policy snapshot → exclusive booking → PSP reference/capture → balanced journal → booking confirmation → in-app receipt plus real Firebase notification → reminder → attendance/completion → final balance receipt → dispute-window maturity → verified-bank payout → reconciliation.
- [ ] Run a separate authorized refundable live payment case to establish original-method refund completion. Never label refund queued as refunded.
- [ ] Confirm direct-link and returning-customer cases, legitimate zero-deposit booking and commission receivable handling. These can use staging fixtures where live transactions would be artificial; live proof covers actual external rail completion.
- [ ] Keep a small pilot cohort, visible support contact, failure monitoring and new-booking stop switch. Stopping new sales must leave status, refunds and obligations accessible.

**Frontend integration — execute with this backend step**

- [ ] Run the entire pilot with two independent browser/device identities, using the actual provider/customer screens and no database edits or hand-issued API calls to skip missing UX. Support recovery uses the restricted support UI for its defined actions.
- [ ] Capture screen/API/receipt evidence at publication, booking, payment, notification, attendance, final balance, refund and payout. Separate real vendor proof from deterministic sandbox tests; no real payment merely for a decorative success screenshot.
- [ ] Replace only launch-ready calls to action. Confirm every visible action belongs to an implemented endpoint; remove dead chat/story/review/promotional controls. Show a real support route/contact and useful empty states for a small marketplace.

**Frontend proof:** one new customer and one provider can complete the closed loop without developer help, find the result again after refresh, and recover from one failed payment or changed slot. Final review checks task completion and honest states, not just visual polish.

**Done:** no unresolved money/tenant/concurrency defects; both the successful transaction and the refund have externally verified end states; supported-device push proof is recorded; a named operator can reconcile and recover the system. Only then replace prelaunch/demo calls to action with real onboarding/booking claims.

## 23. Verification matrix and release gates

| Layer/feature | Required proof |
|---|---|
| Domain | Table-driven canonical rounding, deposit/fee/commission, every cancellation tier boundary, above-floor refunds, transition guards, full-duration availability and Tehran date boundaries. No floating-point money. |
| Postgres | Real database tests for exclusion, rollback, FK/tenant isolation, journal balancing, scoped idempotency, first-commission concurrency and lease recovery. Mock repositories alone cannot prove these. |
| API/security | Every private endpoint tested for unauthenticated, wrong realm, wrong tenant/owner, invalid input, stale version and repeat command. CSRF/origin/cookie guards and webhook verification tested independently. |
| PSP and money | Duplicate/out-of-order callbacks, missing callback, mismatched amount, timeout after remote success, late capture after expiry, refund/payout unknown state and retry; every Rial accounted for once. |
| Frontend | Customer and provider browser flows with real API/database; loading/empty/error/retry/expired session/permission denial; refresh after redirect and interrupted checkout; no fabricated success. |
| Provider operations | Walk-in without account, arrival/checkout, cash-vs-online settlement race, no-show objection and provider cancellation; correct private/public DTO boundaries. |
| Notification system | Transaction commit vs rollback, duplicate outbox delivery, restart/reconnect replay, inbox ownership, stale reminder suppression, Firebase/SMS failure and fallback deduplication. |
| PWA/HTTPS | Production-build install, offline generic page, private-cache absence, one worker, controlled update, enforced CSP, WSS, cross-account click protection and real-device foreground/background push. |
| Operations | Empty/upgrade migrations, image readiness, restore rehearsal, rollback compatibility, secret redaction, reconciliation report and incident drill. |

Execution commands: backend `go test ./...`, `go vet ./...`, and race-enabled tests where supported; frontend `yarn typecheck`, `yarn build`, repaired `yarn verify`; add and document a real `yarn test:e2e` command for this app with isolated Postgres/Redis and adapter fixtures. Live PSP/SMS/Firebase evidence is a separate controlled gate, not something an ordinary unit test simulates successfully.

For **every included feature**, completion requires both its **Frontend proof** and its **Done** gate above. Completion requires: a working screen → authenticated endpoint → use case → persisted transaction → external side effect if needed → durable user-visible result; plus denial, retry and recovery behavior. A green HTTP response, screenshot, mocked payment or queued push alone is insufficient.

## 24. Historical sources and follow-on boundary

Local scope and implementation evidence: `.agent/CONTEXT.md`, `README.md`, `api/main.go`, `api/main_test.go`, `api/go.mod`, root Docker/Compose files, frontend app/demo/PWA code, and deployment files listed in §20.1. Broader context: `../.agent/CONTEXT.md`, `WORKFLOWS.md`, `MEMORY.md`; use the Bootstrap/Feature/Release workflow sequence, adapted here to planning only. Frontend planning also uses `../.agent/frontend/{CONTEXT,RULES,ARCHITECTURE}.md`, `../next/mvp/design-system.md`, its scoped memory, and `../ui/.agent/CONTEXT.md`; apply the explicit local precedence described in §21.1.

Normative design references: [CANON](../docs/backend/00-CANON.md), [onboarding/KYC](../docs/backend/11-provider-onboarding-kyc.md), [availability](../docs/backend/16-availability-engine.md), [booking lifecycle](../docs/backend/17-booking-lifecycle.md), [rescheduling](../docs/backend/19-reschedule-conflicts.md), [payment lifecycle](../docs/backend/23-payment-lifecycle.md), [cancellation/refund](../docs/backend/24-cancellation-refund-engine.md), [PSP](../docs/backend/26-psp-integration.md), [wallet/payouts](../docs/backend/27-wallet-payouts.md), [notifications](../docs/backend/46-notifications.md), [API rules](../docs/backend/51-api-design-rules.md), and [endpoint catalog](../docs/backend/52-endpoint-catalog.md). Vendor/browser references appear next to the push requirements they support; verify SDK/vendor contracts again when implementation begins.

Future expansion must close one whole slice at a time: chat requires membership, persistence, reconnect, block/report and notification behavior; portfolio/stories require upload validation, storage ownership, moderation and expiry; reviews require completed-booking eligibility and reporting; multi-staff requires assignment/permissions/schedule conflicts; campaigns require consent, estimates and budget accounting; advertising remains gated by real catalog-sourced transactions. None is a reason to enlarge the first Go application before the core launch loop passes.

**Deliverable boundary:** this update is a plan only in `plan.md`. No application code, infrastructure, external account, transaction or deployment has been changed by the planning task.
