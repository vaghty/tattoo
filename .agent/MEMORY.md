# Barbers implementation memory

- Vandar integration plan (2026-10-21, baseline `4c57455`): start at
  `docs/vandar/README.md`, then `implementation.md`, `testing.md` and `services.md`.
  Covers wallet provenance for customer/provider identities, split payment,
  KYC/Shahkar/IBAN, refunds/payouts, optional services and local-to-live gates.
  The original research is followed by a minimal v1 implementation; see
  `docs/vandar/local-and-release.md` and `verification.md`. Broader VD cards and
  live acceptance are not all completed.
  Preserve the existing fee-free policy and independent realm authorization.

- v1.0 planning handoff (2026-10-17, baseline `ef1de56`): start at
  `docs/v1.0/README.md`, then `handoff.md`, `tasks.md`, and `state.json`.
  Thirty-nine dependency-ordered cards cover cross-feature fixes, production,
  complete owner/customer journeys, live vendors, analytics/privacy and scale.
  This is a plan, not implemented v1.0. Source audits and a manual runbook are
  included; evidence distinguishes fixtures from real DB/device/vendor gates.
  Preserve current `free-wallet-v1`; historical parent fee/penalty policy is
  superseded for this standalone app. Do not copy old absent-feature claims.

- User preference: never start the backend or frontend app processes. The user
  runs them personally in foreground terminals to see streaming logs. Docker
  infrastructure can be managed separately when requested. Do not start apps
  automatically for verification; use non-server checks instead.

- User authorized the complete minimal MVP in three phases, feature by feature;
  database/API/frontend/recovery/tests belong together. HTTPS staging moves to
  Phase 1, production hardening remains Phase 3.
- Read `docs/v1.0/contract.md`, the selected task and `docs/free-wallet-sms.md`
  before changes. `proposal.md`, `plan.md` and the parent CANON are historical
  references; sibling workspace files are not required for this standalone app.
- Auth is implemented in `api/internal/identity`, `internal/httpapi/auth.go`,
  `internal/sms` and migration 002. Separate realm tables, encrypted phones,
  HMAC OTP, DB rate limits, opaque HttpOnly cookies and rotating refresh families.
- `/login/`, `/account/`, `/provider/account/` are fixed static shells. No login
  secrets/profile data in localStorage. Provider login defaults to the root dashboard.
- Kavenegar requires explicit approved template/API key and stable AUTH_KEY_B64.
  Production requires APP_ORIGIN HTTPS. Real SMS and staging acceptance are pending.
- `bash scripts/dev-auth.sh` serves an explicitly labelled local fixture at
  127.0.0.1:18080 with code 123456. Test mode fails outside loopback/barbers_test DB.
- `yarn build` uses webpack; Turbopack CSS socket creation failed in this runtime.
  Playwright 1.62.1 matches cached Chromium 1234. A newer browser download was
  geographically unavailable. `yarn test:e2e` launches the Go server itself.
- Foundation migration has already run in isolated Postgres; do not edit it.
  Migrations are checksummed. Add a new migration for subsequent changes.
- Catalog, manual operations and customer booking are implemented. Real gateway
  settlement and booking notifications remain pending. Never claim live payment success.

- Existing protected sibling Kavenegar key and approved template were found.
  Read-only vendor checks confirmed credit, template approval and debug disabled.
  Local real-SMS Compose runtime is 127.0.0.1:18081; ignored .env is mode 0600
  with stable auth key. Never print it or replace the key. No actual SMS was sent
  by automation; handset receipt and public staging HTTPS remain pending.

- Provider entry (2026-10-02): `/login/` is provider-only phone OTP, including
  legacy `realm=customer` links. Successful login defaults to `/`. Root resolves
  the provider session before showing the daily dashboard or signed-out landing.
  `/landing/` always serves marketing; `/provider/` remains a dashboard alias.
  Home uses Tehran today, real calendar/stats, social-style shortcut circles,
  appointment cards and mobile bottom navigation. Remaining means confirmed
  plus in-progress appointments; cancelled appointments are excluded from totals.
- `PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts`
  renders built `web/out` via browser interception with fixture API responses;
  it starts no app server and sends no SMS. Without the flag, it uses an already
  running frontend (`PLAYWRIGHT_BASE_URL`, default port 3000).

- Customer booking (2026-10-02): migrations 007/008 add editable unique usernames,
  retained redirect aliases, customer-owned holds and signed quotes. Public canonical
  URL is `/business/@username`; Next dev rewrites to the static shell and Go serves
  the exported shell with database-backed canonical/visibility checks. Username
  changes use workspace version/idempotency and a daily limit.
- `/booking/` guides services → availability → server-priced review → independent
  customer OTP → mock confirmation → receipt. Provider cookies never authorize
  checkout. Customer identity is revalidated on visibility/focus; public profile
  has no login CTA. Optional profile bio is editable in provider setup.
- Holds expire after five minutes through durable jobs and transactional cleanup;
  signed quotes expire after ten. Same quote retries reuse the appointment; shared
  occupancy constraints prevent customer/provider races. Mock payments leave real
  collected income at zero. `APP_ENV=test` enables mock; development needs
  `PAYMENT_PROVIDER=mock`; production refuses mock. Read docs/customer-booking.md.

- Provider home redesign (2026-10-02): new `home.tsx` replaces the calendar-based
  home on `/` and `/provider/`; calendar retains its design and supports
  `?date=&appointment=` and `?date=&book=1&start=` targeted links. Home reads one
  repeatable snapshot from `/v1/provider/home`. Completed-service outstanding
  amounts are distinct from scheduled value and recorded receipts.
- Notifications: migrations 009/010 add transactional appointment notices,
  persistent provider inbox/read state, session-family device registrations and
  read indexes. Authenticated SSE sends invalidations with 3-second DB polling;
  browser 30-second fetch fallback remains. Hidden/revalidating home unmounts private
  dialogs. No authenticated API or inbox data enters the PWA cache.
- Development notification test creates one persisted account inbox notice and
  mock fanout records for registered unrevoked/unexpired device sessions. No real
  FCM sends. `NEXT_PUBLIC_PUSH_MODE=mock` in managed frontend dev; production default
  off. Firebase SDK is lazy-loaded for opt-in registration only. See
  docs/provider-home-redesign.md and docs/pwa-notifications.md for limits/config.

- Landing footer includes the founder-supplied eNamad badge/verification link,
  origin referrer policy and noopener. Preserve its supplied ID/code.

- Provider setup refinement (2026-10-03): five sections now include username before
  publication; the profile page no longer embeds its editor. Unsaved username or
  uncertain rename blocks step navigation. Use the shared `DatePicker` and
  `TimePicker` instead of raw date/time inputs. Persian DayPicker is loaded on
  first interaction; convert selections with `dateKey` in Asia/Tehran and preserve
  Gregorian API date strings. Do not use Playwright's replacement Date constructor
  to test TZDate subclasses; select known grid dates across browser timezones.
- Common hours templates only replace selected weekdays; unselected days retain
  existing hours. Rest gaps are encoded as separate open intervals, preserving
  the current four-interval API. API amounts stay integer Rial; the October 14 refinement accepts Toman in the
  shared price input with exact conversion and preview; deposit previews match the server's half-up whole-Toman rounding.
  See `docs/provider-setup-refinement.md` for scope and verification.

- Shared calendar (2026-10-03): `components/calendar/` owns the reusable day/week/
  Persian-month grid and anonymous public-profile calendar. Range APIs read at most
  42 inclusive days in one snapshot. Public spans never include appointment/client
  fields; expired checkout holds are excluded without waiting for the worker.
  Provider range selection uses existing versioned workspace exceptions for closures;
  bookings accept atomic `new_client` name/phone and optional manual `end`.
  API calls omitting end retain the service duration. Unknown outcomes retain exact
  commands. See `docs/calendar.md` and the export-only `calendar.spec.ts` tests.
- Calendar follow-ups: precise hover preview, duration choice (default 30 minutes),
  reopening dated closures, and immediate versioned drag/drop appointment movement
  are supported. Provider calendar listens to SSE invalidations with polling fallback.
  The global TimePicker now uses a lazy 24-hour analog dial plus validated HH:mm
  entry, following the user's MUI reference. Calendar column CSS uses unique names
  to avoid collisions with the weekly-hours editor. See docs/calendar.md.

- Free-wallet/SMS release (2026-10-14): commission and guarantee fee removed; `free-wallet-v1` invalidates old quotes. Migrations 012–016 add immutable money transfers, source lots, booking cancellation/completion accounting, KYC/payouts, and consent-based SMS credits/campaigns. UI: `/wallet/`, `/payment/`, `/provider/money/`, `/provider/campaigns/`, `/unsubscribe/`. Real integrations default disabled. Separate FINANCE_KEY_B64 must remain stable. Read docs/free-wallet-sms.md for configuration and operator commands. Live merchant/refund/payout/KYC/SMS acceptance remains required; never describe fixture tests as live success.
- Migration repair (2026-10-14): persistent dev had already applied the original 012 (`a6492a5a…`). Restored those exact bytes and moved partial-payout columns/state into additive 016. Regression test pins 012's applied hash. The isolated test fixture had the later pre-release variant; after verifying equivalent columns/constraints, its 012 marker was normalized and 016 applied. Never edit applied migrations or bypass checksum enforcement in the runner.

- Frontend refinement (2026-10-14): provider primary nav is Today/Calendar/Clients/My
  page; services/hours/wallet/SMS are in My page and desktop management nav. The
  authenticated shell owns one live invalidation stream and a lazy global inbox.
  Notification reads use fresh requests even away from Today. Customer account
  recovery stays inline in the customer realm. Shared dialogs become bottom sheets
  at 640px; media is a distinct variant. `AmountInput` accepts Toman while exposing
  exact integer-Rial values to callers; do not relabel old Rial inputs.
- Landing copy describes free core tools and optional SMS credits; do not restore
  commission/percentage-fee marketing or unsupported chat promises. Booking and
  payment states must remain truthful. Public profile uses a dedicated `business.css` social profile layout and four
  accessible tabs (portfolio/services/calendar/about). Calendar is lazy and
  appears only in its own tab. Real posts/services provide the only counts. Wallet bookings failures and
  portfolio failures must remain distinct from successful empty results. See
  docs/frontend-refinement-implementation.md and export-only refinement.spec.ts.

- GTM implementation (2026-10-18): see docs/gtm-v1/README.md/state.json and evidence.
  Solo owner/resource/location first; teams/chat/subscriptions are roadmap. New
  landing/pricing/help, explicit future-plan interest, encrypted customer notes
  and history, service-cohort reports, publication share kit/QR and optional
  username subdomains. Migrations019–021 additive; do not edit applied bytes.
  Subdomains default off, configured APP_ORIGIN + TENANT_BASE_DOMAIN; retain
  aliases and existing booking obligations. Optional profile-view collection is
  disabled; no analytics identifiers are created. V1-29/30 remain separate work.
  Policies/support and live DNS/TLS/vendor/device/operational acceptance remain
  release gates. No app servers or live sends/deploys started by agents.

- Finance v1 implementation (2026-10-21): docs/vandar/local-and-release.md and
  verification.md describe current behavior and remaining vendor/release gates.
  Additive migrations022–024; do not edit applied bytes. Provider purchased
  funds use provider_spending:<id>, never withdrawable provider:<id> income.
  Payment token requests persist requesting before I/O; unknown token outcomes
  go to review, never resend. KYC stages persist per version, include login-phone
  Shahkar, and pause ambiguous paid inquiries. Refund scans save one page per
  attempt. Statement evidence is redacted/immutable and never mints ledger funds.
  scripts/finance.py simulator|live uses separate volumes/ports, loads .env as
  data, and supports read-only preflight. Simulator production use and switching
  a simulated-data DB to live are rejected. Finance key provisioned in ignored
  .env; preserve it with encrypted-data backups. No app servers/live money calls
  or production deployment were started. Broader VD roadmap is not all complete.

  Finance verification: full Go race suite passed, subsequent finance race and
  simulator configuration checks passed; production build, frontend unit tests,
  static/contract verification and 49 export-only finance/session browser tests
  passed. Inline OTP preserves the amount and fixes duplicate local/broadcast
  session events. No live merchant acceptance or production capacity claim.

### 2026-10-21 — automatic profile/setup persistence
- Profile/setup generic Save buttons removed. Details save on blur, working-hour document changes coalesce, and step navigation persists before advancing. Incomplete draft fields can persist; forward navigation validates required information. Backward navigation remains available for incomplete steps.
- Service editors save on blur and remain open while editing; Continue closes only after successful persistence. Existing exact-key workspace retry and version-conflict recovery remain explicit, including inside the modal. Failed service creation does not append an extra unsaved item to the parent draft.
- Username and account-name edits save on blur. Media captions save on blur, avatar selection saves automatically, and closing a dirty media editor attempts persistence. Upload/create/delete uncertainty retains original request keys and commands.
- Accessible status/error toasts do not intercept pointer input. Rejected edits retain their values and restore field focus. Publishing, deletion, schedule-template application, and exceptional-day addition remain explicit domain actions.
- Username editor loads only when needed, matching the existing lazy hours/service/media editors; performance budgets are unchanged. No app servers or live vendor transactions were started.
- Final autosave validation: production build and TypeScript passed; all 11 frontend test files passed; API/static export verification passed with unchanged budgets (setup initial JS gzip 182,617 bytes). Export-only setup/profile-editor/session/read-identity suite: 39 passed, including full mobile setup, blur persistence, rejected-field focus, service autosave without premature close, account-name autosave, uncertain upload/rename recovery, and actor isolation. `git diff --check` clean.

### 2026-10-21 — Kavenegar SMS planning
- Start at `docs/kavenegar/README.md`; design, complete REST capability review, K01–K15 dependency cards and verification/runbooks are planning artifacts, not implementation/live acceptance. Source audit includes the current uncommitted finance v1 work.
- Extend existing campaign/OTP/money code; preserve 1,000 Toman per segment per recipient, fee-free bookings and uncertain-send recovery. Proposed platform-funded transactionals and contact release on first positive booking allocation need policy recording before activation.
- Add actual vendor cost/reversal attribution, prepaid-credit/profit separation, both provider wallet sources, complete all-client snapshots and batch recovery. Batching has no documented unit-price discount; account-specific tariff/quota/callback evidence remains a live gate. No SMS, live money calls or app servers were started for this plan.

### 2026-10-21 — Kavenegar SMS implementation
- Core implementation: `docs/kavenegar/local-and-release.md`; evidence: `docs/kavenegar/evidence.md`. Additive migrations025–033; never edit applied bytes. Both-party appointment/payment SMS uses `internal/notify` with transactional event facts, dedicated encrypted SMS payloads and common `internal/sms` transport/control/cost records.
- Campaigns now batch Send/SendArray and status inquiry, retain unknown original identities, paginate client/recipient/credit history, snapshot all eligible clients up to10,000, and cancel only unsent work. Provider wallet credit purchase explicitly selects purchased or settled earned funds; funding lots and consumption preserve revenue provenance.
- New flags default off: `TRANSACTIONAL_SMS_ENABLED`, approved `KAVENEGAR_TRANSACTIONAL_SENDER`, `SMS_CALLBACK_ENABLED`. Explicit SMS_CREDITS_ENABLED=0 separates sales admission from campaigns. Recipient business contact is explicitly set in provider SMS tools, never silently inferred from a private login phone.
- `sms` CLI: report/preflight/reconcile, versioned freeze/resume/tariff, manual funding/cost-refund evidence, protect-history, terminal-payload redact. Fence old campaign workers before new code/encrypted payload backfill; keep original keys and inquiry credentials. Only isolated PostgreSQL was migrated. No app servers/live sends/payments/deployments were started.
- Read evidence for actual validation and remaining live/capacity/restore gates. Do not mark K14/K15 complete from fixtures.
- Preserve `KAVENEGAR_ACCOUNT_ALIAS` across API-key rotation; accounting identity is independent of credentials. A genuinely different vendor account needs a distinct alias and an explicit migration/recovery plan.

### 2026-10-21 — provider contact import and private profiles
- See `docs/client-contacts.md`. Additive migration034 adds purpose-separated, business/client-bound encrypted profile JSON, honest contact timestamps and scoped recent activity. Existing client name is the provider alias; customer account names and other providers' records remain independent.
- Native Contact Picker is feature-detected on secure top-level pages; UTF-8 CSV/vCard is the cross-browser fallback. Local preview accepts up to5MiB/10,000 entries, supports exclusions and invalid-row reasons. Sequential import batches are at most100 rows and under64KiB with durable exact-key recovery. Reimports are insert-only; preserve aliases, private notes, archive and consent. Import creates no account/SMS/consent.
- Client popup edits name/mobile/email/alternate phone/company/address/birthday/description, retains independent encrypted notes, paginated appointments and latest50 activity entries. Contact saves preserve unsaved notes and their original version. New APIs are POST clients/import and PATCH clients/{id}/contact; both are included in the OpenAPI/generated types and private-route security inventory.
- Never start app servers; use export-only browser fixtures. Migration034 was applied only by isolated test-DB validation; production/device address-book acceptance remains separate. Preserve existing in-flight finance/SMS/autosave changes.
- Contact verification: full serial backend race suite passed at the contact baseline; later concurrent edits to035 caused the shared DB checksum guard to reject a follow-up. Do not normalize that checksum. The imported-contact → later registration/booking → independent provider rename regression passed in a fresh temporary schema with current migrations; the helper removed only its schema. Final `go vet`, private-route inventory, production build/TypeScript, 12 frontend test files, unchanged export budgets and all14 contact/import/search browser fixtures passed. See `docs/client-contacts.md` for commands and limits.

### 2026-10-21 — premium mobile experience 2.0
- Shared light/dark materials and motion intent live in `web/app/experience.css`; existing module palettes resolve through those semantics. The prepaint appearance preference stores only `vaghty-appearance`. See `docs/design/ui-audit.md` and `premium-implementation.md` for scope/evidence and remaining device/vendor gates.
- Radix retains modal focus/inertness and guarded close behavior; mobile sheet handles request that same close path. VisualViewport handling accommodates keyboards, and provider tab scroll positions stay only in memory.
- Public media supports keyboard/swipe/back dismissal. Discovery keeps neighborhood filters in the URL. Existing quote/hold/payment/auth/CRM command and data ownership remain unchanged. Booking confirmation motion runs only following acknowledged success, never receipt reload.
- Calendar touch dragging starts from its visible handle; ordinary card touches can scroll. A stationary long press must not auto-scroll: edge scrolling waits for actual finger movement. Keep the corresponding native-touch regression.
- PWA still caches only the static offline document and never forces an active money flow to reload. No new dependencies or unbuilt social/video/team functionality. Export-only browser fixtures remain the verification method; never start app servers.

### 2026-11-07 — live server deployment
- Founder explicitly authorized live deployment and app startup on this server;
  the earlier local no-app-process preference is superseded for this deployment.
- See docs/server-setup.md. Production uses compose.yaml + compose.server.yaml,
  host Nginx/Certbot, Docker Go/static frontend, admin static frontend, private
  PostgreSQL and Redis. All four HTTPS names serve; API root intentionally404.
- Current image/rollback state is in private .release/current and .env. Preserve
  .env keys and data. Focker prefix works; exact base digests remain pinned.
- Financial/campaign flags remain off. Admin frontend is live; production admin
  auth remains off pending its RLS/role/CIDR/MFA prerequisites. Never bypass them.
- LGTM configs and OTel wiring are prepared; monitoring was paused when founder
  reprioritized immediate app startup. Full load/soak and off-host restore remain.

### 2026-11-07 — payment activation and merchant minimum
- Founder authorized real payment activation and verification. Fresh Vandar
  credentials were supplied; the expired pair was replaced via audited CLI,
  renewal/merchant-statement access succeeded, payments/refunds were enabled.
  Payouts/KYC/campaigns stay off. Preserve encrypted rotated credentials in DB.
- money preflight and public readiness passed; finance worker and lightweight
  finance-maintenance operate. See docs/vandar/production-activation-2026-11-07.md.
- Live1,000-Toman token requests were rejected by Vandar's merchant minimum:
  unpaid diagnostic returned HTTP422, minimum17000 Rial. The new configurable
  PAYMENT_MIN_AMOUNT_RIAL minimum is enforced before intent creation and passed
  to wallet/booking UI; minimum regression and scoped real-DB race gates passed.
- Founder was asked for one2,000-Toman card checkout. Its capture/source refund
  are not certified yet. Old tokenless review requests must never be blindly
  resent or manually credited. Check release logs/current for final patch image.

- Payment minimum fix is deployed as vaghty-barbers:payment-minimum-20261107;
  app/maintenance healthy, all HTTPS smoke checks pass. A fresh2,000-Toman
  completed checkout/source refund remains a user-cardholder gate. The supplied
  pay_01M6V5B6DB016N75ZXFVYEHWPP is an undersized10,000-Rial review intent,
  without confirmed gateway token/ledger credit; never resubmit it blindly.
